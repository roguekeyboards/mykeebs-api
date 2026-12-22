package schema

import (
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

var visibilities = []repository.Visibility{
	repository.VisibilityPublic,
	repository.VisibilityAuthenticated,
	repository.VisibilityPrivate,
}

const maxListLimit = 100

func checkListLimit(v *validate.V, limit *int) {
	if limit != nil && (*limit < 1 || *limit > maxListLimit) {
		v.Fail("limit", fmt.Sprintf("must be between 1 and %d", maxListLimit))
	}
}

func checkVisibility(v *validate.V, s string) {
	validate.OneOf(v, "visibility", repository.Visibility(s), visibilities)
}

func checkOnDelete(v *validate.V, s string) {
	if _, ok := cascadedelete.ParseOnDelete(s); !ok {
		v.Fail("on_delete", "must be block or cascade")
	}
}

func checkImageSize(v *validate.V, size int64) {
	if size < 1 || size > repository.MaxImageSizeBytes {
		v.Fail("size_bytes", fmt.Sprintf("must be between 1 and %d (1.5 MB); resize or recompress the image first", repository.MaxImageSizeBytes))
	}
}

func checkImageOrder(v *validate.V, imageIDs []string) {
	if len(imageIDs) < 1 || len(imageIDs) > repository.MaxImagesPerItem {
		v.Fail("image_ids", fmt.Sprintf("must have between 1 and %d ids", repository.MaxImagesPerItem))
	}
	seen := map[string]bool{}
	for i, id := range imageIDs {
		field := fmt.Sprintf("image_ids[%d]", i)
		v.NotBlank(field, id)
		if seen[id] {
			v.Fail(field, "must not repeat an earlier id")
		}
		seen[id] = true
	}
}

func checkPurchase(v *validate.V, price *float64, orderDate, deliveryDate, estimatedDeliveryDate *string) {
	v.Money("price", price)
	v.Date("order_date", orderDate)
	v.Date("delivery_date", deliveryDate)
	v.Date("estimated_delivery_date", estimatedDeliveryDate)
}
