package repomcp

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ECPart maps repository.ECPart to and from its MCP tool shape.
type ECPart struct {
	Images repository.ECPartImageStore
}

// ToMCP shows purchase prices to the owner always, and to anyone else only if
// ownerPrefs.ShowPriceToOthers.
func (e ECPart) ToMCP(ctx context.Context, p repository.ECPart, isOwner bool, ownerPrefs repository.ProfilePreferences) (schema.ECPart, error) {
	imgURL, err := imageURL(ctx, e.Images, p.ImagePath, p.ImageStatus, p.Visibility == repository.VisibilityPublic)
	if err != nil {
		return schema.ECPart{}, err
	}

	out := schema.ECPart{
		ID:            p.ID,
		Brand:         p.Brand,
		Name:          p.Name,
		PartType:      string(p.PartType),
		Domes:         e.domesToMCP(p.Domes),
		Sliders:       e.slidersToMCP(p.Sliders),
		Housings:      e.housingsToMCP(p.Housings),
		Springs:       e.springsToMCP(p.Springs),
		Rings:         e.ringsToMCP(p.Rings),
		Purchases:     bulkPurchasesToMCP(p.Purchases, isOwner, ownerPrefs, func(p schema.SwitchPurchase) schema.ECPartPurchase { return schema.ECPartPurchase(p) }),
		TotalQuantity: p.Purchases.TotalQuantity(),
		OrderStatus:   p.Purchases.OrderStatus(),
		Notes:         p.Notes,
		Visibility:    ownerVisibility(p.Visibility, isOwner),
		HasImage:      p.ImagePath != nil && p.ImageStatus.VisibleTo(isOwner),
		ImageURL:      imgURL,
	}
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.TotalCost = p.Purchases.TotalPrice()
	}
	out.Currency = ownerPrefs.CurrencyFor(out.TotalCost)
	out.ImageStatus, out.ImageRejectionReason = imageStatusToMCP(p.ImagePath != nil, p.ImageStatus, p.ImageRejectionReason, isOwner)

	return out, nil
}

// ToMCPSummary shows the price per [repository.ProfilePreferences.ShowPriceSummary].
func (e ECPart) ToMCPSummary(p repository.ECPart, isOwner bool, ownerPrefs repository.ProfilePreferences) schema.ECPartSummary {
	summary := schema.ECPartSummary{
		ID:          p.ID,
		Brand:       p.Brand,
		Name:        p.Name,
		PartType:    string(p.PartType),
		OrderStatus: p.Purchases.OrderStatus(),
		Visibility:  ownerVisibility(p.Visibility, isOwner),
		HasImage:    p.ImagePath != nil && p.ImageStatus.VisibleTo(isOwner),
	}
	if ownerPrefs.ShowPriceSummary(isOwner) {
		summary.Price = p.Purchases.TotalPrice()
	}
	summary.Currency = ownerPrefs.CurrencyFor(summary.Price)

	return summary
}

// FromMCP leaves ID and UserID unset.
func (e ECPart) FromMCP(in schema.ECPartInput) repository.ECPart {
	return repository.ECPart{
		Brand:      in.Brand,
		Name:       in.Name,
		PartType:   repository.ECPartType(in.PartType),
		Domes:      e.domesFromMCP(in.Domes),
		Sliders:    e.slidersFromMCP(in.Sliders),
		Housings:   e.housingsFromMCP(in.Housings),
		Springs:    e.springsFromMCP(in.Springs),
		Rings:      e.ringsFromMCP(in.Rings),
		Purchases:  bulkPurchasesFromMCP(in.Purchases, func(p schema.ECPartPurchaseInput) schema.SwitchPurchaseInput { return schema.SwitchPurchaseInput(p) }),
		Notes:      in.Notes,
		Visibility: repository.Visibility(in.Visibility),
	}
}

func (e ECPart) domesToMCP(d *repository.ECDomes) *schema.ECDomes {
	if d == nil {
		return nil
	}
	return &schema.ECDomes{Weight: d.Weight, Material: d.Material, Color: d.Color}
}

func (e ECPart) domesFromMCP(d *schema.ECDomes) *repository.ECDomes {
	if d == nil {
		return nil
	}
	return &repository.ECDomes{Weight: d.Weight, Material: d.Material, Color: d.Color}
}

func (e ECPart) slidersToMCP(s *repository.ECSliders) *schema.ECSliders {
	if s == nil {
		return nil
	}
	return &schema.ECSliders{Size: convertPtr[string](s.Size), Stem: convertPtr[string](s.Stem), Material: s.Material}
}

func (e ECPart) slidersFromMCP(s *schema.ECSliders) *repository.ECSliders {
	if s == nil {
		return nil
	}
	return &repository.ECSliders{
		Size:     convertPtr[repository.ECPartSize](s.Size),
		Stem:     convertPtr[repository.ECSliderStem](s.Stem),
		Material: s.Material,
	}
}

func (e ECPart) housingsToMCP(h *repository.ECHousings) *schema.ECHousings {
	if h == nil {
		return nil
	}
	return &schema.ECHousings{Size: convertPtr[string](h.Size), Material: h.Material}
}

func (e ECPart) housingsFromMCP(h *schema.ECHousings) *repository.ECHousings {
	if h == nil {
		return nil
	}
	return &repository.ECHousings{Size: convertPtr[repository.ECPartSize](h.Size), Material: h.Material}
}

func (e ECPart) springsToMCP(s *repository.ECSprings) *schema.ECSprings {
	if s == nil {
		return nil
	}
	return &schema.ECSprings{Material: s.Material}
}

func (e ECPart) springsFromMCP(s *schema.ECSprings) *repository.ECSprings {
	if s == nil {
		return nil
	}
	return &repository.ECSprings{Material: s.Material}
}

func (e ECPart) ringsToMCP(r *repository.ECRings) *schema.ECRings {
	if r == nil {
		return nil
	}
	return &schema.ECRings{Material: r.Material, Thickness: r.Thickness}
}

func (e ECPart) ringsFromMCP(r *schema.ECRings) *repository.ECRings {
	if r == nil {
		return nil
	}
	return &repository.ECRings{Material: r.Material, Thickness: r.Thickness}
}
