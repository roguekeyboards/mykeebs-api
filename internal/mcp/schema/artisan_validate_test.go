package schema_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
)

type ArtisanValidateSuite struct {
	suite.Suite
}

func TestArtisanValidateSuite(t *testing.T) {
	suite.Run(t, new(ArtisanValidateSuite))
}

func (s *ArtisanValidateSuite) TestValidInput_NoErrors() {
	in := schema.ArtisanInput{
		Maker: "Rama Works", Name: "Metropolis Enter", Visibility: "public", KeycapSetID: new("ks-1"),
		Purchase: &schema.ArtisanPurchaseInput{Price: new(10.0), OrderDate: new("2026-04-14")},
	}

	s.Empty(validate.Check(schema.CreateArtisanInput{ArtisanInput: in}))
	s.Empty(validate.Check(schema.UpdateArtisanInput{ArtisanID: "a-1", ArtisanInput: in}))
}

func (s *ArtisanValidateSuite) TestInvalidInput_ReportsEveryField() {
	in := schema.ArtisanInput{
		KeycapSetID: new(""),
		Purchase:    &schema.ArtisanPurchaseInput{Price: new(-1.0), DeliveryDate: new("soon")},
		Visibility:  "friends",
	}

	s.Equal([]validate.FieldError{
		{Field: "artisan_id", Reason: "must not be blank"},
		{Field: "maker", Reason: "must not be blank"},
		{Field: "name", Reason: "must not be blank"},
		{Field: "keycap_set_id", Reason: "must not be empty; omit it for no keycap set"},
		{Field: "purchase.price", Reason: "must be at least 0"},
		{Field: "purchase.delivery_date", Reason: `"soon" must be a date in YYYY-MM-DD form`},
		{Field: "visibility", Reason: "must be one of: public, authenticated, private"},
	}, validate.Check(schema.UpdateArtisanInput{ArtisanInput: in}))
}

func (s *ArtisanValidateSuite) TestIDInputs_RequireTheIDs() {
	blankID := validate.FieldError{Field: "artisan_id", Reason: "must not be blank"}
	for name, tc := range map[string]struct {
		in   validate.Validatable
		want []validate.FieldError
	}{
		"get":    {schema.GetArtisanInput{}, []validate.FieldError{blankID}},
		"delete": {schema.DeleteArtisanInput{}, []validate.FieldError{blankID}},
		"delete with unknown on_delete": {schema.DeleteArtisanInput{OnDelete: "detach"}, []validate.FieldError{
			blankID, {Field: "on_delete", Reason: "must be block or cascade"},
		}},
		"delete image": {schema.DeleteArtisanImageInput{}, []validate.FieldError{blankID}},
		"set image": {schema.SetArtisanImageInput{}, []validate.FieldError{
			blankID,
			{Field: "size_bytes", Reason: "must be between 1 and 1572864 (1.5 MB); resize or recompress the image first"},
		}},
	} {
		s.Equal(tc.want, validate.Check(tc.in), name)
	}
}
