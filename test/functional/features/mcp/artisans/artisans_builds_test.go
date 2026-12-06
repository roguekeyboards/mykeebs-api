package artisans_test

import (
	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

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
			out := api.DecodeStructured[struct {
				Build struct {
					ID string `json:"id"`
				} `json:"build"`
			}](created)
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

				out := api.DecodeStructured[struct {
					Build struct {
						Artisans []string `json:"artisans"`
					} `json:"build"`
				}](result)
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

				out := api.DecodeStructured[struct {
					Artisans []artisan `json:"artisans"`
				}](result)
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
					if err == nil && !result.IsError {
						buildGone = true
					}
				})

				It("deletes the artisan and the build", func(ctx SpecContext) {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())

					out := api.DecodeStructured[struct {
						DeletedBuildIDs []string `json:"deleted_build_ids"`
					}](result)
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

				out := api.DecodeStructured[struct {
					Artisans []artisan `json:"artisans"`
				}](result)
				Expect(out.Artisans).To(HaveLen(1))
				Expect(out.Artisans[0].ID).To(Equal(artisanID))
				Expect(out.Artisans[0].Available).To(BeTrue())
			})
		})
	})
})
