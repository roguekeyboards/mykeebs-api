package schema

import (
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
)

const (
	maxDeskmatSideMM      = 10000
	maxDeskmatThicknessMM = 100
)

// Validate implements [validate.Validatable].
func (in ListDeskmatsInput) Validate(v *validate.V) {
	checkListLimit(v, in.Limit)
}

// Validate implements [validate.Validatable].
func (in GetDeskmatInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
}

// Validate implements [validate.Validatable].
func (in DeskmatInput) Validate(v *validate.V) {
	v.NotBlank("brand", in.Brand)
	v.NotBlank("name", in.Name)
	checkDeskmatSize(v, "width_mm", in.WidthMM, maxDeskmatSideMM)
	checkDeskmatSize(v, "height_mm", in.HeightMM, maxDeskmatSideMM)
	checkDeskmatSize(v, "thickness_mm", in.ThicknessMM, maxDeskmatThicknessMM)
	if in.KeycapSetID != nil && *in.KeycapSetID == "" {
		v.Fail("keycap_set_id", "must not be empty; omit it for no keycap set")
	}
	if in.Purchase != nil {
		in.Purchase.Validate(v.At("purchase"))
	}
	checkVisibility(v, in.Visibility)
}

// Validate implements [validate.Validatable].
func (in DeskmatPurchaseInput) Validate(v *validate.V) {
	checkPurchase(v, in.Price, in.OrderDate, in.DeliveryDate, in.EstimatedDeliveryDate)
}

// Validate implements [validate.Validatable].
func (in UpdateDeskmatInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
	in.DeskmatInput.Validate(v)
}

// Validate implements [validate.Validatable].
func (in DeleteDeskmatInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
}

// Validate implements [validate.Validatable].
func (in ListDeskmatImagesInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
}

// Validate implements [validate.Validatable].
func (in AddDeskmatImageInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
	checkImageSize(v, in.SizeBytes)
}

// Validate implements [validate.Validatable].
func (in ReorderDeskmatImagesInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
	checkImageOrder(v, in.ImageIDs)
}

// Validate implements [validate.Validatable].
func (in DeleteDeskmatImageInput) Validate(v *validate.V) {
	v.NotBlank("deskmat_id", in.DeskmatID)
	v.NotBlank("image_id", in.ImageID)
}

func checkDeskmatSize(v *validate.V, field string, mm *float64, maxMM float64) {
	if mm != nil && (*mm <= 0 || *mm > maxMM) {
		v.Fail(field, fmt.Sprintf("must be greater than 0 and at most %g", maxMM))
	}
}
