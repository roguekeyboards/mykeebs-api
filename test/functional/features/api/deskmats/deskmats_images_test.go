package deskmats_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Managing a deskmat's images", func() {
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

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteDeskmat(ctx, ownerID, deskmatID)).To(Succeed())
	})

	Context("given a deskmat with no images", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmat(ctx, ownerID, deskmatID, "", "private")).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("adding an image", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.AddImage(ctx, ownerID, deskmatID, ownerToken, api.ImageUploadBody("image/webp"))
					Expect(err).NotTo(HaveOccurred())
				})

				It("returns an upload URL whose image the deskmat then serves", func(ctx SpecContext) {
					By("returning 201 with image_id and upload_url")
					Expect(resp.StatusCode).To(Equal(http.StatusCreated))
					var created struct {
						ImageID   string `json:"image_id"`
						UploadURL string `json:"upload_url"`
					}
					Expect(json.NewDecoder(resp.Body).Decode(&created)).To(Succeed())
					Expect(created.ImageID).NotTo(BeEmpty())

					By("uploading the image to the presigned URL")
					putResp, err := api.DoBlob(ctx, http.MethodPut, created.UploadURL, "image/webp", bytes.NewReader(api.TestImageBytes))
					Expect(err).NotTo(HaveOccurred())
					Expect(putResp.StatusCode).To(Equal(http.StatusOK))

					By("listing the image, once approved, with a signed URL, on the deskmat")
					var got deskmat
					Eventually(func(g Gomega) {
						getResp, err := client.Get(ctx, ownerID, deskmatID, ownerToken)
						g.Expect(err).NotTo(HaveOccurred())
						got = decodeDeskmat(getResp)
						g.Expect(got.Images).To(HaveLen(1))
						g.Expect(got.Images[0].URL).NotTo(BeEmpty())
					}).WithTimeout(90 * time.Second).WithPolling(time.Second).Should(Succeed())
					Expect(got.Images[0].ImageID).To(Equal(created.ImageID))

					By("serving the uploaded bytes from that URL")
					imgResp, err := api.DoBlob(ctx, http.MethodGet, got.Images[0].URL, "", nil)
					Expect(err).NotTo(HaveOccurred())
					defer func() { _ = imgResp.Body.Close() }()
					Expect(imgResp.StatusCode).To(Equal(http.StatusOK))
					Expect(io.ReadAll(imgResp.Body)).To(Equal(api.TestImageBytes))
				})
			})
		})
	})

	Context("given a deskmat with an image", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmatWithImage(ctx, ownerID, deskmatID, "front", "private")).To(Succeed())
		})

		Context("given the caller is the owner", func() {
			When("deleting the image", func() {
				BeforeEach(func(ctx SpecContext) {
					var err error
					resp, err = client.DeleteImage(ctx, ownerID, deskmatID, "front", ownerToken)
					Expect(err).NotTo(HaveOccurred())
				})

				It("removes it from the deskmat", func(ctx SpecContext) {
					Expect(resp.StatusCode).To(Equal(http.StatusNoContent))

					getResp, err := client.Get(ctx, ownerID, deskmatID, ownerToken)
					Expect(err).NotTo(HaveOccurred())
					Expect(decodeDeskmat(getResp).Images).To(BeEmpty())
				})
			})
		})
	})
})
