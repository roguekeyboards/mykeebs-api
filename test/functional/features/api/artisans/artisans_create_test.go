package artisans_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Creating an artisan", func() {
	var (
		resp       *http.Response
		client     *api.ArtisansClient
		ownerID    string
		ownerToken string
		created    artisan
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewArtisansClient()
		created = artisan{}

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func(ctx SpecContext) {
		if created.ID != "" {
			Expect(db.DeleteArtisan(ctx, ownerID, created.ID)).To(Succeed())
		}
	})

	create := func(ctx SpecContext, token, body string) {
		var err error
		resp, err = client.Create(ctx, ownerID, token, body)
		Expect(err).NotTo(HaveOccurred())
		if resp.StatusCode == http.StatusCreated {
			created = decodeArtisan(resp)
		}
	}

	Context("given the caller is the owner", func() {
		Context("given one of the caller's keycap sets", func() {
			var keycapSetID string

			BeforeEach(func(ctx SpecContext) {
				keycapSetID = "artisan-set-" + uuid.NewString()
				Expect(db.SeedKeycapSet(ctx, ownerID, keycapSetID, "private")).To(Succeed())
			})

			AfterEach(func(ctx SpecContext) {
				Expect(db.DeleteKeycapSet(ctx, ownerID, keycapSetID)).To(Succeed())
			})

			When("creating an artisan that goes with it", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"maker":"Rama Works","name":"Enter","colorway":"Copper","size":"2.25U",`+
						`"profile":"Cherry/CYL","row":"R3","material":"Brass","keycap_set_id":"`+keycapSetID+`",`+
						`"purchase":{"vendor":"CannonKeys","price":95,"order_date":"2026-10-01"},"visibility":"public"}`)
				})

				It("creates the artisan with every field and the keycap set resolved", func() {
					By("returning 201 Created with a server-generated id")
					Expect(resp.StatusCode).To(Equal(http.StatusCreated))
					Expect(created.ID).NotTo(BeEmpty())

					By("returning the fields sent")
					Expect(created.Colorway).To(HaveValue(Equal("Copper")))
					Expect(created.Size).To(HaveValue(Equal("2.25U")))
					Expect(created.Profile).To(HaveValue(Equal("Cherry/CYL")))
					Expect(created.Row).To(HaveValue(Equal("R3")))
					Expect(created.Material).To(HaveValue(Equal("Brass")))
					Expect(created.Purchase.Price).To(HaveValue(BeEquivalentTo(95)))

					By("resolving the keycap set to its brand and name")
					Expect(created.KeycapSet).NotTo(BeNil())
					Expect(created.KeycapSet.ID).To(Equal(keycapSetID))
					Expect(created.KeycapSet.Brand).To(Equal("GMK"))
					Expect(created.KeycapSet.Name).To(Equal("Laser"))
				})
			})
		})

		Context("given a keycap set id that isn't in the caller's collection", func() {
			When("creating an artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"maker":"Rama Works","name":"Enter","keycap_set_id":"`+uuid.NewString()+`","visibility":"public"}`)
				})

				It("returns 400 naming keycap_set_id", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(api.InvalidParamNames(resp)).To(ConsistOf("keycap_set_id"))
				})
			})
		})

		Context("given a material that isn't an approved lookup value", func() {
			When("creating an artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"maker":"Rama Works","name":"Enter","material":"Cheese","visibility":"public"}`)
				})

				It("returns 400 naming material", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(api.InvalidParamNames(resp)).To(ConsistOf("material"))
				})
			})
		})

		Context("given a size that isn't an approved lookup value", func() {
			When("creating an artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"maker":"Rama Works","name":"Enter","size":"9U","visibility":"public"}`)
				})

				It("returns 400 naming size", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(api.InvalidParamNames(resp)).To(ConsistOf("size"))
				})
			})
		})
	})

	Context("given the caller is anonymous", func() {
		When("creating an artisan", func() {
			BeforeEach(func(ctx SpecContext) {
				create(ctx, "", `{"maker":"Rama Works","name":"Enter","visibility":"public"}`)
			})

			It("returns 401", func() {
				Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))
			})
		})
	})
})
