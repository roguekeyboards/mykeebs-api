package deskmats_test

import (
	"encoding/json"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDeskmats(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Deskmats Suite")
}

type deskmat struct {
	ID          string   `json:"id"`
	Brand       string   `json:"brand"`
	Material    *string  `json:"material"`
	WidthMM     *float64 `json:"width_mm"`
	KeycapSetID *string  `json:"keycap_set_id"`
	Visibility  string   `json:"visibility"`
	HasImages   bool     `json:"has_images"`
}

func structured(result *sdkmcp.CallToolResult, out any) {
	GinkgoHelper()

	raw, err := json.Marshal(result.StructuredContent)
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(raw, out)).To(Succeed())
}

func decodeDeskmat(result *sdkmcp.CallToolResult) deskmat {
	GinkgoHelper()

	var out struct {
		Deskmat deskmat `json:"deskmat"`
	}
	structured(result, &out)
	return out.Deskmat
}
