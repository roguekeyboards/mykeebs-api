package deskmats_test

import (
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Updating a deskmat", func() {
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
			When("replacing the deskmat with fewer fields", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Update(ctx, ownerID, deskmatID, ownerToken,
						`{"brand":"NovelKeys","name":"Cork Deskpad","material":"Cork","visibility":"public"}`)
					Expect(err).NotTo(HaveOccurred())
				})

				It("replaces every field and keeps the image", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusOK))
					got := decodeDeskmat(resp)

					By("returning the new fields")
					Expect(got.Brand).To(Equal("NovelKeys"))
					Expect(got.Material).To(HaveValue(Equal("Cork")))

					By("clearing the fields left out")
					Expect(got.WidthMM).To(BeNil())
					Expect(got.StitchedEdges).To(BeNil())
					Expect(got.Purchase).To(BeNil())

					By("keeping the image")
					Expect(got.Images).To(HaveLen(1))
					Expect(got.Images[0].ImageID).To(Equal("front"))
				})
			})
		})
	})

	Context("given no deskmat with that id", func() {
		Context("given the caller is the owner", func() {
			When("updating it", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.Update(ctx, ownerID, deskmatID, ownerToken,
						`{"brand":"NovelKeys","name":"Cork Deskpad","visibility":"public"}`)
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 404", func() {
					Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
				})
			})
		})
	})
})
