package keycapsets_test

import (
	"encoding/json"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

const (
	approvedProfile          = "Cherry/CYL"
	approvedMaterial         = "PBT"
	approvedLegendMethod     = "Dye-Sublimation"
	approvedImageContentType = "image/webp"
)

func TestKeycapSets(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "REST Keycap Sets Suite")
}

func awaitKitImageURL(ctx SpecContext, client *api.KeycapSetsClient, ownerID, keycapSetID, kitID, token string) string {
	GinkgoHelper()
	var imageURL string
	Eventually(func(g Gomega) {
		resp, err := client.Get(ctx, ownerID, keycapSetID, token)
		g.Expect(err).NotTo(HaveOccurred())
		defer func() { _ = resp.Body.Close() }()
		var set struct {
			Kits []struct {
				KitID string `json:"kit_id"`
				Image *struct {
					URL string `json:"url"`
				} `json:"image"`
			} `json:"kits"`
		}
		g.Expect(json.NewDecoder(resp.Body).Decode(&set)).To(Succeed())
		g.Expect(set.Kits).To(ContainElement(HaveField("KitID", kitID)))
		for _, kit := range set.Kits {
			if kit.KitID == kitID {
				g.Expect(kit.Image).NotTo(BeNil())
				g.Expect(kit.Image.URL).NotTo(BeEmpty())
				imageURL = kit.Image.URL
			}
		}
	}).WithTimeout(90 * time.Second).WithPolling(time.Second).Should(Succeed())
	return imageURL
}
