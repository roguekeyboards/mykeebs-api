package builds_test

import (
	"context"

	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Reordering a build's images over MCP", func() {
	var (
		client     *api.MCPClient
		result     *sdkmcp.CallToolResult
		err        error
		ownerID    string
		buildID    string
		keyboardID string
	)

	imageIDs := func(ctx context.Context) []string {
		listed, listErr := client.CallTool(ctx, "list_build_images", map[string]any{"build_id": buildID})
		Expect(listErr).NotTo(HaveOccurred())
		Expect(listed.IsError).To(BeFalse())
		out := api.DecodeStructured[struct {
			Images []struct {
				ImageID string `json:"image_id"`
			} `json:"images"`
		}](listed)
		ids := []string{}
		for _, image := range out.Images {
			ids = append(ids, image.ImageID)
		}
		return ids
	}

	BeforeEach(func(ctx SpecContext) {
		result = nil
		err = nil
		buildID = "reorder-images-build-" + uuid.NewString()
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)
		keyboardID = "build-fixture-keyboard-" + uuid.NewString()
		Expect(db.SeedKeyboard(ctx, ownerID, keyboardID, "private")).To(Succeed())
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteBuild(ctx, ownerID, buildID, keyboardID)).To(Succeed())
		Expect(db.DeleteKeyboard(ctx, ownerID, keyboardID)).To(Succeed())
	})

	Context("given a build with three images", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedBuildWithImages(ctx, ownerID, buildID, keyboardID, "private", "a", "b", "c")).To(Succeed())
		})

		Context("given every image id in a new order", func() {
			When("the reorder_build_images tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "reorder_build_images", map[string]any{
						"build_id":  buildID,
						"image_ids": []string{"c", "a", "b"},
					})
				})

				It("changes the order list_build_images returns", func(ctx SpecContext) {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())
					Expect(imageIDs(ctx)).To(Equal([]string{"c", "a", "b"}))
				})
			})
		})

		Context("given a list missing one of the images", func() {
			When("the reorder_build_images tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "reorder_build_images", map[string]any{
						"build_id":  buildID,
						"image_ids": []string{"c", "a"},
					})
				})

				It("returns an MCP tool error and keeps the order", func(ctx SpecContext) {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeTrue())
					Expect(imageIDs(ctx)).To(Equal([]string{"a", "b", "c"}))
				})
			})
		})
	})
})
