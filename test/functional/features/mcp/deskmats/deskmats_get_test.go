package deskmats_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Getting a deskmat over MCP", func() {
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

	Context("given a deskmat whose keycap set has been deleted", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmat(ctx, ownerID, deskmatID, "deleted-set-"+uuid.NewString(), "private")).To(Succeed())
		})

		When("the get_deskmat tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "get_deskmat", map[string]any{"deskmat_id": deskmatID})
			})

			It("returns the deskmat without a keycap_set_id", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := decodeDeskmat(result)
				Expect(out.ID).To(Equal(deskmatID))
				Expect(out.KeycapSetID).To(BeNil())
			})
		})
	})
})
