package artisans_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Listing a keycap set's artisans over MCP", func() {
	var (
		client       *api.MCPClient
		result       *sdkmcp.CallToolResult
		err          error
		ownerID      string
		keycapSetID  string
		withSetID    string
		withoutSetID string
	)

	BeforeEach(func(ctx SpecContext) {
		result = nil
		err = nil
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)
	})

	Context("given an artisan that goes with a keycap set and one that doesn't", func() {
		BeforeEach(func(ctx SpecContext) {
			keycapSetID = "artisan-set-" + uuid.NewString()
			withSetID = "with-set-artisan-" + uuid.NewString()
			withoutSetID = "without-set-artisan-" + uuid.NewString()
			Expect(db.SeedArtisan(ctx, ownerID, withSetID, keycapSetID, "private")).To(Succeed())
			Expect(db.SeedArtisan(ctx, ownerID, withoutSetID, "", "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteArtisan(ctx, ownerID, withSetID)).To(Succeed())
			Expect(db.DeleteArtisan(ctx, ownerID, withoutSetID)).To(Succeed())
		})

		When("the list_artisans tool is called with that keycap_set_id", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "list_artisans", map[string]any{"keycap_set_id": keycapSetID})
			})

			It("returns only the one that goes with it", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := api.DecodeStructured[struct {
					Artisans []artisan `json:"artisans"`
				}](result)
				Expect(out.Artisans).To(HaveLen(1))
				Expect(out.Artisans[0].ID).To(Equal(withSetID))
			})
		})
	})
})

var _ = Describe("Listing artisans over MCP", func() {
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

		When("the list_artisans tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "list_artisans", map[string]any{})
			})

			It("lists it as having an image", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := api.DecodeStructured[struct {
					Artisans []artisan `json:"artisans"`
				}](result)
				Expect(out.Artisans).To(HaveLen(1))
				Expect(out.Artisans[0].ID).To(Equal(artisanID))
				Expect(out.Artisans[0].HasImage).To(BeTrue())
			})
		})
	})
})
