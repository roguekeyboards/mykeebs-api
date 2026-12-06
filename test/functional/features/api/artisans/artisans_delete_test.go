package artisans_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Deleting an artisan", func() {
	var (
		resp       *http.Response
		client     *api.ArtisansClient
		ownerID    string
		ownerToken string
		artisanID  string
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewArtisansClient()
		artisanID = "artisan-" + uuid.NewString()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	Context("given an artisan with an image", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedArtisanWithImage(ctx, ownerID, artisanID, "up1", "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteArtisan(ctx, ownerID, artisanID)).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("deleting the artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Delete(ctx, ownerID, artisanID, ownerToken, "")
					Expect(err).NotTo(HaveOccurred())
				})

				It("deletes it", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNoContent))

					getResp, err := client.Get(ctx, ownerID, artisanID, ownerToken)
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

			When("deleting the artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Delete(ctx, ownerID, artisanID, otherToken, "")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 404 and leaves it in place", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNotFound))

					getResp, err := client.Get(ctx, ownerID, artisanID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(getResp.StatusCode).To(Equal(http.StatusOK))
				})
			})
		})
	})
})
