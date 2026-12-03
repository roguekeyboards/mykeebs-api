package artisans_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Creating an artisan over MCP", func() {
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
			Expect(db.DeleteArtisan(ctx, ownerID, createdID)).To(Succeed())
		}
	})

	call := func(ctx SpecContext, args map[string]any) {
		result, err = client.CallTool(ctx, "create_artisan", args)
		if err == nil && !result.IsError {
			createdID = decodeArtisan(result).ID
		}
	}

	Context("given one of the caller's keycap sets", func() {
		BeforeEach(func(ctx SpecContext) {
			keycapSetID = "artisan-set-" + uuid.NewString()
			Expect(db.SeedKeycapSet(ctx, ownerID, keycapSetID, "private")).To(Succeed())
		})

		AfterEach(func(ctx SpecContext) {
			Expect(db.DeleteKeycapSet(ctx, ownerID, keycapSetID)).To(Succeed())
		})

		When("the create_artisan tool is called with that keycap set", func() {
			BeforeEach(func(ctx SpecContext) {
				call(ctx, map[string]any{
					"maker": "Rama Works", "name": "Enter", "size": "2.25U", "material": "Brass",
					"keycap_set_id": keycapSetID, "visibility": "private",
				})
			})

			It("creates the artisan in the caller's own collection", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				out := decodeArtisan(result)
				Expect(out.ID).NotTo(BeEmpty())
				Expect(out.Material).To(HaveValue(Equal("Brass")))
				Expect(out.Size).To(HaveValue(Equal("2.25U")))
				Expect(out.KeycapSetID).To(HaveValue(Equal(keycapSetID)))
				Expect(out.Visibility).To(Equal("private"))
			})
		})
	})

	Context("given a keycap set id that isn't in the caller's collection", func() {
		When("the create_artisan tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				call(ctx, map[string]any{
					"maker": "Rama Works", "name": "Enter", "keycap_set_id": uuid.NewString(), "visibility": "private",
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

var _ = Describe("Managing artisans over MCP", func() {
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

				var out struct {
					Artisans []artisan `json:"artisans"`
				}
				structured(result, &out)
				Expect(out.Artisans).To(HaveLen(1))
				Expect(out.Artisans[0].ID).To(Equal(artisanID))
				Expect(out.Artisans[0].HasImage).To(BeTrue())
			})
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

		When("the delete_artisan tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "delete_artisan", map[string]any{"artisan_id": artisanID})
			})

			It("deletes it", func(ctx SpecContext) {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				got, getErr := client.CallTool(ctx, "get_artisan", map[string]any{"artisan_id": artisanID})
				Expect(getErr).NotTo(HaveOccurred())
				Expect(got.IsError).To(BeTrue())
			})
		})
	})
})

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

				var out struct {
					Artisans []artisan `json:"artisans"`
				}
				structured(result, &out)
				Expect(out.Artisans).To(HaveLen(1))
				Expect(out.Artisans[0].ID).To(Equal(withSetID))
			})
		})
	})
})

var _ = Describe("An artisan on a build over MCP", func() {
	var (
		client     *api.MCPClient
		result     *sdkmcp.CallToolResult
		err        error
		ownerID    string
		artisanID  string
		keyboardID string
		buildID    string
		buildGone  bool
	)

	BeforeEach(func(ctx SpecContext) {
		result = nil
		err = nil
		buildGone = false
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)

		artisanID = "mcp-build-artisan-" + uuid.NewString()
		Expect(db.SeedArtisan(ctx, ownerID, artisanID, "", "private")).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteArtisan(ctx, ownerID, artisanID)).To(Succeed())
		})

		keyboardID = "mcp-build-artisan-keyboard-" + uuid.NewString()
		Expect(db.SeedKeyboard(ctx, ownerID, keyboardID, "private")).To(Succeed())
		DeferCleanup(func(ctx SpecContext) {
			Expect(db.DeleteKeyboard(ctx, ownerID, keyboardID)).To(Succeed())
		})
	})

	Context("given a build created with the artisan", func() {
		BeforeEach(func(ctx SpecContext) {
			created, createErr := client.CallTool(ctx, "create_build", map[string]any{
				"keyboard": keyboardID, "visibility": "private", "artisans": []string{artisanID},
			})
			Expect(createErr).NotTo(HaveOccurred())
			Expect(created.IsError).To(BeFalse())
			var out struct {
				Build struct {
					ID string `json:"id"`
				} `json:"build"`
			}
			structured(created, &out)
			buildID = out.Build.ID
			DeferCleanup(func(ctx SpecContext) {
				if buildGone {
					return
				}
				del, delErr := client.CallTool(ctx, "delete_build", map[string]any{"build_id": buildID})
				Expect(delErr).NotTo(HaveOccurred())
				Expect(del.IsError).To(BeFalse())
			})
		})

		When("the get_build tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "get_build", map[string]any{"build_id": buildID})
			})

			It("lists the artisan", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				var out struct {
					Build struct {
						Artisans []string `json:"artisans"`
					} `json:"build"`
				}
				structured(result, &out)
				Expect(out.Build.Artisans).To(ConsistOf(artisanID))
			})
		})

		When("the list_artisans tool is called with available_only", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "list_artisans", map[string]any{"available_only": true})
			})

			It("leaves the artisan out", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				var out struct {
					Artisans []artisan `json:"artisans"`
				}
				structured(result, &out)
				Expect(out.Artisans).To(BeEmpty())
			})
		})

		Context("given on_delete is omitted (defaults to block)", func() {
			When("the delete_artisan tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "delete_artisan", map[string]any{"artisan_id": artisanID})
				})

				It("fails naming the build and keeps the artisan", func(ctx SpecContext) {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
					Expect(result.Content[0].(*sdkmcp.TextContent).Text).To(ContainSubstring(buildID))

					got, getErr := client.CallTool(ctx, "get_artisan", map[string]any{"artisan_id": artisanID})
					Expect(getErr).NotTo(HaveOccurred())
					Expect(got.IsError).To(BeFalse())
				})
			})
		})

		Context("given on_delete is cascade", func() {
			When("the delete_artisan tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "delete_artisan", map[string]any{"artisan_id": artisanID, "on_delete": "cascade"})
				})

				It("deletes the artisan and the build", func(ctx SpecContext) {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())
					buildGone = true

					var out struct {
						DeletedBuildIDs []string `json:"deleted_build_ids"`
					}
					structured(result, &out)
					Expect(out.DeletedBuildIDs).To(ConsistOf(buildID))

					got, getErr := client.CallTool(ctx, "get_build", map[string]any{"build_id": buildID})
					Expect(getErr).NotTo(HaveOccurred())
					Expect(got.IsError).To(BeTrue())
				})
			})
		})
	})

	Context("given no build uses the delivered artisan", func() {
		When("the list_artisans tool is called with available_only", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "list_artisans", map[string]any{"available_only": true})
			})

			It("lists it as available", func() {
				Expect(err).NotTo(HaveOccurred())
				Expect(result.IsError).To(BeFalse())

				var out struct {
					Artisans []artisan `json:"artisans"`
				}
				structured(result, &out)
				Expect(out.Artisans).To(HaveLen(1))
				Expect(out.Artisans[0].ID).To(Equal(artisanID))
				Expect(out.Artisans[0].Available).To(BeTrue())
			})
		})
	})
})
