package mcp

import (
	"regexp"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/accountdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
)

type ToolDescriptionsSuite struct {
	suite.Suite
}

func TestToolDescriptionsSuite(t *testing.T) {
	suite.Run(t, new(ToolDescriptionsSuite))
}

func (s *ToolDescriptionsSuite) listTools() []*sdkmcp.Tool {
	ctx := s.T().Context()

	server := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "test"}, nil)
	registerTools(server, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, accountdelete.Account{}, nil)

	clientTransport, serverTransport := sdkmcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = serverSession.Close() })

	session, err := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "client"}, nil).Connect(ctx, clientTransport, nil)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = session.Close() })

	result, err := session.ListTools(ctx, nil)
	s.Require().NoError(err)

	return result.Tools
}

func orderStatusDescriptions(node any, path string, out map[string]string) {
	switch n := node.(type) {
	case map[string]any:
		if props, ok := n["properties"].(map[string]any); ok {
			if prop, ok := props["order_status"].(map[string]any); ok {
				if desc, ok := prop["description"].(string); ok {
					out[path+".order_status"] = desc
				}
			}
		}
		for k, v := range n {
			orderStatusDescriptions(v, path+"."+k, out)
		}
	case []any:
		for _, v := range n {
			orderStatusDescriptions(v, path+"[]", out)
		}
	}
}

func (s *ToolDescriptionsSuite) TestOrderStatusExamples_AreApprovedValues() {
	category, ok := lookup.GetCategory(s.T().Context(), lookup.CategoryOrderStatus)
	s.Require().True(ok)
	approved := map[string]bool{}
	for _, v := range category.Strings() {
		approved[v] = true
	}

	descs := map[string]string{}
	for _, tool := range s.listTools() {
		orderStatusDescriptions(tool.InputSchema, tool.Name+".input", descs)
		orderStatusDescriptions(tool.OutputSchema, tool.Name+".output", descs)
	}

	example := regexp.MustCompile(`e\.g\. ([^;,]+)`)
	checked := 0
	for path, desc := range descs {
		m := example.FindStringSubmatch(desc)
		if m == nil {
			continue
		}
		for v := range strings.SplitSeq(m[1], " or ") {
			s.True(approved[v], "%s: example %q is not an approved order_status value", path, v)
			checked++
		}
	}
	s.Positive(checked)
}

func (s *ToolDescriptionsSuite) TestBuildWrites_NameEveryVerifiedReferenceAndTheImageTool() {
	for _, tool := range []*sdkmcp.Tool{createBuildTool, updateBuildTool} {
		for _, ref := range []string{"keyboard", "switches[]", "ec_parts[]", "keycap_kits[]", "artisans[]", "plate and pcb"} {
			s.Contains(tool.Description, ref, tool.Name)
		}
	}
	s.Contains(createBuildTool.Description, "add_build_image")
}

func (s *ToolDescriptionsSuite) TestGetBuild_NamesListBuildImages() {
	s.Contains(getBuildTool.Description, "list_build_images")
}

func (s *ToolDescriptionsSuite) TestKeycapDeletes_DescribeOnDelete() {
	for _, tool := range []*sdkmcp.Tool{deleteKeycapSetTool, deleteKeycapKitTool} {
		s.Contains(tool.Description, "on_delete", tool.Name)
		s.Contains(tool.Description, `"block"`, tool.Name)
		s.Contains(tool.Description, `"cascade"`, tool.Name)
	}
}
