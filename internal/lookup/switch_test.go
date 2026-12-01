package lookup_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type ValidateSwitchSuite struct {
	suite.Suite
}

func TestValidateSwitchSuite(t *testing.T) {
	suite.Run(t, new(ValidateSwitchSuite))
}

func (s *ValidateSwitchSuite) TestOptionalFieldsUnset_SkipsValidation() {
	sw := repository.Switch{Type: "Linear"}

	errs := lookup.ValidateSwitch(s.T().Context(), sw)
	s.Empty(errs)
}

func (s *ValidateSwitchSuite) TestValidFields_ReturnsNoErrors() {
	vendor := "Amazon"
	sw := repository.Switch{
		Type:      "Linear",
		Purchases: repository.BulkPurchases{{Vendor: &vendor}},
	}

	errs := lookup.ValidateSwitch(s.T().Context(), sw)
	s.Empty(errs)
}

func (s *ValidateSwitchSuite) TestInvalidType_ReturnsFieldError() {
	sw := repository.Switch{Type: "NotAType"}

	errs := lookup.ValidateSwitch(s.T().Context(), sw)
	s.Equal([]lookup.FieldError{
		{Field: "type", Value: "NotAType", Reason: `"NotAType" is not an approved switch_type value`},
	}, errs)
}

func (s *ValidateSwitchSuite) TestInvalidOrderStatus_ReturnsFieldError() {
	status := "NotAStatus"
	sw := repository.Switch{
		Type:      "Linear",
		Purchases: repository.BulkPurchases{{OrderStatus: &status}},
	}

	errs := lookup.ValidateSwitch(s.T().Context(), sw)
	s.Equal([]lookup.FieldError{
		{Field: "purchases[0].order_status", Value: "NotAStatus", Reason: `"NotAStatus" is not an approved order_status value`},
	}, errs)
}

func (s *ValidateSwitchSuite) TestValidMods_ReturnsNoErrors() {
	sw := repository.Switch{
		Type: "Linear",
		Mods: repository.SwitchMods{
			Film:   repository.SwitchFilm{Brand: new("Deskeys"), Material: new("PC")},
			Stem:   repository.SwitchStemMod{Material: new("POM"), Lube: new("Krytox 205g0")},
			Spring: repository.SwitchSpringMod{Material: new("Gold-Plated"), Lube: new("Krytox GPL 105")},
		},
	}

	errs := lookup.ValidateSwitch(s.T().Context(), sw)
	s.Empty(errs)
}

func (s *ValidateSwitchSuite) TestInvalidMods_ReturnsFieldErrors() {
	sw := repository.Switch{
		Type: "Linear",
		Mods: repository.SwitchMods{
			Film:   repository.SwitchFilm{Brand: new("NotABrand"), Material: new("NotAFilm")},
			Stem:   repository.SwitchStemMod{Material: new("NotAMaterial"), Lube: new("NotALube")},
			Spring: repository.SwitchSpringMod{Material: new("NotASpring"), Lube: new("NotALube")},
		},
	}

	errs := lookup.ValidateSwitch(s.T().Context(), sw)
	s.Equal([]lookup.FieldError{
		{Field: "mods.film.brand", Value: "NotABrand", Reason: `"NotABrand" is not an approved switch_film_brand value`},
		{Field: "mods.film.material", Value: "NotAFilm", Reason: `"NotAFilm" is not an approved switch_film_material value`},
		{Field: "mods.stem.material", Value: "NotAMaterial", Reason: `"NotAMaterial" is not an approved switch_material value`},
		{Field: "mods.stem.lube", Value: "NotALube", Reason: `"NotALube" is not an approved switch_lube value`},
		{Field: "mods.spring.material", Value: "NotASpring", Reason: `"NotASpring" is not an approved switch_spring_material value`},
		{Field: "mods.spring.lube", Value: "NotALube", Reason: `"NotALube" is not an approved switch_lube value`},
	}, errs)
}
