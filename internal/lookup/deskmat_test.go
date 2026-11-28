package lookup_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type ValidateDeskmatSuite struct {
	suite.Suite
}

func TestValidateDeskmatSuite(t *testing.T) {
	suite.Run(t, new(ValidateDeskmatSuite))
}

func (s *ValidateDeskmatSuite) TestAllFieldsUnset_SkipsValidation() {
	s.Empty(lookup.ValidateDeskmat(s.T().Context(), repository.Deskmat{}))
}

func (s *ValidateDeskmatSuite) TestValidFields_ReturnsNoErrors() {
	dm := repository.Deskmat{
		Material: new("Cork"),
		Purchase: repository.DeskmatPurchase{Vendor: new("Omnitype"), OrderStatus: new("Delivered")},
	}

	s.Empty(lookup.ValidateDeskmat(s.T().Context(), dm))
}

func (s *ValidateDeskmatSuite) TestInvalidFields_ReturnsEachFieldError() {
	dm := repository.Deskmat{
		Material: new("Plywood"),
		Purchase: repository.DeskmatPurchase{Vendor: new("NotARealVendor"), OrderStatus: new("Bogus")},
	}

	s.Equal([]lookup.FieldError{
		{Field: "material", Value: "Plywood", Reason: `"Plywood" is not an approved deskmat_material value`},
		{Field: "purchase.vendor", Value: "NotARealVendor", Reason: `"NotARealVendor" is not an approved vendor value`},
		{Field: "purchase.order_status", Value: "Bogus", Reason: `"Bogus" is not an approved order_status value`},
	}, lookup.ValidateDeskmat(s.T().Context(), dm))
}
