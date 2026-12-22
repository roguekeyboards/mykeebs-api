package deskmats_test

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Reordering a deskmat's images", func() {
	var (
		resp       *http.Response
		client     *api.DeskmatsClient
		ownerID    string
		ownerToken string
		deskmatID  string
	)

	imageIDs := func(ctx context.Context) []string {
		getResp, err := client.Get(ctx, ownerID, deskmatID, ownerToken)
		Expect(err).NotTo(HaveOccurred())
		var got struct {
			Images []struct {
				ImageID string `json:"image_id"`
			} `json:"images"`
		}
		Expect(json.NewDecoder(getResp.Body).Decode(&got)).To(Succeed())
		ids := []string{}
		for _, image := range got.Images {
			ids = append(ids, image.ImageID)
		}
		return ids
	}

	BeforeEach(func(ctx SpecContext) {
		resp = nil
		client = api.NewDeskmatsClient()
		deskmatID = "reorder-images-deskmat-" + uuid.NewString()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteDeskmat(ctx, ownerID, deskmatID)).To(Succeed())
	})

	Context("given a deskmat with three images", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmatWithImages(ctx, ownerID, deskmatID, "private", "a", "b", "c")).To(Succeed())
		})

		Context("given every image id in a new order", func() {
			When("reordering the images", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ReorderImages(ctx, ownerID, deskmatID, ownerToken, "c", "a", "b")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 204 and the images come back in that order", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNoContent))
					Expect(imageIDs(ctx)).To(Equal([]string{"c", "a", "b"}))
				})
			})
		})

		Context("given a list missing one of the images", func() {
			When("reordering the images", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ReorderImages(ctx, ownerID, deskmatID, ownerToken, "c", "a")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 409 and keeps the order", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusConflict))
					Expect(imageIDs(ctx)).To(Equal([]string{"a", "b", "c"}))
				})
			})
		})
	})
})
