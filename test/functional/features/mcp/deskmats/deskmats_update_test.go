package deskmats_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Updating a deskmat over MCP", func() {
	var (
		client    *api.MCPClient
		result    *sdkmcp.CallToolResult
		err       error
		ownerID   string
		deskmatID string
	)

	BeforeEach(func(ctx SpecContext) {
		result = nil
		err = nil
		deskmatID = "deskmat-" + uuid.NewString()
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteDeskmat(ctx, ownerID, deskmatID)).To(Succeed())
	})

	Context("given a deskmat with an image", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmatWithImage(ctx, ownerID, deskmatID, "front", "private")).To(Succeed())
		})

		When("the update_deskmat tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "update_deskmat", map[string]any{
					"deskmat_id": deskmatID, "brand": "NovelKeys", "name": "Felt Deskpad", "material": "Felt", "visibility": "public",
				})
			})

			It("replaces the fields and keeps the image", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := decodeDeskmat(result)
				Expect(out.Brand).To(Equal("NovelKeys"))
				Expect(out.Material).To(HaveValue(Equal("Felt")))
				Expect(out.WidthMM).To(BeNil())
				Expect(out.HasImages).To(BeTrue())
			})
		})
	})
})
