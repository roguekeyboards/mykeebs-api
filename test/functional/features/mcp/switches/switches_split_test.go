package switches_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Splitting a switch over MCP", func() {
	var (
		client    *api.MCPClient
		result    *sdkmcp.CallToolResult
		err       error
		ownerID   string
		switchID  string
		createdID string
	)

	BeforeEach(func() {
		result = nil
		err = nil
		createdID = ""
	})

	AfterEach(func(ctx SpecContext) {
		if createdID != "" {
			Expect(db.DeleteSwitch(ctx, ownerID, createdID)).To(Succeed())
		}
	})

	Context("given a switch with a Delivered purchase of 70", func() {
		BeforeEach(func(ctx SpecContext) {
			client, ownerID = api.NewAuthenticatedMCPClient(ctx)
			switchID = "mcp-split-switch-" + uuid.NewString()
			Expect(db.SeedDeliveredSwitch(ctx, ownerID, switchID)).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteSwitch(ctx, ownerID, switchID)).To(Succeed())
		})

		When("the split_switch tool takes 20 with mods", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "split_switch", map[string]any{
					"switch_id": switchID,
					"purchases": []map[string]any{{"purchase": 0, "count": 20}},
					"mods":      map[string]any{"spring": map[string]any{"name": "TX 62g", "lube": "Krytox GPL 105"}},
				})
				if err == nil && !result.IsError {
					createdID = api.DecodeStructured[getOutput](result).Switch.ID
				}
			})

			It("returns the modded switch and leaves the original the rest", func(ctx SpecContext) {
				By("returning the new switch with its mods and 20 of the purchase")
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())
				out := api.DecodeStructured[getOutput](result)
				Expect(out.Switch.ID).NotTo(Equal(switchID))
				Expect(out.Switch.Mods).To(Equal(map[string]any{"spring": map[string]any{"name": "TX 62g", "lube": "Krytox GPL 105"}}))
				Expect(out.Switch.TotalQuantity).To(HaveValue(Equal(20)))

				By("leaving the original 50")
				got, err := client.CallTool(ctx, "get_switch", map[string]any{"switch_id": switchID})
				Expect(err).NotTo(HaveOccurred())
				Expect(got.IsError).To(BeFalse())
				Expect(api.DecodeStructured[getOutput](got).Switch.TotalQuantity).To(HaveValue(Equal(50)))
			})
		})
	})
})
