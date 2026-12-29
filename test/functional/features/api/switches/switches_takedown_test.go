package switches_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/cdn"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/images"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/moderation"
)

var _ = Describe("Taking down a switch image", func() {
	var (
		client     *api.SwitchesClient
		ownerID    string
		ownerToken string
		switchID   string
		key        string
		imageURL   string
	)

	BeforeEach(func(ctx SpecContext) {
		client = api.NewSwitchesClient()
		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())

		switchID = "takedown-switch-" + uuid.NewString()
		Expect(db.SeedSwitch(ctx, ownerID, switchID, "public")).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
		})
	})

	Context("given an approved image whose URL has been fetched", func() {
		BeforeEach(func(ctx SpecContext) {
			resp, err := client.SetImage(ctx, ownerID, switchID, ownerToken, api.ImageUploadBody("image/webp"))
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.StatusCode).To(Equal(http.StatusCreated))
			var created struct {
				UploadURL string `json:"upload_url"`
			}
			Expect(json.NewDecoder(resp.Body).Decode(&created)).To(Succeed())

			putResp, err := api.DoBlob(ctx, http.MethodPut, created.UploadURL, "image/webp", bytes.NewReader(api.TestImageBytes))
			Expect(err).NotTo(HaveOccurred())
			Expect(putResp.StatusCode).To(Equal(http.StatusOK))

			Eventually(func() (db.SwitchImage, error) {
				return db.GetSwitchImage(ctx, ownerID, switchID)
			}).WithTimeout(90 * time.Second).WithPolling(time.Second).Should(HaveField("Status", "approved"))

			img, err := db.GetSwitchImage(ctx, ownerID, switchID)
			Expect(err).NotTo(HaveOccurred())
			key = img.Path

			Eventually(publicCopyExists(ctx, key)).WithTimeout(30 * time.Second).WithPolling(time.Second).Should(BeTrue())
			DeferCleanup(func(ctx SpecContext) {
				Expect(images.Delete(ctx, "public/"+key)).To(Succeed())
			})

			imageURL = awaitImageURL(ctx, client, ownerID, switchID, ownerToken)
			getResp, err := api.DoBlob(ctx, http.MethodGet, imageURL, "", nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(getResp.StatusCode).To(Equal(http.StatusOK))
		})

		When("an operator takes it down", func() {
			BeforeEach(func(ctx SpecContext) {
				Expect(moderation.Reject(ctx, key, "takedown")).To(Succeed())
			})

			It("rejects the image and stops serving it", func(ctx SpecContext) {
				By("marking the image rejected")
				Expect(db.GetSwitchImage(ctx, ownerID, switchID)).To(HaveField("Status", "rejected"))

				By("clearing the image's cached copies")
				Expect(cdn.Invalidated(ctx, "/"+key)).To(BeTrue())
				Expect(cdn.Invalidated(ctx, "/public/"+key)).To(BeTrue())

				By("deleting the image's public copy")
				Expect(images.Exists(ctx, "public/"+key)).To(BeFalse())

				By("moving the file to the uploads bucket")
				Expect(images.Exists(ctx, key)).To(BeFalse())
				Expect(images.UploadExists(ctx, key)).To(BeTrue())

				By("refusing the image's old URL")
				Eventually(func() (int, error) {
					resp, err := api.DoBlob(ctx, http.MethodGet, imageURL, "", nil)
					if err != nil {
						return 0, err
					}
					return resp.StatusCode, nil
				}).WithTimeout(2 * time.Minute).WithPolling(5 * time.Second).Should(Equal(http.StatusForbidden))
			})
		})
	})
})
