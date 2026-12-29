package switches_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/images"
)

func uploadApprovedImage(ctx SpecContext, client *api.SwitchesClient, ownerID, switchID, token string) string {
	GinkgoHelper()
	resp, err := client.SetImage(ctx, ownerID, switchID, token, api.ImageUploadBody(approvedImageContentType))
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = resp.Body.Close() }()
	Expect(resp.StatusCode).To(Equal(http.StatusCreated))
	var created struct {
		UploadURL string `json:"upload_url"`
	}
	Expect(json.NewDecoder(resp.Body).Decode(&created)).To(Succeed())

	putResp, err := api.DoBlob(ctx, http.MethodPut, created.UploadURL, approvedImageContentType, bytes.NewReader(api.TestImageBytes))
	Expect(err).NotTo(HaveOccurred())
	defer func() { _ = putResp.Body.Close() }()
	Expect(putResp.StatusCode).To(Equal(http.StatusOK))

	Eventually(func() (db.SwitchImage, error) {
		return db.GetSwitchImage(ctx, ownerID, switchID)
	}).WithTimeout(90 * time.Second).WithPolling(time.Second).Should(HaveField("Status", "approved"))

	img, err := db.GetSwitchImage(ctx, ownerID, switchID)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func(ctx SpecContext) {
		Expect(images.Delete(ctx, "public/"+img.Path)).To(Succeed())
	})
	return img.Path
}

func publicCopyExists(ctx SpecContext, key string) func() (bool, error) {
	return func() (bool, error) { return images.Exists(ctx, "public/"+key) }
}

var _ = Describe("A switch image's public copy", func() {
	var (
		client     *api.SwitchesClient
		ownerID    string
		ownerToken string
		switchID   string
		key        string
	)

	BeforeEach(func(ctx SpecContext) {
		client = api.NewSwitchesClient()
		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())
		switchID = "public-copy-switch-" + uuid.NewString()
	})

	seed := func(ctx SpecContext, visibility string) {
		Expect(db.SeedSwitch(ctx, ownerID, switchID, visibility)).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
		})
	}

	seedApproved := func(ctx SpecContext) {
		var err error
		key, err = db.SeedSwitchWithApprovedImage(ctx, ownerID, switchID, "private")
		Expect(err).NotTo(HaveOccurred())
		Expect(images.Put(ctx, key)).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
			Expect(images.Delete(ctx, "public/"+key)).To(Succeed())
		})
	}

	update := func(ctx SpecContext, visibility string) {
		resp, err := client.Update(ctx, ownerID, switchID, ownerToken,
			`{"brand":"Gateron","name":"Yellow","type":"Linear","visibility":"`+visibility+`"}`)
		Expect(err).NotTo(HaveOccurred())
		defer func() { _ = resp.Body.Close() }()
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
	}

	Context("given a public switch", func() {
		BeforeEach(func(ctx SpecContext) {
			seed(ctx, "public")
		})

		When("an uploaded image is approved", func() {
			BeforeEach(func(ctx SpecContext) {
				key = uploadApprovedImage(ctx, client, ownerID, switchID, ownerToken)
			})

			It("publishes the image", func(ctx SpecContext) {
				Eventually(publicCopyExists(ctx, key)).WithTimeout(30 * time.Second).WithPolling(time.Second).Should(BeTrue())
			})
		})
	})

	Context("given a private switch with an approved image", func() {
		BeforeEach(func(ctx SpecContext) {
			seedApproved(ctx)
			Expect(images.Exists(ctx, "public/"+key)).To(BeFalse())
		})

		When("the owner makes it public", func() {
			BeforeEach(func(ctx SpecContext) {
				update(ctx, "public")
			})

			It("publishes the image", func(ctx SpecContext) {
				Expect(images.Exists(ctx, "public/"+key)).To(BeTrue())
			})
		})
	})

	Context("given a public switch with a published image", func() {
		BeforeEach(func(ctx SpecContext) {
			seedApproved(ctx)
			update(ctx, "public")
			Expect(images.Exists(ctx, "public/"+key)).To(BeTrue())
		})

		When("the switch is fetched", func() {
			var imageURL string

			BeforeEach(func(ctx SpecContext) {
				imageURL = awaitImageURL(ctx, client, ownerID, switchID, ownerToken)
			})

			It("returns the public copy's unsigned URL, which loads", func(ctx SpecContext) {
				u, err := url.Parse(imageURL)
				Expect(err).NotTo(HaveOccurred())
				Expect(u.Path).To(Equal("/public/" + key))
				Expect(u.RawQuery).To(BeEmpty())

				resp, err := api.DoBlob(ctx, http.MethodGet, imageURL, "", nil)
				Expect(err).NotTo(HaveOccurred())
				defer func() { _ = resp.Body.Close() }()
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
			})
		})

		When("the owner makes it private", func() {
			BeforeEach(func(ctx SpecContext) {
				update(ctx, "private")
			})

			It("unpublishes the image and returns a signed URL again", func(ctx SpecContext) {
				By("unpublishing the image")
				Expect(images.Exists(ctx, "public/"+key)).To(BeFalse())

				By("returning a signed URL again")
				u, err := url.Parse(awaitImageURL(ctx, client, ownerID, switchID, ownerToken))
				Expect(err).NotTo(HaveOccurred())
				Expect(u.Path).To(Equal("/" + key))
				Expect(u.Query().Get("Signature")).NotTo(BeEmpty())
			})
		})

		When("the owner deletes the image", func() {
			BeforeEach(func(ctx SpecContext) {
				resp, err := client.DeleteImage(ctx, ownerID, switchID, ownerToken)
				Expect(err).NotTo(HaveOccurred())
				defer func() { _ = resp.Body.Close() }()
				Expect(resp.StatusCode).To(Equal(http.StatusNoContent))
			})

			It("deletes the public copy", func(ctx SpecContext) {
				Expect(images.Exists(ctx, "public/"+key)).To(BeFalse())
			})
		})
	})
})
