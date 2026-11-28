package deskmats_test

import (
	"encoding/json"
	"net/http"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDeskmats(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "REST Deskmats Suite")
}

type deskmat struct {
	ID            string   `json:"id"`
	Brand         string   `json:"brand"`
	Name          string   `json:"name"`
	WidthMM       *float64 `json:"width_mm"`
	HeightMM      *float64 `json:"height_mm"`
	ThicknessMM   *float64 `json:"thickness_mm"`
	Material      *string  `json:"material"`
	StitchedEdges *bool    `json:"stitched_edges"`
	KeycapSet     *struct {
		ID    string `json:"id"`
		Brand string `json:"brand"`
		Name  string `json:"name"`
	} `json:"keycap_set"`
	Purchase *struct {
		Vendor *string  `json:"vendor"`
		Price  *float64 `json:"price"`
	} `json:"purchase"`
	Notes      *string `json:"notes"`
	Visibility *string `json:"visibility"`
	Images     []struct {
		ImageID string `json:"image_id"`
		URL     string `json:"url"`
	} `json:"images"`
}

func decodeDeskmat(r *http.Response) deskmat {
	GinkgoHelper()

	var got deskmat
	Expect(json.NewDecoder(r.Body).Decode(&got)).To(Succeed())
	return got
}

func decodeDeskmatIDs(r *http.Response) []string {
	GinkgoHelper()

	var page struct {
		Items []deskmat `json:"items"`
	}
	Expect(json.NewDecoder(r.Body).Decode(&page)).To(Succeed())
	ids := make([]string, len(page.Items))
	for i, d := range page.Items {
		ids[i] = d.ID
	}
	return ids
}

func invalidParamNames(r *http.Response) []string {
	GinkgoHelper()

	var got struct {
		InvalidParams []struct {
			Name string `json:"name"`
		} `json:"invalid_params"`
	}
	Expect(json.NewDecoder(r.Body).Decode(&got)).To(Succeed())
	names := make([]string, len(got.InvalidParams))
	for i, p := range got.InvalidParams {
		names[i] = p.Name
	}
	return names
}
