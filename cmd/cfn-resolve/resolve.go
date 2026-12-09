package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"strings"

	"go.yaml.in/yaml/v4"
)

// resolve returns template with its conditions evaluated for params, as
// CloudFormation evaluates them on deploy: each Fn::If is replaced by the
// branch it picks, a branch of AWS::NoValue removes its key or list item, a
// resource or output whose Condition is false is removed, and the
// Conditions section and the Condition keys on resources and outputs go.
// A parameter missing from params takes its Default.
func resolve(template []byte, params map[string]string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(template, &doc); err != nil {
		return nil, fmt.Errorf("parsing the template: %w", err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("the template isn't a YAML mapping")
	}
	root := doc.Content[0]

	r := &resolver{
		params:     defaults(mapValue(root, "Parameters")),
		conditions: map[string]*yaml.Node{},
		values:     map[string]bool{},
		evaluating: map[string]bool{},
	}
	maps.Copy(r.params, params)
	if conds := mapValue(root, "Conditions"); conds != nil {
		for i := 0; i+1 < len(conds.Content); i += 2 {
			r.conditions[conds.Content[i].Value] = conds.Content[i+1]
		}
	}

	for _, section := range []string{"Resources", "Outputs"} {
		if err := r.dropFalseEntries(mapValue(root, section)); err != nil {
			return nil, err
		}
	}
	removeKey(root, "Conditions")
	if _, err := r.walk(root); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("writing the template: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("writing the template: %w", err)
	}
	return out.Bytes(), nil
}

type resolver struct {
	params     map[string]string
	conditions map[string]*yaml.Node
	values     map[string]bool
	evaluating map[string]bool
}

func defaults(params *yaml.Node) map[string]string {
	out := map[string]string{}
	if params == nil {
		return out
	}
	for i := 0; i+1 < len(params.Content); i += 2 {
		if d := mapValue(params.Content[i+1], "Default"); d != nil && d.Kind == yaml.ScalarNode {
			out[params.Content[i].Value] = d.Value
		}
	}
	return out
}

func (r *resolver) dropFalseEntries(section *yaml.Node) error {
	if section == nil || section.Kind != yaml.MappingNode {
		return nil
	}
	kept := section.Content[:0]
	for i := 0; i+1 < len(section.Content); i += 2 {
		name, entry := section.Content[i], section.Content[i+1]
		if cond := mapValue(entry, "Condition"); cond != nil {
			ok, err := r.condition(cond.Value)
			if err != nil {
				return fmt.Errorf("%s: %w", name.Value, err)
			}
			if !ok {
				continue
			}
			removeKey(entry, "Condition")
		}
		kept = append(kept, name, entry)
	}
	section.Content = kept
	return nil
}

// walk resolves every Fn::If under n in place. noValue reports that n
// itself resolved to AWS::NoValue, for its parent to remove.
func (r *resolver) walk(n *yaml.Node) (noValue bool, err error) {
	if args, ok := intrinsic(n, "If"); ok {
		if len(args) != 3 || args[0].Kind != yaml.ScalarNode {
			return false, fmt.Errorf("line %d: Fn::If needs a condition name and two values", n.Line)
		}
		pick, err := r.condition(args[0].Value)
		if err != nil {
			return false, fmt.Errorf("line %d: %w", n.Line, err)
		}
		chosen := args[2]
		if pick {
			chosen = args[1]
		}
		*n = *chosen
		return r.walk(n)
	}
	if isNoValue(n) {
		return true, nil
	}

	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		kept := n.Content[:0]
		for _, c := range n.Content {
			drop, err := r.walk(c)
			if err != nil {
				return false, err
			}
			if !drop {
				kept = append(kept, c)
			}
		}
		n.Content = kept
	case yaml.MappingNode:
		kept := n.Content[:0]
		for i := 0; i+1 < len(n.Content); i += 2 {
			drop, err := r.walk(n.Content[i+1])
			if err != nil {
				return false, err
			}
			if !drop {
				kept = append(kept, n.Content[i], n.Content[i+1])
			}
		}
		n.Content = kept
	}
	return false, nil
}

