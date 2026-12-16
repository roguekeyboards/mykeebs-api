package keyboards_test

import (
	"fmt"

	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Listing a keyboard's images over MCP", func() {
	var (
		client     *api.MCPClient
		result     *sdkmcp.CallToolResult
		err        error
		ownerID    string
		keyboardID string
	)

	BeforeEach(func() {
		result = nil
		err = nil
		keyboardID = "functional-test-keyboard-" + uuid.NewString()
	})

	Context("given a valid bearer token", func() {
		BeforeEach(func(ctx SpecContext) {
			client, ownerID = api.NewAuthenticatedMCPClient(ctx)
		})

		Context("given the caller owns a keyboard with an approved image", func() {
			BeforeEach(func(ctx SpecContext) {
				Expect(db.SeedKeyboardWithImage(ctx, ownerID, keyboardID, "img-1", "private")).To(Succeed())
			})

			AfterEach(func(ctx SpecContext) {
				Expect(db.DeleteKeyboard(ctx, ownerID, keyboardID)).To(Succeed())
			})

			When("the list_keyboard_images tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "list_keyboard_images", map[string]any{"keyboard_id": keyboardID})
				})

				It("returns a signed url for the image", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())

					images := api.DecodeStructured[listImagesOutput](result).Images
					Expect(images).To(HaveLen(1))
					Expect(images[0].ImageID).To(Equal("img-1"))
					Expect(images[0].URL).NotTo(BeNil())
					Expect(*images[0].URL).To(ContainSubstring(fmt.Sprintf("keyboards/%s/%s/images/img-1", ownerID, keyboardID)))
					Expect(*images[0].URL).To(ContainSubstring("Signature="))
				})
			})
		})
	})
})
