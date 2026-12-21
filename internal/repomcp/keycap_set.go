package repomcp

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// KeycapSet maps repository.KeycapSet to and from its MCP tool shape.
type KeycapSet struct {
	Images repository.KeycapKitImageStore
}

// ToMCP shows each kit's purchase.price to the owner always, and to anyone else only if
// ownerPrefs.ShowPriceToOthers.
func (ks KeycapSet) ToMCP(ctx context.Context, set repository.KeycapSet, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) (schema.KeycapSet, error) {
	var kits []schema.KeycapKit
	if len(set.Kits) > 0 {
		sorted := repository.SortedKits(set.Kits)
		kits = make([]schema.KeycapKit, len(sorted))
		for i, kit := range sorted {
			var err error
			kits[i], err = ks.KitToMCP(ctx, kit, isOwner, ownerPrefs, set.Visibility == repository.VisibilityPublic)
			if err != nil {
				return schema.KeycapSet{}, err
			}
		}
	}

	out := schema.KeycapSet{
		ID:           set.ID,
		Brand:        set.Brand,
		Name:         set.Name,
		Profile:      set.Profile,
		Material:     set.Material,
		LegendMethod: set.LegendMethod,
		Notes:        set.Notes,
		Visibility:   ownerVisibility(set.Visibility, isOwner),
		Kits:         kits,
		PrimaryKitID: validPrimaryKitID(set.PrimaryKitID, set.Kits),
		OrderStatus:  repository.AggregateOrderStatus(set.Kits),
		Available:    usage.KeycapSetAvailable(set),
	}
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.TotalCost = set.TotalCost()
	}
	out.Currency = ownerPrefs.CurrencyFor(out.TotalCost)

	return out, nil
}

// ToMCPSummary shows TotalCost per ownerPrefs.ShowPriceToMe (owner) or
// ownerPrefs.ShowPriceToOthers (non-owner).
func (ks KeycapSet) ToMCPSummary(set repository.KeycapSet, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) schema.KeycapSetSummary {
	primaryKitID := validPrimaryKitID(set.PrimaryKitID, set.Kits)
	primaryKit := findKit(primaryKitID, set.Kits)

	summary := schema.KeycapSetSummary{
		ID:                 set.ID,
		Brand:              set.Brand,
		Name:               set.Name,
		Profile:            set.Profile,
		PrimaryKitID:       primaryKitID,
		PrimaryKitHasImage: primaryKit != nil && primaryKit.ImagePath != nil && primaryKit.ImageStatus.VisibleTo(isOwner),
		OrderStatus:        repository.AggregateOrderStatus(set.Kits),
		Available:          usage.KeycapSetAvailable(set),
	}
	if ownerPrefs.ShowPriceSummary(isOwner) {
		summary.TotalCost = set.TotalCost()
	}
	summary.Currency = ownerPrefs.CurrencyFor(summary.TotalCost)
	summary.Visibility = ownerVisibility(set.Visibility, isOwner)

	return summary
}

// FromMCP leaves ID, UserID and the kits unset.
func (ks KeycapSet) FromMCP(in schema.KeycapSetInput) repository.KeycapSet {
	return repository.KeycapSet{
		Brand:        in.Brand,
		Name:         in.Name,
		Profile:      in.Profile,
		Material:     in.Material,
		LegendMethod: in.LegendMethod,
		Notes:        in.Notes,
		Visibility:   repository.Visibility(in.Visibility),
	}
}

// KitToMCP maps a repository.KeycapKit to its MCP tool shape. public
// reports whether its set is public.
func (ks KeycapSet) KitToMCP(ctx context.Context, k repository.KeycapKit, isOwner bool, ownerPrefs repository.ProfilePreferences, public bool) (schema.KeycapKit, error) {
	imgURL, err := imageURL(ctx, ks.Images, k.ImagePath, k.ImageStatus, public)
	if err != nil {
		return schema.KeycapKit{}, err
	}

	out := schema.KeycapKit{
		KitID:    k.KitID,
		Name:     k.Name,
		HasImage: k.ImagePath != nil && k.ImageStatus.VisibleTo(isOwner),
		ImageURL: imgURL,
		Purchase: ks.kitPurchaseToMCP(k.Purchase, isOwner, ownerPrefs),
	}
	out.ImageStatus, out.ImageRejectionReason = imageStatusToMCP(k.ImagePath != nil, k.ImageStatus, k.ImageRejectionReason, isOwner)

	return out, nil
}

// KitFromMCP leaves KitID and ImagePath unset.
func (ks KeycapSet) KitFromMCP(in schema.KeycapKitInput) repository.KeycapKit {
	return repository.KeycapKit{
		Name:     in.Name,
		Purchase: ks.kitPurchaseFromMCP(in.Purchase),
	}
}

func (ks KeycapSet) kitPurchaseFromMCP(p *schema.KeycapKitPurchaseInput) repository.KeycapKitPurchase {
	if p == nil {
		return repository.KeycapKitPurchase{}
	}

	return repository.KeycapKitPurchase{
		Vendor:                p.Vendor,
		Price:                 p.Price,
		OrderDate:             p.OrderDate,
		DeliveryDate:          p.DeliveryDate,
		EstimatedDeliveryDate: p.EstimatedDeliveryDate,
		OrderStatus:           p.OrderStatus,
	}
}

func (ks KeycapSet) kitPurchaseToMCP(p repository.KeycapKitPurchase, isOwner bool, ownerPrefs repository.ProfilePreferences) *schema.KeycapKitPurchase {
	kp := Keyboard{}.purchaseToMCP(repository.KeyboardPurchase(p), isOwner, ownerPrefs)
	if kp == nil {
		return nil
	}

	out := schema.KeycapKitPurchase(*kp)
	return &out
}

func validPrimaryKitID(primaryKitID *string, kits map[string]repository.KeycapKit) *string {
	if primaryKitID == nil {
		return nil
	}
	if _, ok := kits[*primaryKitID]; !ok {
		return nil
	}
	return primaryKitID
}
