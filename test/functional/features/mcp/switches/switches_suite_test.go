package switches_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// approvedType/approvedStem/approvedSpringMaterial/approvedVendor are real
// values from internal/lookup/data/.
const (
	approvedType             = "Linear"
	approvedStem             = "POM"
	approvedSpringMaterial   = "Stainless Steel"
	approvedVendor           = "Amazon"
	approvedImageContentType = "image/webp"
)

func TestSwitches(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Switches Suite")
}

type getOutput struct {
	Switch struct {
		ID         string `json:"id"`
		Brand      string `json:"brand"`
		Name       string `json:"name"`
		Type       string `json:"type"`
		Visibility string `json:"visibility"`
		HasImage   bool   `json:"has_image"`
		Spring     *struct {
			Length *float64 `json:"length"`
		} `json:"spring"`
		Purchases []struct {
			Vendor *string  `json:"vendor"`
			Price  *float64 `json:"price"`
		} `json:"purchases"`
		TotalQuantity *int           `json:"total_quantity"`
		Mods          map[string]any `json:"mods"`
	} `json:"switch"`
}

type setImageOutput struct {
	UploadURL string `json:"upload_url"`
}
