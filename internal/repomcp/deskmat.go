package repomcp

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Deskmat maps repository.Deskmat to and from its MCP tool shape.
type Deskmat struct {
	KeycapSetRepo repository.KeycapSetRepository
	Images        repository.DeskmatImageStore
}

// ToMCP shows purchase.price to the owner always, and to anyone else only if
// ownerPrefs.ShowPriceToOthers. KeycapSetID is left out when that set no longer exists.
func (d Deskmat) ToMCP(ctx context.Context, dm repository.Deskmat, isOwner bool, ownerPrefs repository.ProfilePreferences) (schema.Deskmat, error) {
	keycapSetID, err := keycapSetIDToMCP(ctx, d.KeycapSetRepo, dm.UserID, dm.KeycapSetID)
	if err != nil {
		return schema.Deskmat{}, err
	}

	return schema.Deskmat{
		ID:            dm.ID,
		Brand:         dm.Brand,
		Name:          dm.Name,
		WidthMM:       dm.WidthMM,
		HeightMM:      dm.HeightMM,
		ThicknessMM:   dm.ThicknessMM,
		Material:      dm.Material,
		StitchedEdges: dm.StitchedEdges,
		KeycapSetID:   keycapSetID,
		Purchase:      d.purchaseToMCP(dm.Purchase, isOwner, ownerPrefs),
		Notes:         dm.Notes,
		Visibility:    ownerVisibility(dm.Visibility, isOwner),
		HasImages:     d.hasImages(dm, isOwner),
	}, nil
}

// ToMCPSummary lifts order_status and price out of purchase. The price is shown per
// ownerPrefs.ShowPriceToMe (owner) or ownerPrefs.ShowPriceToOthers (non-owner).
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
func (d Deskmat) ImagesToMCP(ctx context.Context, dm repository.Deskmat, isOwner bool) ([]schema.DeskmatImage, error) {
	out := []schema.DeskmatImage{}
	for _, img := range repository.SortedDeskmatImages(dm.Images) {
		if !img.Status.VisibleTo(isOwner) {
			continue
		}
		url, err := imageURL(ctx, d.Images, &img.Path, img.Status, dm.Visibility == repository.VisibilityPublic)
		if err != nil {
			return nil, err
		}
		entry := schema.DeskmatImage{ImageID: img.ImageID, URL: url}
		entry.Status, entry.RejectionReason = imageStatusToMCP(true, img.Status, img.RejectionReason, isOwner)
		out = append(out, entry)
	}

	return out, nil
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

// FromMCP leaves ID and UserID unset.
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
