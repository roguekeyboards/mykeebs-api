package switches_test

import (
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Creating a switch over MCP", func() {
	var (
		client    *api.MCPClient
		result    *sdkmcp.CallToolResult
		err       error
		ownerID   string
		createdID string
	)

	BeforeEach(func() {
		result = nil
		err = nil
		createdID = ""
	})

	// Captured from BeforeEach rather than inside an It, so an assertion
	// failing partway through a spec still cleans up the created switch
	// instead of leaking it into later list specs.
	captureCreatedID := func(r *sdkmcp.CallToolResult) {
		if r == nil || r.IsError {
			return
		}
		createdID = api.DecodeStructured[getOutput](r).Switch.ID
	}

	AfterEach(func(ctx SpecContext) {
		if createdID != "" {
			Expect(db.DeleteSwitch(ctx, ownerID, createdID)).To(Succeed())
		}
	})

	Context("given a valid bearer token", func() {
		BeforeEach(func(ctx SpecContext) {
			client, ownerID = api.NewAuthenticatedMCPClient(ctx)
		})

		Context("given valid arguments", func() {
			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "Gateron",
						"name":       "Yellow",
						"type":       approvedType,
						"visibility": "private",
					})
					captureCreatedID(result)
				})

				It("creates the switch in the caller's own collection", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())

					out := api.DecodeStructured[getOutput](result)
					Expect(out.Switch.ID).NotTo(BeEmpty(), "the server assigns the id")
					Expect(out.Switch.Brand).To(Equal("Gateron"))
					Expect(out.Switch.Visibility).To(Equal("private"))
				})
			})
		})

		Context("given a spring length", func() {
			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "HMX",
						"name":       "Azalea",
						"type":       approvedType,
						"visibility": "private",
						"spring":     map[string]any{"length": 18},
					})
					captureCreatedID(result)
				})

				It("stores the spring length", func(ctx SpecContext) {
					By("returning the spring length from create_switch")
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())
					out := api.DecodeStructured[getOutput](result)
					Expect(out.Switch.Spring).NotTo(BeNil())
					Expect(out.Switch.Spring.Length).To(HaveValue(BeNumerically("==", 18)))

					By("returning the spring length from a later get_switch")
					got, err := client.CallTool(ctx, "get_switch", map[string]any{"switch_id": createdID})
					Expect(err).NotTo(HaveOccurred())
					Expect(got.IsError).To(BeFalse())
					gotOut := api.DecodeStructured[getOutput](got)
					Expect(gotOut.Switch.Spring).NotTo(BeNil())
					Expect(gotOut.Switch.Spring.Length).To(HaveValue(BeNumerically("==", 18)))
				})
			})
		})

		Context("given mods", func() {
			mods := map[string]any{
				"film":   map[string]any{"brand": "Deskeys", "material": "PC", "thickness": 0.125},
				"stem":   map[string]any{"lube": "Krytox 205g0"},
				"spring": map[string]any{"name": "TX 62g", "bottom_out": 62.0, "lube": "Krytox GPL 105"},
			}

			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "Gateron",
						"name":       "Yellow",
						"type":       approvedType,
						"visibility": "private",
						"mods":       mods,
					})
					captureCreatedID(result)
				})

				It("stores the mods", func(ctx SpecContext) {
					By("returning the mods from create_switch")
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())
					Expect(api.DecodeStructured[getOutput](result).Switch.Mods).To(Equal(mods))

					By("returning the mods from a later get_switch")
					got, err := client.CallTool(ctx, "get_switch", map[string]any{"switch_id": createdID})
					Expect(err).NotTo(HaveOccurred())
					Expect(got.IsError).To(BeFalse())
					Expect(api.DecodeStructured[getOutput](got).Switch.Mods).To(Equal(mods))
				})
			})
		})

		Context("given a type that is not an approved lookup value", func() {
			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "Gateron",
						"name":       "Yellow",
						"type":       "NotApproved",
						"visibility": "private",
					})
					captureCreatedID(result)
				})

				It("returns an MCP tool error result", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
				})
			})
		})

		Context("given a negative purchase price", func() {
			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "Gateron",
						"name":       "Yellow",
						"type":       approvedType,
						"visibility": "private",
						"purchases":  []map[string]any{{"price": -1, "quantity": 70}},
					})
					captureCreatedID(result)
				})

				It("returns an MCP tool error result naming the price", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
					Expect(result.Content[0].(*sdkmcp.TextContent).Text).To(ContainSubstring("purchases[0].price"))
				})
			})
		})

		Context("given an invalid visibility", func() {
			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "Gateron",
						"name":       "Yellow",
						"type":       approvedType,
						"visibility": "everyone",
					})
					captureCreatedID(result)
				})

				It("returns an MCP tool error result", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
				})
			})
		})

		Context("given a required field is present but blank", func() {
			When("the create_switch tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"brand":      "",
						"name":       "Yellow",
						"type":       approvedType,
						"visibility": "private",
					})
					captureCreatedID(result)
				})

				It("returns an MCP tool error result", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
				})
			})
		})

		Context("given a required field is missing", func() {
			When("the create_switch tool is called with no brand", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "create_switch", map[string]any{
						"name":       "Yellow",
						"type":       approvedType,
						"visibility": "private",
					})
					captureCreatedID(result)
				})

				It("is rejected by the tool's own input schema", func() {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
				})
			})
		})
	})

	Context("given no bearer token", func() {
		BeforeEach(func() {
			client = api.NewMCPClient(support.BaseURL()+"/mcp", "")
		})

		When("the create_switch tool is called", func() {
			BeforeEach(func(ctx SpecContext) {
				result, err = client.CallTool(ctx, "create_switch", map[string]any{
					"brand":      "Gateron",
					"name":       "Yellow",
					"type":       approvedType,
					"visibility": "private",
				})
			})

			It("rejects the call with a real HTTP 401", func() {
				Expect(result).To(BeNil())
				Expect(err).To(HaveOccurred())
			})
		})
	})
})
