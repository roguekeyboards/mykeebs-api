package deskmats_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Listing deskmats", func() {
	var (
		resp       *http.Response
		client     *api.DeskmatsClient
		ownerID    string
		ownerToken string
		publicID   string
		privateID  string
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewDeskmatsClient()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	Context("given a public and a private deskmat", func() {
		BeforeEach(func(ctx SpecContext) {
			publicID = "public-deskmat-" + uuid.NewString()
			privateID = "private-deskmat-" + uuid.NewString()
			Expect(db.SeedDeskmat(ctx, ownerID, publicID, "", "public")).To(Succeed())
			Expect(db.SeedDeskmat(ctx, ownerID, privateID, "", "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteDeskmat(ctx, ownerID, publicID)).To(Succeed())
			Expect(db.DeleteDeskmat(ctx, ownerID, privateID)).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("listing the owner's deskmats", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.List(ctx, ownerID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns both", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					Expect(decodeDeskmatIDs(resp)).To(ConsistOf(publicID, privateID))
				})
			})
		})

		Context("given the caller is anonymous", func() {
			When("listing the owner's deskmats", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.List(ctx, ownerID, "")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns only the public one", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					Expect(decodeDeskmatIDs(resp)).To(ConsistOf(publicID))
				})
			})
		})
	})
})
