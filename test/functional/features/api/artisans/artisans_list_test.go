package artisans_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Listing artisans", func() {
	var (
		resp       *http.Response
		client     *api.ArtisansClient
		ownerID    string
		ownerToken string
		publicID   string
		privateID  string
	)

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewArtisansClient()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	Context("given a public and a private artisan", func() {
		BeforeEach(func(ctx SpecContext) {
			publicID = "public-artisan-" + uuid.NewString()
			privateID = "private-artisan-" + uuid.NewString()
			Expect(db.SeedArtisan(ctx, ownerID, publicID, "", "public")).To(Succeed())
			Expect(db.SeedArtisan(ctx, ownerID, privateID, "", "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteArtisan(ctx, ownerID, publicID)).To(Succeed())
			Expect(db.DeleteArtisan(ctx, ownerID, privateID)).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("listing the owner's artisans", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.List(ctx, ownerID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns both", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					Expect(decodeArtisanIDs(resp)).To(ConsistOf(publicID, privateID))
				})
			})
		})

		Context("given the caller is anonymous", func() {
			When("listing the owner's artisans", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.List(ctx, ownerID, "")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns only the public one", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					Expect(decodeArtisanIDs(resp)).To(ConsistOf(publicID))
				})
			})
		})
	})

	Context("given an artisan that goes with a keycap set and one that doesn't", func() {
		var keycapSetID, withSetID, withoutSetID string

		BeforeEach(func(ctx SpecContext) {
			keycapSetID = "artisan-set-" + uuid.NewString()
			withSetID = "with-set-artisan-" + uuid.NewString()
			withoutSetID = "without-set-artisan-" + uuid.NewString()
			Expect(db.SeedArtisan(ctx, ownerID, withSetID, keycapSetID, "public")).To(Succeed())
			Expect(db.SeedArtisan(ctx, ownerID, withoutSetID, "", "public")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteArtisan(ctx, ownerID, withSetID)).To(Succeed())
			Expect(db.DeleteArtisan(ctx, ownerID, withoutSetID)).To(Succeed())
		})

		Context("given the caller is anonymous", func() {
			When("listing the owner's artisans for that keycap set", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ListByKeycapSet(ctx, ownerID, keycapSetID, "")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns only the one that goes with it", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					Expect(decodeArtisanIDs(resp)).To(ConsistOf(withSetID))
				})
			})
		})
	})
})
