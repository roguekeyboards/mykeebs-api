package bootstrap

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.yaml.in/yaml/v4"
)

type DeployRoleSuite struct {
	suite.Suite
}

func TestDeployRoleSuite(t *testing.T) {
	suite.Run(t, new(DeployRoleSuite))
}

var ciOnlyStatements = []string{"PrStackTeardown", "FunctionalTestData", "JwksBucket"}

var prodOnlyResources = []string{
	"!Sub arn:aws:apigateway:${AWS::Region}::/domainnames/api.mykeebs.info",
	"!Sub arn:aws:apigateway:${AWS::Region}::/domainnames/api.mykeebs.info/*",
}

var prodNamesAsCI = strings.NewReplacer(
	"mykeebs-api-prod-oidc", "mykeebs-api-prod-oidc",
	"repository/mykeebs-api-prod", "repository/mykeebs-api",
	"mykeebs-api-prod-*", "mykeebs-api-pr-*",
	"mykeebs-api-prod", "mykeebs-api-pr-*",
)

func (s *DeployRoleSuite) statements(path string, names *strings.Replacer) map[string]any {
	raw, err := fs.ReadFile(os.DirFS("."), path)
	s.Require().NoError(err)
	var doc yaml.Node
	s.Require().NoError(yaml.Unmarshal(raw, &doc))
	template := plain(doc.Content[0], names).(map[string]any)
	resources := template["Resources"].(map[string]any)

	role := resources["GitHubActionsDeployRole"].(map[string]any)["Properties"].(map[string]any)
	inline := role["Policies"].([]any)[0].(map[string]any)["PolicyDocument"].(map[string]any)["Statement"].([]any)
	managed := resources["GitHubActionsDeployStackPolicy"].(map[string]any)["Properties"].(map[string]any)["PolicyDocument"].(map[string]any)["Statement"].([]any)

	bySid := map[string]any{}
	for policy, statements := range map[string][]any{"inline": inline, "managed": managed} {
		for _, st := range statements {
			sid := st.(map[string]any)["Sid"].(string)
			s.Require().NotContains(bySid, sid, "%s repeats Sid %s", path, sid)
			bySid[sid] = map[string]any{"policy": policy, "statement": st}
		}
	}
	return bySid
}

func plain(n *yaml.Node, names *strings.Replacer) any {
	switch n.Kind {
	case yaml.MappingNode:
		m := map[string]any{}
		for i := 0; i < len(n.Content); i += 2 {
			m[n.Content[i].Value] = plain(n.Content[i+1], names)
		}
		return tagged(n, m)
	case yaml.SequenceNode:
		l := []any{}
		for _, c := range n.Content {
			l = append(l, plain(c, names))
		}
		return tagged(n, l)
	case yaml.AliasNode:
		return plain(n.Alias, names)
	default:
		v := names.Replace(n.Value)
		if strings.HasPrefix(n.Tag, "!") && !strings.HasPrefix(n.Tag, "!!") {
			return n.Tag + " " + v
		}
		return v
	}
}

func tagged(n *yaml.Node, v any) any {
	if strings.HasPrefix(n.Tag, "!") && !strings.HasPrefix(n.Tag, "!!") {
		return map[string]any{n.Tag: v}
	}
	return v
}

func (s *DeployRoleSuite) TestCIAndProdGrantTheSamePermissions() {
	ci := s.statements("deploy-role-ci.yaml", strings.NewReplacer())
	prod := s.statements("deploy-role-prod.yaml", prodNamesAsCI)

	for _, sid := range ciOnlyStatements {
		s.Contains(ci, sid)
		delete(ci, sid)
	}
	gateway := prod["ApiGateway"].(map[string]any)["statement"].(map[string]any)
	resources := gateway["Resource"].([]any)
	for _, r := range prodOnlyResources {
		s.Contains(resources, r)
	}
	gateway["Resource"] = slices.DeleteFunc(resources, func(r any) bool {
		return slices.Contains(prodOnlyResources, r.(string))
	})

	s.Equal(ci, prod)
}