func (r *resolver) condition(name string) (bool, error) {
	if v, ok := r.values[name]; ok {
		return v, nil
	}
	n, ok := r.conditions[name]
	if !ok {
		return false, fmt.Errorf("no condition named %q", name)
	}
	if r.evaluating[name] {
		return false, fmt.Errorf("condition %q refers to itself", name)
	}
	r.evaluating[name] = true
	v, err := r.truth(n)
	delete(r.evaluating, name)
	if err != nil {
		return false, fmt.Errorf("condition %q: %w", name, err)
	}
	r.values[name] = v
	return v, nil
}

func (r *resolver) truth(n *yaml.Node) (bool, error) {
	if args, ok := intrinsic(n, "Equals"); ok {
		if len(args) != 2 {
			return false, errors.New("an Fn::Equals needs two values")
		}
		a, err := r.value(args[0])
		if err != nil {
			return false, err
		}
		b, err := r.value(args[1])
		if err != nil {
			return false, err
		}
		return a == b, nil
	}
	if args, ok := intrinsic(n, "Not"); ok {
		if len(args) != 1 {
			return false, errors.New("an Fn::Not needs one condition")
		}
		v, err := r.truth(args[0])
		return !v, err
	}
	for _, fn := range []string{"And", "Or"} {
		args, ok := intrinsic(n, fn)
		if !ok {
			continue
		}
		if len(args) == 0 {
			return false, fmt.Errorf("an Fn::%s needs conditions", fn)
		}
		for _, a := range args {
			v, err := r.truth(a)
			if err != nil {
				return false, err
			}
			if fn == "And" && !v {
				return false, nil
			}
			if fn == "Or" && v {
				return true, nil
			}
		}
		return fn == "And", nil
	}
	if name, ok := reference(n, "!Condition", "Condition"); ok {
		return r.condition(name)
	}
	return false, fmt.Errorf("line %d: can't evaluate this condition", n.Line)
}

func (r *resolver) value(n *yaml.Node) (string, error) {
	if name, ok := reference(n, "!Ref", "Ref"); ok {
		v, ok := r.params[name]
		if !ok {
			return "", fmt.Errorf("line %d: no value for parameter %q", n.Line, name)
		}
		return v, nil
	}
	if n.Kind != yaml.ScalarNode || !strings.HasPrefix(n.Tag, "!!") {
		return "", fmt.Errorf("line %d: can't evaluate this value in a condition", n.Line)
	}
	return n.Value, nil
}

// intrinsic returns the arguments of n if it's Fn::<fn>, in its short
// (!fn [...]) or long ({Fn::fn: [...]}) form.
func intrinsic(n *yaml.Node, fn string) ([]*yaml.Node, bool) {
	if n.Kind == yaml.SequenceNode && n.Tag == "!"+fn {
		return n.Content, true
	}
	if n.Kind == yaml.MappingNode && len(n.Content) == 2 && n.Content[0].Value == "Fn::"+fn {
		args := n.Content[1]
		if args.Kind != yaml.SequenceNode {
			return []*yaml.Node{args}, true
		}
		return args.Content, true
	}
	return nil, false
}

// reference returns the name n refers to if it's a !Ref or !Condition, in
// its short (tag) or long ({Ref: name}) form.
func reference(n *yaml.Node, tag, key string) (string, bool) {
	if n.Kind == yaml.ScalarNode && n.Tag == tag {
		return n.Value, true
	}
	if n.Kind == yaml.MappingNode && len(n.Content) == 2 && n.Content[0].Value == key && n.Content[1].Kind == yaml.ScalarNode {
		return n.Content[1].Value, true
	}
	return "", false
}

func isNoValue(n *yaml.Node) bool {
	name, ok := reference(n, "!Ref", "Ref")
	return ok && name == "AWS::NoValue"
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func removeKey(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}
