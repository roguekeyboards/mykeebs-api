package artisans_test

import (
	"encoding/json"
	"net/http"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestArtisans(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "REST Artisans Suite")
}

type artisan struct {
	ID        string  `json:"id"`
	Maker     string  `json:"maker"`
	Name      string  `json:"name"`
	Colorway  *string `json:"colorway"`
	Size      *string `json:"size"`
	Profile   *string `json:"profile"`
	Row       *string `json:"row"`
	Material  *string `json:"material"`
	KeycapSet *struct {
		ID    string `json:"id"`
		Brand string `json:"brand"`
		Name  string `json:"name"`
	} `json:"keycap_set"`
	Purchase *struct {
		Vendor *string  `json:"vendor"`
		Price  *float64 `json:"price"`
	} `json:"purchase"`
	Available  bool    `json:"available"`
	Notes      *string `json:"notes"`
	Visibility *string `json:"visibility"`
	Image      *struct {
		URL *string `json:"url"`
	} `json:"image"`
}

func decodeArtisan(r *http.Response) artisan {
	GinkgoHelper()

	var got artisan
	Expect(json.NewDecoder(r.Body).Decode(&got)).To(Succeed())
	return got
}

func decodeArtisanIDs(r *http.Response) []string {
	GinkgoHelper()

	var page struct {
		Items []artisan `json:"items"`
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
