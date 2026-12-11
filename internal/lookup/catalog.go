package lookup

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

//go:embed data
var data embed.FS

// Lookup is one lookup category's approved values, each a string,
// [LayoutValue] or [CaseMountTypeValue] depending on the category.
type Lookup struct {
	Category Category
	Values   []any
}

// LayoutValue is one entry of the CategoryKeyboardLayout category.
type LayoutValue struct {
	Name  string   `json:"name"`
	Sizes []string `json:"sizes"`
}

// CaseMountTypeValue is one entry of the CategoryBuildCaseMountType
// category.
type CaseMountTypeValue struct {
	Name              string `json:"name"`
	SupportsDurometer bool   `json:"supports_durometer"`
}

var catalog map[Category]Lookup

func init() {
	entries, err := data.ReadDir("data")
	if err != nil {
		panic(fmt.Sprintf("internal/lookup: reading embedded data dir: %v", err))
	}

	catalog = make(map[Category]Lookup, len(entries))
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok {
			panic(fmt.Sprintf("internal/lookup: embedded data dir has non-.json file %q", entry.Name()))
		}
		category := Category(name)

		raw, err := data.ReadFile("data/" + entry.Name())
		if err != nil {
			panic(fmt.Sprintf("internal/lookup: reading embedded %s: %v", entry.Name(), err))
		}

		values, err := decodeValues(category, raw)
		if err != nil {
			panic(fmt.Sprintf("internal/lookup: data/%s.json has unexpected shape: %v", entry.Name(), err))
		}

		catalog[category] = Lookup{Category: category, Values: values}
	}

	validateInvariants()
}

func validateInvariants() {
	validateLayoutSizesAreApproved()
}

func validateLayoutSizesAreApproved() {
	layouts := catalog[CategoryKeyboardLayout].LayoutValues()
	approvedSizes := catalog[CategoryKeyboardSize].Strings()

	for _, l := range layouts {
		for _, size := range l.Sizes {
			if !slices.Contains(approvedSizes, size) {
				panic(fmt.Sprintf(
					"internal/lookup: data/keyboard_layout.json layout %q references size %q, which is not in data/keyboard_size.json",
					l.Name, size))
			}
		}
	}
}

// ListCategories returns every known category name, sorted.
func ListCategories(_ context.Context) []Category {
	return slices.Sorted(maps.Keys(catalog))
}

// ListCategoryNames is [ListCategories] as strings.
func ListCategoryNames(ctx context.Context) []string {
	categories := ListCategories(ctx)
	names := make([]string, len(categories))
	for i, c := range categories {
		names[i] = string(c)
	}
	return names
}

// GetCategory returns false if category isn't a known lookup category.
func GetCategory(_ context.Context, category Category) (Lookup, bool) {
	l, ok := catalog[category]
	if !ok {
		return Lookup{}, false
	}

	l.Values = slices.Clone(l.Values)
	return l, true
}

// Strings narrows l.Values to []string, panicking if l's category holds
// another type.
func (l Lookup) Strings() []string { return typedValues[string](l.Values) }

// LayoutValues narrows l.Values to []LayoutValue, panicking if l's category
// holds another type.
func (l Lookup) LayoutValues() []LayoutValue { return typedValues[LayoutValue](l.Values) }

// CaseMountTypeValues narrows l.Values to []CaseMountTypeValue, panicking if
// l's category holds another type.
func (l Lookup) CaseMountTypeValues() []CaseMountTypeValue {
	return typedValues[CaseMountTypeValue](l.Values)
}

func typedValues[T any](values []any) []T {
	out := make([]T, len(values))
	for i, v := range values {
		out[i] = v.(T) //nolint:forcetypeassert // decodeValues guarantees T.
	}
	return out
}

func decodeValues(category Category, raw []byte) ([]any, error) {
	switch category {
	case CategoryKeyboardLayout:
		return decodeNamedObjects(raw, func(v LayoutValue) string { return v.Name })
	case CategoryBuildCaseMountType:
		return decodeNamedObjects(raw, func(v CaseMountTypeValue) string { return v.Name })
	default:
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return nil, fmt.Errorf("unmarshalling values: %w", err)
		}
		return toAnySlice(values), nil
	}
}

func decodeNamedObjects[T any](raw []byte, name func(T) string) ([]any, error) {
	var values []T
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("unmarshalling values: %w", err)
	}

	for i, v := range values {
		if name(v) == "" {
			return nil, fmt.Errorf("value at index %d missing required field %q", i, "name")
		}
	}

	return toAnySlice(values), nil
}

func toAnySlice[T any](items []T) []any {
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}

	return out
}
