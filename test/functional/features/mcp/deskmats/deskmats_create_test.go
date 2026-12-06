package deskmats_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Creating a deskmat over MCP", func() {
	var (
		client      *api.MCPClient
		result      *sdkmcp.CallToolResult
		err         error
		ownerID     string
		keycapSetID string
		createdID   string
	)

	BeforeEach(func(ctx SpecContext) {
		result = nil
		err = nil
		createdID = ""
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)
	})

	AfterEach(func(ctx SpecContext) {
		if createdID != "" {
			Expect(db.DeleteDeskmat(ctx, ownerID, createdID)).To(Succeed())
		}
	})

	call := func(ctx SpecContext, args map[string]any) {
		result, err = client.CallTool(ctx, "create_deskmat", args)
		if err == nil && !result.IsError {
			createdID = decodeDeskmat(result).ID
		}
	}

	Context("given one of the caller's keycap sets", func() {
		BeforeEach(func(ctx SpecContext) {
			keycapSetID = "deskmat-set-" + uuid.NewString()
			Expect(db.SeedKeycapSet(ctx, ownerID, keycapSetID, "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteKeycapSet(ctx, ownerID, keycapSetID)).To(Succeed())
		})

		When("the create_deskmat tool is called with that keycap set", func() {
			BeforeEach(func(ctx SpecContext) {
				call(ctx, map[string]any{
					"brand": "Omnitype", "name": "Deskpad", "width_mm": 900, "material": "Cork",
					"keycap_set_id": keycapSetID, "visibility": "private",
				})
			})

			It("creates the deskmat in the caller's own collection", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := decodeDeskmat(result)
				Expect(out.ID).NotTo(BeEmpty())
				Expect(out.Material).To(HaveValue(Equal("Cork")))
				Expect(out.WidthMM).To(HaveValue(BeEquivalentTo(900)))
				Expect(out.KeycapSetID).To(HaveValue(Equal(keycapSetID)))
				Expect(out.Visibility).To(Equal("private"))
			})
		})
	})

	Context("given a keycap set id that isn't in the caller's collection", func() {
		When("the create_deskmat tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				call(ctx, map[string]any{
					"brand": "Omnitype", "name": "Deskpad", "keycap_set_id": uuid.NewString(), "visibility": "private",
				})
			})

			It("returns a tool error naming keycap_set_id", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeTrue())
				Expect(result.Content[0].(*sdkmcp.TextContent).Text).To(ContainSubstring("keycap_set_id"))
			})
		})
	})
})
