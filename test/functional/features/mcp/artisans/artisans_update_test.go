package artisans_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Updating an artisan over MCP", func() {
	var (
		client    *api.MCPClient
		result    *sdkmcp.CallToolResult
		err       error
		ownerID   string
		artisanID string
	)

	BeforeEach(func(ctx SpecContext) {
		result = nil
		err = nil
		artisanID = "artisan-" + uuid.NewString()
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteArtisan(ctx, ownerID, artisanID)).To(Succeed())
	})

	Context("given an artisan with an image", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedArtisanWithImage(ctx, ownerID, artisanID, "up1", "private")).To(Succeed())
		})

		When("the update_artisan tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "update_artisan", map[string]any{
					"artisan_id": artisanID, "maker": "Jelly Key", "name": "Zen Pond", "material": "Resin", "visibility": "public",
				})
			})

			It("replaces the fields and keeps the image", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := decodeArtisan(result)
				Expect(out.Maker).To(Equal("Jelly Key"))
				Expect(out.Material).To(HaveValue(Equal("Resin")))
				Expect(out.Size).To(BeNil())
				Expect(out.HasImage).To(BeTrue())
			})
		})
	})
})
