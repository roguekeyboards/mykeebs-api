package lookup

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateDeskmat returns a [FieldError] for each set field on dm that isn't an
// approved lookup value.
func ValidateDeskmat(ctx context.Context, dm repository.Deskmat) []FieldError {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	add("material", dm.Material, CategoryDeskmatMaterial)
	add("purchase.vendor", dm.Purchase.Vendor, CategoryVendor)
	add("purchase.order_status", dm.Purchase.OrderStatus, CategoryOrderStatus)

	return validateFields(ctx, checks)
}
