package deskmats_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Getting a deskmat", func() {
	var (
		resp       *http.Response
		client     *api.DeskmatsClient
		ownerID    string
		ownerToken string
		deskmatID  string
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewDeskmatsClient()
		deskmatID = "deskmat-" + uuid.NewString()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteDeskmat(ctx, ownerID, deskmatID)).To(Succeed())
	})

	get := func(ctx SpecContext, token string) {
		var err error
		resp, err = client.Get(ctx, ownerID, deskmatID, token)
		Expect(err).NotTo(HaveOccurred())
	}

	Context("given a public deskmat with one of the owner's keycap sets", func() {
		var keycapSetID string

		BeforeEach(func(ctx SpecContext) {
			keycapSetID = "deskmat-set-" + uuid.NewString()
			Expect(db.SeedKeycapSet(ctx, ownerID, keycapSetID, "private")).To(Succeed())
			Expect(db.SeedDeskmat(ctx, ownerID, deskmatID, keycapSetID, "public")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteKeycapSet(ctx, ownerID, keycapSetID)).To(Succeed())
		})

		Context("given the caller is anonymous", func() {
			When("getting the deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					get(ctx, "")
				})

				It("returns the deskmat with its keycap set but no price or visibility", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					got := decodeDeskmat(resp)

					By("returning the stored fields")
					Expect(got.ID).To(Equal(deskmatID))
					Expect(got.Material).To(HaveValue(Equal("Rough")))
					Expect(got.WidthMM).To(HaveValue(BeEquivalentTo(900)))

					By("resolving the keycap set, even though the set itself is private")
					Expect(got.KeycapSet).NotTo(BeNil())
					Expect(got.KeycapSet.ID).To(Equal(keycapSetID))
					Expect(got.KeycapSet.Name).To(Equal("Laser"))

					By("omitting the price and visibility")
					Expect(got.Purchase).NotTo(BeNil())
					Expect(got.Purchase.Price).To(BeNil())
					Expect(got.Visibility).To(BeNil())
				})
			})
		})
	})

	Context("given a deskmat whose keycap set has been deleted", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmat(ctx, ownerID, deskmatID, "deleted-set-"+uuid.NewString(), "private")).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("getting the deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					get(ctx, ownerToken)
				})

				It("returns the deskmat without a keycap set", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					got := decodeDeskmat(resp)
					Expect(got.KeycapSet).To(BeNil())
					Expect(got.Purchase.Price).To(HaveValue(BeEquivalentTo(35)))
				})
			})
		})
	})

	Context("given a private deskmat", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmat(ctx, ownerID, deskmatID, "", "private")).To(Succeed())
		})

		Context("given the caller is another user", func() {
			When("getting the deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					otherToken, _, err := api.NewAuthIdentity(ctx)
					Expect(err).NotTo(HaveOccurred())
					get(ctx, otherToken)
				})

				It("returns 404", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
				})
			})
		})
	})
})
