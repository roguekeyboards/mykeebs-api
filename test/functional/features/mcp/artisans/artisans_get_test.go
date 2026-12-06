package artisans_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Getting an artisan over MCP", func() {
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

	Context("given an artisan whose keycap set has been deleted", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedArtisan(ctx, ownerID, artisanID, "deleted-set-"+uuid.NewString(), "private")).To(Succeed())
		})

		When("the get_artisan tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "get_artisan", map[string]any{"artisan_id": artisanID})
			})

			It("returns the artisan without a keycap_set_id", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := decodeArtisan(result)
				Expect(out.ID).To(Equal(artisanID))
				Expect(out.KeycapSetID).To(BeNil())
			})
		})
	})
})
