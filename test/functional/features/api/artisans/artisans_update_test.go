package artisans_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Updating an artisan", func() {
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
			When("replacing the artisan with fewer fields", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Update(ctx, ownerID, artisanID, ownerToken,
						`{"maker":"Jelly Key","name":"Zen Pond","material":"Resin","visibility":"public"}`)
					Expect(err).NotTo(HaveOccurred())
				})

				It("replaces every field and keeps the image", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					got := decodeArtisan(resp)

					By("returning the new fields")
					Expect(got.Maker).To(Equal("Jelly Key"))
					Expect(got.Material).To(HaveValue(Equal("Resin")))

					By("clearing the fields left out")
					Expect(got.Size).To(BeNil())
					Expect(got.Row).To(BeNil())
					Expect(got.Purchase).To(BeNil())

					By("keeping the image")
					Expect(got.Image).NotTo(BeNil())
				})
			})
		})
	})

	Context("given no artisan with that id", func() {
		Context("given the caller is the owner", func() {
			When("updating it", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Update(ctx, ownerID, artisanID, ownerToken,
						`{"maker":"Jelly Key","name":"Zen Pond","visibility":"public"}`)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 404", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
				})
			})
		})
	})
})
