package deskmats_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Creating a deskmat", func() {
	var (
		resp       *http.Response
		client     *api.DeskmatsClient
		ownerID    string
		ownerToken string
		created    deskmat
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewDeskmatsClient()
		created = deskmat{}

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func(ctx SpecContext) {
		if created.ID != "" {
			Expect(db.DeleteDeskmat(ctx, ownerID, created.ID)).To(Succeed())
		}
	})

	create := func(ctx SpecContext, token, body string) {
		var err error
		resp, err = client.Create(ctx, ownerID, token, body)
		Expect(err).NotTo(HaveOccurred())
		if resp.StatusCode == http.StatusCreated {
			created = decodeDeskmat(resp)
		}
	}

	Context("given the caller is the owner", func() {
		Context("given one of the caller's keycap sets", func() {
			var keycapSetID string

			BeforeEach(func(ctx SpecContext) {
				keycapSetID = "deskmat-set-" + uuid.NewString()
				Expect(db.SeedKeycapSet(ctx, ownerID, keycapSetID, "private")).To(Succeed())
			})

			AfterEach(func(ctx SpecContext) {
				Expect(db.DeleteKeycapSet(ctx, ownerID, keycapSetID)).To(Succeed())
			})

			When("creating a deskmat that goes with it", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"brand":"Omnitype","name":"Deskpad","width_mm":900,"height_mm":400,`+
						`"thickness_mm":4,"material":"Rough","stitched_edges":true,"keycap_set_id":"`+keycapSetID+`",`+
						`"purchase":{"vendor":"Omnitype","price":35,"order_date":"2026-10-01"},"visibility":"public"}`)
				})

				It("creates the deskmat with every field and the keycap set resolved", func() {
					By("returning 201 Created with a server-generated id")
					Expect(resp.StatusCode).To(Equal(http.StatusCreated))
					Expect(created.ID).NotTo(BeEmpty())

					By("returning the fields sent")
					Expect(created.WidthMM).To(HaveValue(BeEquivalentTo(900)))
					Expect(created.HeightMM).To(HaveValue(BeEquivalentTo(400)))
					Expect(created.ThicknessMM).To(HaveValue(BeEquivalentTo(4)))
					Expect(created.Material).To(HaveValue(Equal("Rough")))
					Expect(created.StitchedEdges).To(HaveValue(BeTrue()))
					Expect(created.Purchase.Price).To(HaveValue(BeEquivalentTo(35)))

					By("resolving the keycap set to its brand and name")
					Expect(created.KeycapSet).NotTo(BeNil())
					Expect(created.KeycapSet.ID).To(Equal(keycapSetID))
					Expect(created.KeycapSet.Brand).To(Equal("GMK"))
					Expect(created.KeycapSet.Name).To(Equal("Laser"))
				})
			})
		})

		Context("given a keycap set id that isn't in the caller's collection", func() {
			When("creating a deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"brand":"Omnitype","name":"Deskpad","keycap_set_id":"`+uuid.NewString()+`","visibility":"public"}`)
				})

				It("returns 400 naming keycap_set_id", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(api.InvalidParamNames(resp)).To(ConsistOf("keycap_set_id"))
				})
			})
		})

		Context("given a material that isn't an approved lookup value", func() {
			When("creating a deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"brand":"Omnitype","name":"Deskpad","material":"Plywood","visibility":"public"}`)
				})

				It("returns 400 naming material", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(api.InvalidParamNames(resp)).To(ConsistOf("material"))
				})
			})
		})

		Context("given a zero width", func() {
			When("creating a deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					create(ctx, ownerToken, `{"brand":"Omnitype","name":"Deskpad","width_mm":0,"visibility":"public"}`)
				})

				It("returns 400 naming width_mm", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(api.InvalidParamNames(resp)).To(ConsistOf("width_mm"))
				})
			})
		})
	})

	Context("given the caller is anonymous", func() {
		When("creating a deskmat", func() {
			BeforeEach(func(ctx SpecContext) {
				create(ctx, "", `{"brand":"Omnitype","name":"Deskpad","visibility":"public"}`)
			})

			It("returns 401", func() {
				Expect(resp.StatusCode).To(Equal(http.StatusUnauthorized))
			})
		})
	})
})
