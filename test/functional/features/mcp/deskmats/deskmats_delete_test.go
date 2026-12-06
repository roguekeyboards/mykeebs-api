package deskmats_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Deleting a deskmat over MCP", func() {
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

		When("the delete_deskmat tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "delete_deskmat", map[string]any{"deskmat_id": deskmatID})
			})

			It("deletes it", func(ctx SpecContext) {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				got, getErr := client.CallTool(ctx, "get_deskmat", map[string]any{"deskmat_id": deskmatID})
				Expect(getErr).NotTo(HaveOccurred())
				Expect(got.IsError).To(BeTrue())
			})
		})
	})
})
