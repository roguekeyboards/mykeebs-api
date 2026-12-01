package lookup

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateSwitch returns every field on sw that isn't an approved value for
// its lookup category. An unset field is skipped, not treated as invalid.
func ValidateSwitch(ctx context.Context, sw repository.Switch) []FieldError {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	add("type", &sw.Type, CategorySwitchType)
	add("material.top_housing", sw.Material.TopHousing, CategorySwitchMaterial)
	add("material.bottom_housing", sw.Material.BottomHousing, CategorySwitchMaterial)
	add("material.stem", sw.Material.Stem, CategorySwitchMaterial)
	add("spring.material", sw.Spring.Material, CategorySwitchSpringMaterial)
	checks = append(checks, modsChecks(sw.Mods)...)
	for i, pu := range sw.Purchases {
		add(fmt.Sprintf("purchases[%d].vendor", i), pu.Vendor, CategoryVendor)
		add(fmt.Sprintf("purchases[%d].order_status", i), pu.OrderStatus, CategoryOrderStatus)
	}

	return validateFields(ctx, checks)
}

// ValidateSwitchMods is [ValidateSwitch] for mods alone, with the same
// "mods." field names.
func ValidateSwitchMods(ctx context.Context, mods repository.SwitchMods) []FieldError {
	return validateFields(ctx, modsChecks(mods))
}

func modsChecks(mods repository.SwitchMods) []fieldCheck {
	var checks []fieldCheck
	add := func(field string, value *string, category Category) {
		if value == nil {
			return
		}
		checks = append(checks, fieldCheck{Field: field, Value: *value, Category: category})
	}

	add("mods.film.brand", mods.Film.Brand, CategorySwitchFilmBrand)
	add("mods.film.material", mods.Film.Material, CategorySwitchFilmMaterial)
	add("mods.stem.material", mods.Stem.Material, CategorySwitchMaterial)
	add("mods.stem.lube", mods.Stem.Lube, CategorySwitchLube)
	add("mods.spring.material", mods.Spring.Material, CategorySwitchSpringMaterial)
	add("mods.spring.lube", mods.Spring.Lube, CategorySwitchLube)
	return checks
}
