package schema

import (
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
)

// Validate implements [validate.Validatable].
func (in ListArtisansInput) Validate(v *validate.V) {
	checkListLimit(v, in.Limit)
}

// Validate implements [validate.Validatable].
func (in GetArtisanInput) Validate(v *validate.V) {
	v.NotBlank("artisan_id", in.ArtisanID)
}

// Validate implements [validate.Validatable].
func (in ArtisanInput) Validate(v *validate.V) {
	v.NotBlank("maker", in.Maker)
	v.NotBlank("name", in.Name)
	if in.KeycapSetID != nil && *in.KeycapSetID == "" {
		v.Fail("keycap_set_id", "must not be empty; omit it for no keycap set")
	}
	if in.Purchase != nil {
		in.Purchase.Validate(v.At("purchase"))
	}
	checkVisibility(v, in.Visibility)
}

// Validate implements [validate.Validatable].
func (in ArtisanPurchaseInput) Validate(v *validate.V) {
	checkPurchase(v, in.Price, in.OrderDate, in.DeliveryDate, in.EstimatedDeliveryDate)
}

// Validate implements [validate.Validatable].
func (in UpdateArtisanInput) Validate(v *validate.V) {
	v.NotBlank("artisan_id", in.ArtisanID)
	in.ArtisanInput.Validate(v)
}

// Validate implements [validate.Validatable].
func (in DeleteArtisanInput) Validate(v *validate.V) {
	v.NotBlank("artisan_id", in.ArtisanID)
	checkOnDelete(v, in.OnDelete)
}

// Validate implements [validate.Validatable].
func (in SetArtisanImageInput) Validate(v *validate.V) {
	v.NotBlank("artisan_id", in.ArtisanID)
	checkImageSize(v, in.SizeBytes)
}

// Validate implements [validate.Validatable].
func (in DeleteArtisanImageInput) Validate(v *validate.V) {
	v.NotBlank("artisan_id", in.ArtisanID)
}
