package profiles_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

func awaitAvatarURL(ctx SpecContext, client *api.ProfilesClient, identifier, token string) string {
	GinkgoHelper()
	var avatarURL string
	Eventually(func(g Gomega) {
		resp, err := client.Get(ctx, identifier, token)
		g.Expect(err).NotTo(HaveOccurred())
		defer func() { _ = resp.Body.Close() }()
		g.Expect(resp.StatusCode).To(Equal(http.StatusOK))

		var got profileBody
		g.Expect(json.NewDecoder(resp.Body).Decode(&got)).To(Succeed())
		g.Expect(got.Avatar).NotTo(BeNil())
		g.Expect(got.Avatar.URL).NotTo(BeEmpty())
		avatarURL = got.Avatar.URL
	}).WithTimeout(90 * time.Second).WithPolling(time.Second).Should(Succeed())
	return avatarURL
}

var _ = Describe("A profile's avatar URL", func() {
	var (
		client     *api.ProfilesClient
		ownerID    string
		ownerToken string
		username   string
	)

	BeforeEach(func(ctx SpecContext) {
		client = api.NewProfilesClient()
		username = "u" + uuid.NewString()[:8]

		var err error
		ownerToken, ownerID, err = api.NewAuthIdentity(ctx)
		Expect(err).NotTo(HaveOccurred())

		Expect(db.SeedProfile(ctx, ownerID, db.SeedProfileOptions{
			Username:     username,
			Discoverable: true,
		})).To(Succeed())

		setResp, err := client.SetImage(ctx, ownerID, ownerToken, api.ImageUploadBody(approvedImageContentType))
		Expect(err).NotTo(HaveOccurred())
		Expect(setResp.StatusCode).To(Equal(http.StatusCreated))

		var created struct {
			UploadURL string `json:"upload_url"`
		}
		Expect(json.NewDecoder(setResp.Body).Decode(&created)).To(Succeed())

		putResp, err := api.DoBlob(ctx, http.MethodPut, created.UploadURL, approvedImageContentType, bytes.NewReader(api.TestImageBytes))
		Expect(err).NotTo(HaveOccurred())
		Expect(putResp.StatusCode).To(Equal(http.StatusOK))
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteProfile(ctx, ownerID, username)).To(Succeed())
	})

	Context("given the profile's avatar path has not changed", func() {
		When("getting the profile twice in a row", func() {
			var firstURL, secondURL string

			BeforeEach(func(ctx SpecContext) {
				firstURL = awaitAvatarURL(ctx, client, ownerID, ownerToken)
				secondURL = awaitAvatarURL(ctx, client, ownerID, ownerToken)
			})

			It("returns the same avatar URL both times", func() {
				Expect(secondURL).To(Equal(firstURL))
			})
		})
	})
})
