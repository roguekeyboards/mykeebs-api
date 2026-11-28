package lookup

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateDeskmat returns every field on dm that isn't an approved value
// for its lookup category. An unset field is skipped, not treated as
// invalid.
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
