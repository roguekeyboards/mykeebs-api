package deskmats_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Deleting a deskmat", func() {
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

	Context("given a deskmat with an image", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmatWithImage(ctx, ownerID, deskmatID, "front", "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteDeskmat(ctx, ownerID, deskmatID)).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("deleting the deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Delete(ctx, ownerID, deskmatID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
				})

				It("deletes it", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNoContent))

					getResp, err := client.Get(ctx, ownerID, deskmatID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(getResp.StatusCode).To(Equal(http.StatusNotFound))
				})
			})
		})

		Context("given the caller is another user", func() {
			var otherToken string

			BeforeEach(func(ctx SpecContext) {
				var err error
				otherToken, _, err = api.NewAuthIdentity(ctx)
				Expect(err).NotTo(HaveOccurred())
			})

			When("deleting the deskmat", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Delete(ctx, ownerID, deskmatID, otherToken)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 404 and leaves it in place", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNotFound))

					getResp, err := client.Get(ctx, ownerID, deskmatID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(getResp.StatusCode).To(Equal(http.StatusOK))
				})
			})
		})
	})
})
