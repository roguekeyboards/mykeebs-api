package keyboards_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

func TestKeyboards(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Keyboards Suite")
}

// approvedSize/approvedLayout/approvedCaseMaterial/approvedVendor are real
// values from internal/lookup/data/. approvedLayout is valid only for
// approvedSize, so approvedOtherSize lets a spec send a size that passes
// the plain keyboard_size check but is wrong for the layout, isolating the
// cross-field rule from the plain membership check.
const (
	approvedSize             = "60%"
	approvedOtherSize        = "40%"
	approvedLayout           = "WK"
	approvedCaseMaterial     = "Aluminum"
	approvedVendor           = "Amazon"
	approvedImageContentType = "image/webp"
)

type getOutput struct {
	Keyboard struct {
		ID         string  `json:"id"`
		Brand      string  `json:"brand"`
		Name       string  `json:"name"`
		Size       *string `json:"size"`
		Visibility *string `json:"visibility"`
		HasImages  bool    `json:"has_images"`
		Design     *struct {
			TopCase *struct {
				Material *string `json:"material"`
				Color    *string `json:"color"`
			} `json:"top_case"`
			BottomCase *struct{} `json:"bottom_case"`
		} `json:"design"`
		Plates []struct {
			ID       string `json:"id"`
			Material string `json:"material"`
			Purchase *struct {
				Price *float64 `json:"price"`
			} `json:"purchase"`
		} `json:"plates"`
		PCBs []struct {
			ID       string  `json:"id"`
			Firmware *string `json:"firmware"`
		} `json:"pcbs"`
		TotalCost *float64 `json:"total_cost"`
		Purchase  *struct {
			Vendor      *string  `json:"vendor"`
			Price       *float64 `json:"price"`
			Currency    *string  `json:"currency"`
			OrderStatus *string  `json:"order_status"`
		} `json:"purchase"`
	} `json:"keyboard"`
}

type listKeyboard struct {
	api.Item
	Brand       string   `json:"brand"`
	Name        string   `json:"name"`
	OrderStatus *string  `json:"order_status"`
	TotalCost   *float64 `json:"total_cost"`
	Visibility  *string  `json:"visibility"`
}

type listOutput struct {
	Keyboards  []listKeyboard `json:"keyboards"`
	NextCursor string         `json:"next_cursor"`
}

type addImageOutput struct {
	ImageID   string `json:"image_id"`
	UploadURL string `json:"upload_url"`
}

type listImagesOutput struct {
	Images []struct {
		ImageID string `json:"image_id"`
	} `json:"images"`
}

func imageIDsOf(out listImagesOutput) []string {
	ids := make([]string, 0, len(out.Images))
	for _, img := range out.Images {
		ids = append(ids, img.ImageID)
	}

	return ids
}
