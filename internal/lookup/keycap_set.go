package lookup

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateKeycapSet returns a [FieldError] for each set field on ks that isn't an
// approved lookup value.
func ValidateKeycapSet(ctx context.Context, ks repository.KeycapSet) []FieldError {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	add("profile", ks.Profile, CategoryKeycapProfile)
	add("material", ks.Material, CategoryKeycapMaterial)
	add("legend_method", ks.LegendMethod, CategoryKeycapLegendMethod)

	return validateFields(ctx, checks)
}

// ValidateKeycapKit returns a [FieldError] for each set field on k that isn't an
// approved lookup value.
func ValidateKeycapKit(ctx context.Context, k repository.KeycapKit) []FieldError {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	add("purchase.vendor", k.Purchase.Vendor, CategoryVendor)
	add("purchase.order_status", k.Purchase.OrderStatus, CategoryOrderStatus)

	return validateFields(ctx, checks)
}
