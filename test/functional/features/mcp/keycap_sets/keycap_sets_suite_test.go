package keycapsets_test

import (
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

func TestKeycapSets(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Keycap Sets Suite")
}

// approvedProfile/approvedMaterial/approvedLegendMethod/approvedImageContentType/
// approvedVendor/approvedOrderStatus are real values from internal/lookup/data/, matching
// what the REST keycap-sets suite and the MCP keyboards suite already use
// for the same lookup categories.
const (
	approvedProfile          = "Cherry/CYL"
	approvedMaterial         = "PBT"
	approvedLegendMethod     = "Dye-Sublimation"
	approvedImageContentType = "image/webp"
	approvedVendor           = "Amazon"
	approvedOrderStatus      = "Ordered"
)

type keycapKitPurchase struct {
	Vendor      *string  `json:"vendor"`
	Price       *float64 `json:"price"`
	OrderStatus *string  `json:"order_status"`
}

type keycapKit struct {
	KitID    string             `json:"kit_id"`
	Name     string             `json:"name"`
	HasImage bool               `json:"has_image"`
	Purchase *keycapKitPurchase `json:"purchase"`
}

type keycapSet struct {
	ID           string      `json:"id"`
	Brand        string      `json:"brand"`
	Name         string      `json:"name"`
	Profile      *string     `json:"profile"`
	Material     *string     `json:"material"`
	LegendMethod *string     `json:"legend_method"`
	Notes        *string     `json:"notes"`
	Visibility   string      `json:"visibility"`
	Kits         []keycapKit `json:"kits"`
	PrimaryKitID *string     `json:"primary_kit_id"`
	TotalCost    *float64    `json:"total_cost"`
	Currency     *string     `json:"currency"`
}

type getOutput struct {
	KeycapSet keycapSet `json:"keycap_set"`
}

type kitOutput struct {
	KeycapKit keycapKit `json:"keycap_kit"`
}

type listedKeycapSet struct {
	api.Item
	Brand              string   `json:"brand"`
	Name               string   `json:"name"`
	Profile            *string  `json:"profile"`
	PrimaryKitID       *string  `json:"primary_kit_id"`
	PrimaryKitHasImage bool     `json:"primary_kit_has_image"`
	TotalCost          *float64 `json:"total_cost"`
}

type listOutput struct {
	KeycapSets []listedKeycapSet `json:"keycap_sets"`
	NextCursor string            `json:"next_cursor"`
}

func decodeUploadURL(result *sdkmcp.CallToolResult) string {
	GinkgoHelper()

	out := api.DecodeStructured[struct {
		UploadURL string `json:"upload_url"`
	}](result)

	return out.UploadURL
}
