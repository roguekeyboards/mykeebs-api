package switches_test

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/images"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/moderation"
)

type splitSwitch struct {
	ID        string         `json:"id"`
	Mods      map[string]any `json:"mods"`
	Available int            `json:"available_quantity"`
	Purchases []struct {
		Quantity int     `json:"quantity"`
		Price    float64 `json:"price"`
	} `json:"purchases"`
	Image *struct {
		URL *string `json:"url"`
	} `json:"image"`
}

var _ = Describe("Splitting a switch", func() {
	var (
		resp       *http.Response
		client     *api.SwitchesClient
		ownerID    string
		ownerToken string
		switchID   string
		imageKey   string
		created    splitSwitch
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		created = splitSwitch{}
		client = api.NewSwitchesClient()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	Context("given a switch with a Delivered purchase of 70 and an approved image", func() {
		BeforeEach(func(ctx SpecContext) {
			switchID = "split-switch-" + uuid.NewString()
			var err error
			imageKey, err = db.SeedDeliveredSwitchWithApprovedImage(ctx, ownerID, switchID)
			Expect(err).NotTo(HaveOccurred())
			Expect(images.Put(ctx, imageKey)).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
			Expect(images.Delete(ctx, imageKey)).To(Succeed())
			if created.ID != "" {
				img, err := db.GetSwitchImage(ctx, ownerID, created.ID)
				Expect(err).NotTo(HaveOccurred())
				if img.Path != "" {
					Expect(images.Delete(ctx, img.Path)).To(Succeed())
				}
				Expect(db.DeleteSwitch(ctx, ownerID, created.ID)).To(Succeed())
			}
		})

		Context("given 20 of them were lubed", func() {
			When("splitting them off", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Split(ctx, ownerID, switchID, ownerToken,
						`{"purchases":[{"purchase":0,"count":20}],"mods":{"stem":{"lube":"Krytox 205g0"}}}`)
					Expect(err).NotTo(HaveOccurred())
					if resp.StatusCode == http.StatusCreated {
						Expect(json.NewDecoder(resp.Body).Decode(&created)).To(Succeed())
					}
				})

				It("creates a modded switch with their share of the purchase and a copy of the image", func(ctx SpecContext) {
					By("returning 201 with the new switch")
					Expect(resp.StatusCode).To(Equal(http.StatusCreated))
					Expect(created.ID).NotTo(Equal(switchID))
					Expect(created.Mods).To(Equal(map[string]any{"stem": map[string]any{"lube": "Krytox 205g0"}}))
					Expect(created.Purchases).To(HaveLen(1))
					Expect(created.Purchases[0].Quantity).To(Equal(20))
					Expect(created.Purchases[0].Price).To(BeNumerically("==", 12.86))
					Expect(created.Available).To(Equal(20))

					By("copying the image object to the new switch")
					Expect(created.Image).NotTo(BeNil())
					img, err := db.GetSwitchImage(ctx, ownerID, created.ID)
					Expect(err).NotTo(HaveOccurred())
					Expect(img.Status).To(Equal("approved"))
					Expect(img.Path).NotTo(Equal(imageKey))
					Expect(images.Exists(ctx, img.Path)).To(BeTrue())

					By("leaving the original the rest of the purchase")
					getResp, err := client.Get(ctx, ownerID, switchID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(getResp.StatusCode).To(Equal(http.StatusOK))
					var original splitSwitch
					Expect(json.NewDecoder(getResp.Body).Decode(&original)).To(Succeed())
					Expect(original.Purchases).To(HaveLen(1))
					Expect(original.Purchases[0].Quantity).To(Equal(50))
					Expect(original.Purchases[0].Price).To(BeNumerically("==", 32.14))
					Expect(original.Available).To(Equal(50))
					Expect(original.Mods).To(BeNil())
				})
			})
		})

		Context("given 20 were split off with a copy of the image", func() {
			BeforeEach(func(ctx SpecContext) {
				splitResp, err := client.Split(ctx, ownerID, switchID, ownerToken,
					`{"purchases":[{"purchase":0,"count":20}],"mods":{"stem":{"lube":"Krytox 205g0"}}}`)
				Expect(err).NotTo(HaveOccurred())
				Expect(splitResp.StatusCode).To(Equal(http.StatusCreated))
				Expect(json.NewDecoder(splitResp.Body).Decode(&created)).To(Succeed())
			})

			When("an operator takes down the original's image", func() {
				BeforeEach(func(ctx SpecContext) {
					Expect(moderation.Reject(ctx, imageKey, "takedown")).To(Succeed())
				})

				It("takes down the copy too", func(ctx SpecContext) {
					Expect(db.GetSwitchImage(ctx, ownerID, switchID)).To(HaveField("Status", "rejected"))
					Expect(db.GetSwitchImage(ctx, ownerID, created.ID)).To(HaveField("Status", "rejected"))
				})
			})
		})

		Context("given a count over the purchase's quantity", func() {
			When("splitting them off", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Split(ctx, ownerID, switchID, ownerToken,
						`{"purchases":[{"purchase":0,"count":71}],"mods":{"stem":{"lube":"Krytox 205g0"}}}`)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 400 naming the count", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(resp.Header.Get("Content-Type")).To(Equal("application/problem+json"))
					var got struct {
						InvalidParams []struct {
							Name string `json:"name"`
						} `json:"invalid_params"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&got)).To(Succeed())
					Expect(got.InvalidParams).To(HaveLen(1))
					Expect(got.InvalidParams[0].Name).To(Equal("purchases[0].count"))
				})
			})
		})
	})
})
