package builds_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

func TestBuilds(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MCP Builds Suite")
}

// approvedStabilizer/approvedStabilizerMountType/approvedCaseMountType/
// approvedDurometer are real values from internal/lookup/data/, matching
// what the REST builds suite uses for the same lookup categories.
const (
	approvedStabilizer      = "Durock v3"
	approvedStabilizerMount = "Screw-in"
	approvedCaseMountType   = "Gasket Mount"
	approvedDurometer       = "70A"
)

type buildStabs struct {
	Name      *string  `json:"name"`
	MountType *string  `json:"mount_type"`
	Price     *float64 `json:"price"`
}

type build struct {
	ID         string      `json:"id"`
	Keyboard   string      `json:"keyboard"`
	Visibility string      `json:"visibility"`
	HasImages  bool        `json:"has_images"`
	Stabs      *buildStabs `json:"stabs"`
	TotalCost  *float64    `json:"total_cost"`
	Currency   *string     `json:"currency"`
}

type createOutput struct {
	Build build `json:"build"`
}

type listedBuildKeyboard struct {
	Brand string `json:"brand"`
	Name  string `json:"name"`
}

type listedBuild struct {
	api.Item
	KeyboardID string               `json:"keyboard_id"`
	Keyboard   *listedBuildKeyboard `json:"keyboard"`
}

type listBuildsOutput struct {
	Builds     []listedBuild `json:"builds"`
	NextCursor string        `json:"next_cursor"`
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
