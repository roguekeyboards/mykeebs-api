package repomcp

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Artisan maps repository.Artisan to and from its MCP tool shape.
type Artisan struct {
	KeycapSetRepo repository.KeycapSetRepository
	Images        repository.ArtisanImageStore
}

// ToMCP shows purchase.price to the owner always, and to anyone else only if
// ownerPrefs.ShowPriceToOthers. KeycapSetID is left out when that set no longer exists.
func (a Artisan) ToMCP(ctx context.Context, art repository.Artisan, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) (schema.Artisan, error) {
	keycapSetID, err := keycapSetIDToMCP(ctx, a.KeycapSetRepo, art.UserID, art.KeycapSetID)
	if err != nil {
		return schema.Artisan{}, err
	}
	imgURL, err := imageURL(ctx, a.Images, art.ImagePath, art.ImageStatus, art.Visibility == repository.VisibilityPublic)
	if err != nil {
		return schema.Artisan{}, err
	}

	out := schema.Artisan{
		ID:          art.ID,
		Maker:       art.Maker,
		Name:        art.Name,
		Colorway:    art.Colorway,
		Size:        art.Size,
		Profile:     art.Profile,
		Row:         art.Row,
		Material:    art.Material,
		KeycapSetID: keycapSetID,
		Purchase:    a.purchaseToMCP(art.Purchase, isOwner, ownerPrefs),
		Available:   usage.ArtisanAvailable(art),
		Notes:       art.Notes,
		Visibility:  ownerVisibility(art.Visibility, isOwner),
		HasImage:    art.ImagePath != nil && art.ImageStatus.VisibleTo(isOwner),
		ImageURL:    imgURL,
	}
	out.ImageStatus, out.ImageRejectionReason = imageStatusToMCP(art.ImagePath != nil, art.ImageStatus, art.ImageRejectionReason, isOwner)

	return out, nil
}

// ToMCPSummary lifts order_status and price out of purchase. The price is shown per
// ownerPrefs.ShowPriceToMe (owner) or ownerPrefs.ShowPriceToOthers (non-owner).
func (a Artisan) ToMCPSummary(art repository.Artisan, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) schema.ArtisanSummary {
	summary := schema.ArtisanSummary{
		ID:          art.ID,
		Maker:       art.Maker,
		Name:        art.Name,
		Colorway:    art.Colorway,
		OrderStatus: art.Purchase.OrderStatus,
		Available:   usage.ArtisanAvailable(art),
		HasImage:    art.ImagePath != nil && art.ImageStatus.VisibleTo(isOwner),
		Visibility:  ownerVisibility(art.Visibility, isOwner),
	}
	if ownerPrefs.ShowPriceSummary(isOwner) {
		summary.Price = art.Purchase.Price
	}
	summary.Currency = ownerPrefs.CurrencyFor(summary.Price)

	return summary
}

func (a Artisan) purchaseToMCP(p repository.ArtisanPurchase, isOwner bool, ownerPrefs repository.ProfilePreferences) *schema.ArtisanPurchase {
	kp := Keyboard{}.purchaseToMCP(repository.KeyboardPurchase(p), isOwner, ownerPrefs)
	if kp == nil {
		return nil
	}

	out := schema.ArtisanPurchase(*kp)
	return &out
}

// FromMCP leaves ID and UserID unset.
func (a Artisan) FromMCP(in schema.ArtisanInput) repository.Artisan {
	return repository.Artisan{
		Maker:       in.Maker,
		Name:        in.Name,
		Colorway:    in.Colorway,
		Size:        in.Size,
		Profile:     in.Profile,
		Row:         in.Row,
		Material:    in.Material,
		KeycapSetID: in.KeycapSetID,
		Purchase:    a.purchaseFromMCP(in.Purchase),
		Notes:       in.Notes,
		Visibility:  repository.Visibility(in.Visibility),
	}
}

func (a Artisan) purchaseFromMCP(p *schema.ArtisanPurchaseInput) repository.ArtisanPurchase {
	if p == nil {
		return repository.ArtisanPurchase{}
	}

	return repository.ArtisanPurchase(Keyboard{}.purchaseFromMCP((*schema.KeyboardPurchaseInput)(p)))
}
