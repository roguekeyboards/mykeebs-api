package artisans_test

import (
	"encoding/json"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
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

func structured(result *sdkmcp.CallToolResult, out any) {
	GinkgoHelper()

	raw, err := json.Marshal(result.StructuredContent)
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(raw, out)).To(Succeed())
}

func decodeArtisan(result *sdkmcp.CallToolResult) artisan {
	GinkgoHelper()

	var out struct {
		Artisan artisan `json:"artisan"`
	}
	structured(result, &out)
	return out.Artisan
}
