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

var _ = Describe("Managing deskmats over MCP", func() {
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

		When("the list_deskmats tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "list_deskmats", map[string]any{})
			})

			It("lists it as having images", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				var out struct {
					Deskmats []deskmat `json:"deskmats"`
				}
				structured(result, &out)
				Expect(out.Deskmats).To(HaveLen(1))
				Expect(out.Deskmats[0].ID).To(Equal(deskmatID))
				Expect(out.Deskmats[0].HasImages).To(BeTrue())
			})
		})

		When("the list_deskmat_images tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "list_deskmat_images", map[string]any{"deskmat_id": deskmatID})
			})

			It("returns the image's id", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				var out struct {
					Images []struct {
						ImageID string `json:"image_id"`
					} `json:"images"`
				}
				structured(result, &out)
				Expect(out.Images).To(HaveLen(1))
				Expect(out.Images[0].ImageID).To(Equal("front"))
			})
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
