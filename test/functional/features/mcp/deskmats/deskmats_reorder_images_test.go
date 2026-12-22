package deskmats_test

import (
	"context"

	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/db"
)

var _ = Describe("Reordering a deskmat's images over MCP", func() {
	var (
		client    *api.MCPClient
		result    *sdkmcp.CallToolResult
		err       error
		ownerID   string
		deskmatID string
	)

	imageIDs := func(ctx context.Context) []string {
		listed, listErr := client.CallTool(ctx, "list_deskmat_images", map[string]any{"deskmat_id": deskmatID})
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
		deskmatID = "reorder-images-deskmat-" + uuid.NewString()
		client, ownerID = api.NewAuthenticatedMCPClient(ctx)
	})

	AfterEach(func(ctx SpecContext) {
		Expect(db.DeleteDeskmat(ctx, ownerID, deskmatID)).To(Succeed())
	})

	Context("given a deskmat with three images", func() {
		BeforeEach(func(ctx SpecContext) {
			Expect(db.SeedDeskmatWithImages(ctx, ownerID, deskmatID, "private", "a", "b", "c")).To(Succeed())
		})

		Context("given every image id in a new order", func() {
			When("the reorder_deskmat_images tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "reorder_deskmat_images", map[string]any{
						"deskmat_id": deskmatID,
						"image_ids":  []string{"c", "a", "b"},
					})
				})

				It("changes the order list_deskmat_images returns", func(ctx SpecContext) {
					Expect(err).NotTo(HaveOccurred())
					Expect(result.IsError).To(BeFalse())
					Expect(imageIDs(ctx)).To(Equal([]string{"c", "a", "b"}))
				})
			})
		})

		Context("given a list missing one of the images", func() {
			When("the reorder_deskmat_images tool is called", func() {
				BeforeEach(func(ctx SpecContext) {
					result, err = client.CallTool(ctx, "reorder_deskmat_images", map[string]any{
						"deskmat_id": deskmatID,
						"image_ids":  []string{"c", "a"},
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
