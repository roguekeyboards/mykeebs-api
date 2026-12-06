package deskmats_test

import (
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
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

func decodeDeskmat(result *sdkmcp.CallToolResult) deskmat {
	GinkgoHelper()

	out := api.DecodeStructured[struct {
		Deskmat deskmat `json:"deskmat"`
	}](result)
	return out.Deskmat
}
