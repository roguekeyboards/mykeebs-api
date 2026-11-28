package repomcp

import (
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Deskmat maps repository.Deskmat to and from its MCP tool shape. Like
// [Keyboard], it never signs image URLs; ToMCP reports only HasImages.
type Deskmat struct{}

// ToMCP maps a repository.Deskmat to its MCP tool shape. The owner always
// sees their own purchase.price; a non-owner sees it only if
// ownerPrefs.ShowPriceToOthers. KeycapSetID passes through unchecked, even
// if that set is gone.
func (d Deskmat) ToMCP(dm repository.Deskmat, isOwner bool, ownerPrefs repository.ProfilePreferences) schema.Deskmat {
	return schema.Deskmat{
		ID:            dm.ID,
		Brand:         dm.Brand,
		Name:          dm.Name,
		WidthMM:       dm.WidthMM,
		HeightMM:      dm.HeightMM,
		ThicknessMM:   dm.ThicknessMM,
		Material:      dm.Material,
		StitchedEdges: dm.StitchedEdges,
		KeycapSetID:   dm.KeycapSetID,
		Purchase:      d.purchaseToMCP(dm.Purchase, isOwner, ownerPrefs),
		Notes:         dm.Notes,
		Visibility:    ownerVisibility(dm.Visibility, isOwner),
		HasImages:     d.hasImages(dm, isOwner),
	}
}

// ToMCPSummary lifts order_status and price out of purchase. The price is
// shown per ownerPrefs.ShowPriceToMe (owner) or
// ownerPrefs.ShowPriceToOthers (non-owner); unlike [Deskmat.ToMCP], the
// owner isn't always shown it.
func (d Deskmat) ToMCPSummary(dm repository.Deskmat, isOwner bool, ownerPrefs repository.ProfilePreferences) schema.DeskmatSummary {
	summary := schema.DeskmatSummary{
		ID:          dm.ID,
		Brand:       dm.Brand,
		Name:        dm.Name,
		Material:    dm.Material,
		OrderStatus: dm.Purchase.OrderStatus,
		HasImages:   d.hasImages(dm, isOwner),
		Visibility:  ownerVisibility(dm.Visibility, isOwner),
	}
	if ownerPrefs.ShowPriceSummary(isOwner) {
		summary.Price = dm.Purchase.Price
	}
	summary.Currency = ownerPrefs.CurrencyFor(summary.Price)

	return summary
}

// ImagesToMCP lists the deskmat's images the caller may see, in the order
// they were added. Only the owner sees each one's status.
func (d Deskmat) ImagesToMCP(dm repository.Deskmat, isOwner bool) []schema.DeskmatImage {
	out := []schema.DeskmatImage{}
	for _, img := range repository.SortedDeskmatImages(dm.Images) {
		if !img.Status.VisibleTo(isOwner) {
			continue
		}
		entry := schema.DeskmatImage{ImageID: img.ImageID}
		entry.Status, entry.RejectionReason = imageStatusToMCP(true, img.Status, img.RejectionReason, isOwner)
		out = append(out, entry)
	}

	return out
}

func (d Deskmat) hasImages(dm repository.Deskmat, isOwner bool) bool {
	return anyVisible(dm.Images, func(e repository.DeskmatImageEntry) repository.ImageStatus { return e.Status }, isOwner)
}

func (d Deskmat) purchaseToMCP(p repository.DeskmatPurchase, isOwner bool, ownerPrefs repository.ProfilePreferences) *schema.DeskmatPurchase {
	kp := Keyboard{}.purchaseToMCP(repository.KeyboardPurchase(p), isOwner, ownerPrefs)
	if kp == nil {
		return nil
	}

	out := schema.DeskmatPurchase(*kp)
	return &out
}

// FromMCP maps a create_deskmat/update_deskmat argument to its repository
// shape, leaving ID and UserID unset.
func (d Deskmat) FromMCP(in schema.DeskmatInput) repository.Deskmat {
	return repository.Deskmat{
		Brand:         in.Brand,
		Name:          in.Name,
		WidthMM:       in.WidthMM,
		HeightMM:      in.HeightMM,
		ThicknessMM:   in.ThicknessMM,
		Material:      in.Material,
		StitchedEdges: in.StitchedEdges,
		KeycapSetID:   in.KeycapSetID,
		Purchase:      d.purchaseFromMCP(in.Purchase),
		Notes:         in.Notes,
		Visibility:    repository.Visibility(in.Visibility),
	}
}

func (d Deskmat) purchaseFromMCP(p *schema.DeskmatPurchaseInput) repository.DeskmatPurchase {
	if p == nil {
		return repository.DeskmatPurchase{}
	}

	return repository.DeskmatPurchase(Keyboard{}.purchaseFromMCP((*schema.KeyboardPurchaseInput)(p)))
}
