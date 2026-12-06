package artisans_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Deleting an artisan's image over MCP", func() {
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

		When("the delete_artisan_image tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "delete_artisan_image", map[string]any{"artisan_id": artisanID})
			})

			It("removes the image", func(ctx SpecContext) {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				got, getErr := client.CallTool(ctx, "get_artisan", map[string]any{"artisan_id": artisanID})
				Expect(getErr).NotTo(HaveOccurred())
				Expect(decodeArtisan(got).HasImage).To(BeFalse())
			})
		})
	})
})
