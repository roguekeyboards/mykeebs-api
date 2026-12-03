package lookup_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type ValidateArtisanSuite struct {
	suite.Suite
}

func TestValidateArtisanSuite(t *testing.T) {
	suite.Run(t, new(ValidateArtisanSuite))
}

func (s *ValidateArtisanSuite) TestAllFieldsUnset_SkipsValidation() {
	s.Empty(lookup.ValidateArtisan(s.T().Context(), repository.Artisan{}))
}

func (s *ValidateArtisanSuite) TestValidFields_ReturnsNoErrors() {
	a := repository.Artisan{
		Size:     new("2.25U"),
		Profile:  new("Cherry/CYL"),
		Row:      new("R3"),
		Material: new("Aluminum"),
		Purchase: repository.ArtisanPurchase{Vendor: new("NovelKeys"), OrderStatus: new("Delivered")},
	}

	s.Empty(lookup.ValidateArtisan(s.T().Context(), a))
}

func (s *ValidateArtisanSuite) TestInvalidFields_ReturnsEachFieldError() {
	a := repository.Artisan{
		Size:     new("9U"),
		Profile:  new("Nope"),
		Row:      new("R9"),
		Material: new("Cheese"),
		Purchase: repository.ArtisanPurchase{Vendor: new("NotARealVendor"), OrderStatus: new("Bogus")},
	}

	s.Equal([]lookup.FieldError{
		{Field: "size", Value: "9U", Reason: `"9U" is not an approved keycap_size value`},
		{Field: "profile", Value: "Nope", Reason: `"Nope" is not an approved keycap_profile value`},
		{Field: "row", Value: "R9", Reason: `"R9" is not an approved keycap_row value`},
		{Field: "material", Value: "Cheese", Reason: `"Cheese" is not an approved artisan_material value`},
		{Field: "purchase.vendor", Value: "NotARealVendor", Reason: `"NotARealVendor" is not an approved vendor value`},
		{Field: "purchase.order_status", Value: "Bogus", Reason: `"Bogus" is not an approved order_status value`},
	}, lookup.ValidateArtisan(s.T().Context(), a))
}
