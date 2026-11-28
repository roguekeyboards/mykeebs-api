package schema_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
)

type DeskmatValidateSuite struct {
	suite.Suite
}

func TestDeskmatValidateSuite(t *testing.T) {
	suite.Run(t, new(DeskmatValidateSuite))
}

func (s *DeskmatValidateSuite) TestValidInput_NoErrors() {
	in := schema.DeskmatInput{
		Brand: "Omnitype", Name: "Deskpad", Visibility: "public",
		WidthMM: new(900.0), HeightMM: new(400.0), ThicknessMM: new(4.0), KeycapSetID: new("ks-1"),
		Purchase: &schema.DeskmatPurchaseInput{Price: new(35.0), OrderDate: new("2026-10-01")},
	}

	s.Empty(validate.Check(schema.CreateDeskmatInput{DeskmatInput: in}))
	s.Empty(validate.Check(schema.UpdateDeskmatInput{DeskmatID: "dm-1", DeskmatInput: in}))
}

func (s *DeskmatValidateSuite) TestInvalidInput_ReportsEveryField() {
	in := schema.DeskmatInput{
		WidthMM:     new(0.0),
		HeightMM:    new(10001.0),
		ThicknessMM: new(101.0),
		KeycapSetID: new(""),
		Purchase:    &schema.DeskmatPurchaseInput{Price: new(-1.0), DeliveryDate: new("soon")},
		Visibility:  "friends",
	}

	s.Equal([]validate.FieldError{
		{Field: "deskmat_id", Reason: "must not be blank"},
		{Field: "brand", Reason: "must not be blank"},
		{Field: "name", Reason: "must not be blank"},
		{Field: "width_mm", Reason: "must be greater than 0 and at most 10000"},
		{Field: "height_mm", Reason: "must be greater than 0 and at most 10000"},
		{Field: "thickness_mm", Reason: "must be greater than 0 and at most 100"},
		{Field: "keycap_set_id", Reason: "must not be empty; omit it for no keycap set"},
		{Field: "purchase.price", Reason: "must be at least 0"},
		{Field: "purchase.delivery_date", Reason: `"soon" must be a date in YYYY-MM-DD form`},
		{Field: "visibility", Reason: "must be one of: public, authenticated, private"},
	}, validate.Check(schema.UpdateDeskmatInput{DeskmatInput: in}))
}

func (s *DeskmatValidateSuite) TestIDInputs_RequireTheIDs() {
	blankID := validate.FieldError{Field: "deskmat_id", Reason: "must not be blank"}
	for name, tc := range map[string]struct {
		in   validate.Validatable
		want []validate.FieldError
	}{
		"get":         {schema.GetDeskmatInput{}, []validate.FieldError{blankID}},
		"delete":      {schema.DeleteDeskmatInput{}, []validate.FieldError{blankID}},
		"list images": {schema.ListDeskmatImagesInput{}, []validate.FieldError{blankID}},
		"delete image": {schema.DeleteDeskmatImageInput{}, []validate.FieldError{
			blankID,
			{Field: "image_id", Reason: "must not be blank"},
		}},
		"add image": {schema.AddDeskmatImageInput{}, []validate.FieldError{
			blankID,
			{Field: "size_bytes", Reason: "must be between 1 and 1572864 (1.5 MB); resize or recompress the image first"},
		}},
	} {
		s.Equal(tc.want, validate.Check(tc.in), name)
	}
}
