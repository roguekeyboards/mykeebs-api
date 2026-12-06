package ec_parts_test

import (
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

func TestECParts(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP EC Parts Suite")
}

type ecPart struct {
	ID         string `json:"id"`
	Brand      string `json:"brand"`
	PartType   string `json:"part_type"`
	Visibility string `json:"visibility"`
	HasImage   bool   `json:"has_image"`
	Rings      *struct {
		Material  *string  `json:"material"`
		Thickness *float64 `json:"thickness"`
	} `json:"rings"`
	Housings *struct {
		Size *string `json:"size"`
	} `json:"housings"`
	Purchases []struct {
		Vendor *string `json:"vendor"`
	} `json:"purchases"`
	TotalQuantity *int     `json:"total_quantity"`
	OrderStatus   *string  `json:"order_status"`
	TotalCost     *float64 `json:"total_cost"`
}

func decodePart(result *sdkmcp.CallToolResult) ecPart {
	GinkgoHelper()

	out := api.DecodeStructured[struct {
		ECPart ecPart `json:"ec_part"`
	}](result)
	return out.ECPart
}

func decodePartIDs(result *sdkmcp.CallToolResult) []string {
	GinkgoHelper()

	out := api.DecodeStructured[struct {
		ECParts []ecPart `json:"ec_parts"`
	}](result)
	ids := make([]string, len(out.ECParts))
	for i, p := range out.ECParts {
		ids[i] = p.ID
	}
	return ids
}
