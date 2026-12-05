package switches_test

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

type hiddenPricePurchase struct {
	Vendor   *string  `json:"vendor"`
	Price    *float64 `json:"price"`
	Quantity int      `json:"quantity"`
}

var _ = Describe("Hiding a switch's purchase prices", func() {
	var (
		resp    *http.Response
		client  *api.SwitchesClient
		ownerID string
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewSwitchesClient()

		var err error
		_, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	Context("given a public switch with a priced purchase", func() {
		var switchID string

		BeforeEach(func(ctx SpecContext) {
			switchID = "priced-switch-" + uuid.NewString()
			Expect(db.SeedSwitch(ctx, ownerID, switchID, "public")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
		})

		Context("given the caller is a different authenticated user", func() {
			var token string

			BeforeEach(func(ctx SpecContext) {
				var err error
				token, _, err = api.NewAuthIdentity(ctx)
				Expect(err).NotTo(HaveOccurred())
			})

			When("getting the switch", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Get(ctx, ownerID, switchID, token)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns the purchase without its price", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))

					var got struct {
						Purchases []hiddenPricePurchase `json:"purchases"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&got)).To(Succeed())
					Expect(got.Purchases).To(Equal([]hiddenPricePurchase{{Vendor: new("NovelKeys"), Quantity: 70}}))
				})
			})

			When("listing switches", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.List(ctx, ownerID, token, -1)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns the purchase without its price, as getting it does", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))

					var page struct {
						Items []struct {
							ID        string                `json:"id"`
							Purchases []hiddenPricePurchase `json:"purchases"`
						} `json:"items"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&page)).To(Succeed())
					Expect(page.Items).To(ContainElement(SatisfyAll(
						HaveField("ID", switchID),
						HaveField("Purchases", Equal([]hiddenPricePurchase{{Vendor: new("NovelKeys"), Quantity: 70}})),
					)))
				})
			})
		})
	})
})
