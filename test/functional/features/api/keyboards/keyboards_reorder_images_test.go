package keyboards_test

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

var _ = Describe("Reordering a keyboard's images", func() {
	var (
		resp       *http.Response
		client     *api.KeyboardsClient
		ownerID    string
		ownerToken string
		keyboardID string
	)

	imageIDs := func(ctx context.Context) []string {
		getResp, err := client.Get(ctx, ownerID, keyboardID, ownerToken)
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
		client = api.NewKeyboardsClient()
		keyboardID = "reorder-images-keyboard-" + uuid.NewString()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteKeyboard(ctx, ownerID, keyboardID)).To(Succeed())
	})

	Context("given a keyboard with three images", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedKeyboardWithImages(ctx, ownerID, keyboardID, "private", "a", "b", "c")).To(Succeed())
		})

		Context("given every image id in a new order", func() {
			When("reordering the images", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ReorderImages(ctx, ownerID, keyboardID, ownerToken, "c", "a", "b")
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
					resp, err = client.ReorderImages(ctx, ownerID, keyboardID, ownerToken, "c", "a")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 409 and keeps the order", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusConflict))
					Expect(imageIDs(ctx)).To(Equal([]string{"a", "b", "c"}))
				})
			})
		})

		Context("given a list naming an image that isn't there", func() {
			When("reordering the images", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ReorderImages(ctx, ownerID, keyboardID, ownerToken, "c", "a", "gone")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 409 and keeps the order", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusConflict))
					Expect(imageIDs(ctx)).To(Equal([]string{"a", "b", "c"}))
				})
			})
		})

		Context("given a list that repeats an image", func() {
			When("reordering the images", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ReorderImages(ctx, ownerID, keyboardID, ownerToken, "c", "a", "a")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 400 and keeps the order", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
					Expect(imageIDs(ctx)).To(Equal([]string{"a", "b", "c"}))
				})
			})
		})

		Context("given the caller is a different authenticated user", func() {
			var token string

			BeforeEach(func(ctx SpecContext) {
				var err error
				token, _, err = api.NewAuthIdentity(ctx)
				Expect(err).NotTo(HaveOccurred())
			})

			When("reordering the images", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.ReorderImages(ctx, ownerID, keyboardID, token, "c", "a", "b")
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns 404 and keeps the order", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNotFound))
					Expect(imageIDs(ctx)).To(Equal([]string{"a", "b", "c"}))
				})
			})
		})

		Context("given the images were reordered", func() {
			BeforeEach(func(ctx SpecContext) {
				reordered, err := client.ReorderImages(ctx, ownerID, keyboardID, ownerToken, "c", "a", "b")
				Expect(err).NotTo(HaveOccurred())
				Expect(reordered.StatusCode).To(Equal(http.StatusNoContent))
			})

			When("adding another image", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.AddImage(ctx, ownerID, keyboardID, ownerToken, api.ImageUploadBody("image/webp"))
					Expect(err).NotTo(HaveOccurred())
				})

				It("puts it last", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusCreated))
					var created struct {
						ImageID string `json:"image_id"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&created)).To(Succeed())
					Expect(imageIDs(ctx)).To(Equal([]string{"c", "a", "b", created.ImageID}))
				})
			})
		})
	})
})
