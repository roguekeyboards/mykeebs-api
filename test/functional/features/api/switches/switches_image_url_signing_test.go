package switches_test

import (
	"io"
	"net/http"
	"net/url"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/images"
)

var _ = Describe("Signed image URLs for a switch", func() {
	var (
		client     *api.SwitchesClient
		ownerID    string
		ownerToken string
		switchID   string
	)

	BeforeEach(func(ctx SpecContext) {
		client = api.NewSwitchesClient()

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())

		switchID = "image-signing-switch-" + uuid.NewString()
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
	})

	Context("given the switch has an uploaded image", func() {
		BeforeEach(func(ctx SpecContext) {
			key, err := db.SeedSwitchWithApprovedImage(ctx, ownerID, switchID, "private")
			Expect(err).NotTo(HaveOccurred())
			Expect(images.Put(ctx, key)).To(Succeed())
		})

		When("getting the switch", func() {
			var imageURL *url.URL

			BeforeEach(func(ctx SpecContext) {
				var err error
				imageURL, err = url.Parse(awaitImageURL(ctx, client, ownerID, switchID, ownerToken))
				Expect(err).NotTo(HaveOccurred())
			})

			It("returns a signed HTTPS URL on the images domain that serves the image only with its signature", func(ctx SpecContext) {
				By("returning a signed HTTPS URL on the images domain")
				Expect(imageURL.Scheme).To(Equal("https"))
				Expect(imageURL.Hostname()).To(Equal(support.ImagesDomain()))
				Expect(imageURL.Query().Get("Signature")).NotTo(BeEmpty())

				By("serving the image")
				resp, err := api.DoBlob(ctx, http.MethodGet, imageURL.String(), "", nil)
				Expect(err).NotTo(HaveOccurred())
				Expect(resp.StatusCode).To(Equal(http.StatusOK))
				got, err := io.ReadAll(resp.Body)
				Expect(err).NotTo(HaveOccurred())
				Expect(got).To(Equal(api.TestImageBytes))

				By("refusing the same URL without its signature")
				unsigned := *imageURL
				unsigned.RawQuery = ""

				resp, err = api.DoBlob(ctx, http.MethodGet, unsigned.String(), "", nil)
				Expect(err).NotTo(HaveOccurred())
				Expect(resp.StatusCode).To(Equal(http.StatusForbidden))
			})
		})
	})
})
