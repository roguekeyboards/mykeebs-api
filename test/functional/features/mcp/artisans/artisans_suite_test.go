package artisans_test

import (
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

func TestArtisans(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Artisans Suite")
}

type artisan struct {
	ID          string  `json:"id"`
	Maker       string  `json:"maker"`
	Size        *string `json:"size"`
	Material    *string `json:"material"`
	KeycapSetID *string `json:"keycap_set_id"`
	Visibility  string  `json:"visibility"`
	HasImage    bool    `json:"has_image"`
	Available   bool    `json:"available"`
}

func decodeArtisan(result *sdkmcp.CallToolResult) artisan {
	GinkgoHelper()

	out := api.DecodeStructured[struct {
		Artisan artisan `json:"artisan"`
	}](result)
	return out.Artisan
}
