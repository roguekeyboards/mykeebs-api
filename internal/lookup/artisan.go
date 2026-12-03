package lookup

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateArtisan returns every field on a that isn't an approved value
// for its lookup category. An unset field is skipped, not treated as
// invalid.
func ValidateArtisan(ctx context.Context, a repository.Artisan) []FieldError {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	add("size", a.Size, CategoryKeycapSize)
	add("profile", a.Profile, CategoryKeycapProfile)
	add("row", a.Row, CategoryKeycapRow)
	add("material", a.Material, CategoryArtisanMaterial)
	add("purchase.vendor", a.Purchase.Vendor, CategoryVendor)
	add("purchase.order_status", a.Purchase.OrderStatus, CategoryOrderStatus)

	return validateFields(ctx, checks)
}
