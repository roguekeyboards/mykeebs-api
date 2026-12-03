package artisans_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Getting an artisan", func() {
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

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteArtisan(ctx, ownerID, artisanID)).To(Succeed())
	})

	get := func(ctx SpecContext, token string) {
		var err error
		resp, err = client.Get(ctx, ownerID, artisanID, token)
		Expect(err).NotTo(HaveOccurred())
	}

	Context("given a public artisan with one of the owner's keycap sets", func() {
		var keycapSetID string

		BeforeEach(func(ctx SpecContext) {
			keycapSetID = "artisan-set-" + uuid.NewString()
			Expect(db.SeedKeycapSet(ctx, ownerID, keycapSetID, "private")).To(Succeed())
			Expect(db.SeedArtisan(ctx, ownerID, artisanID, keycapSetID, "public")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteKeycapSet(ctx, ownerID, keycapSetID)).To(Succeed())
		})

		Context("given the caller is anonymous", func() {
			When("getting the artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					get(ctx, "")
				})

				It("returns the artisan with its keycap set but no price or visibility", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					got := decodeArtisan(resp)

					By("returning the stored fields")
					Expect(got.ID).To(Equal(artisanID))
					Expect(got.Material).To(HaveValue(Equal("Brass")))
					Expect(got.Size).To(HaveValue(Equal("2.25U")))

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

	Context("given an artisan whose keycap set has been deleted", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedArtisan(ctx, ownerID, artisanID, "deleted-set-"+uuid.NewString(), "private")).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("getting the artisan", func() {
				BeforeEach(func(ctx SpecContext) {
					get(ctx, ownerToken)
				})

				It("returns the artisan without a keycap set", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					got := decodeArtisan(resp)
					Expect(got.KeycapSet).To(BeNil())
					Expect(got.Purchase.Price).To(HaveValue(BeEquivalentTo(95)))
				})
			})
		})
	})

	Context("given a private artisan", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedArtisan(ctx, ownerID, artisanID, "", "private")).To(Succeed())
		})

		Context("given the caller is another user", func() {
			When("getting the artisan", func() {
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
