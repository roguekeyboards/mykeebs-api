package repomcp

import (
	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// KeycapSet maps repository.KeycapSet to and from its MCP tool shape.
// KitToMCP reports only HasImage, never a signed URL.
type KeycapSet struct{}

// ToMCP maps a repository.KeycapSet to its MCP tool shape. The owner
// always sees each kit's own purchase.price; a non-owner sees it only if
// ownerPrefs.ShowPriceToOthers. usage is what the owner's current builds
// use.
func (ks KeycapSet) ToMCP(set repository.KeycapSet, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) schema.KeycapSet {
	var kits []schema.KeycapKit
	if len(set.Kits) > 0 {
		sorted := repository.SortedKits(set.Kits)
		kits = make([]schema.KeycapKit, len(sorted))
		for i, kit := range sorted {
			kits[i] = ks.KitToMCP(kit, isOwner, ownerPrefs)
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

	return out
}

// ToMCPSummary lifts nothing extra out of the set beyond the summary
// fields themselves and PrimaryKitHasImage, which - like KitToMCP's
// HasImage - reports presence only, never a signed URL a list result
// would then be stuck carrying a short-lived value in. TotalCost is shown
// per ownerPrefs.ShowPriceToMe (owner) or ownerPrefs.ShowPriceToOthers
// (non-owner) - unlike [KeycapSet.ToMCP], the owner isn't unconditionally
// shown price here.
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

// FromMCP maps a create_keycap_set/update_keycap_set tool argument to its
// repository shape. ID and UserID are left unset: the caller sets ID, and
// UserID comes from ctx in the repository layer. Kits are left unset too -
// a set write never carries kits, which are managed one at a time via
// their own tools.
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

// KitToMCP maps a repository.KeycapKit to its MCP tool shape. ImagePath
// collapses to the HasImage bool, never a URL - see schema.KeycapKit for
// why.
func (ks KeycapSet) KitToMCP(k repository.KeycapKit, isOwner bool, ownerPrefs repository.ProfilePreferences) schema.KeycapKit {
	out := schema.KeycapKit{
		KitID:    k.KitID,
		Name:     k.Name,
		HasImage: k.ImagePath != nil && k.ImageStatus.VisibleTo(isOwner),
		Purchase: ks.kitPurchaseToMCP(k.Purchase, isOwner, ownerPrefs),
	}
	out.ImageStatus, out.ImageRejectionReason = imageStatusToMCP(k.ImagePath != nil, k.ImageStatus, k.ImageRejectionReason, isOwner)

	return out
}

// KitFromMCP maps a create_keycap_kit/update_keycap_kit tool argument to
// its repository shape. KitID and ImagePath are left unset: the caller
// sets KitID (fresh on create, preserved on update), and a kit's image is
// managed entirely through its own tools, never carried in a kit write.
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

// validPrimaryKitID returns primaryKitID unchanged if it names a kit still
// present in kits, or nil otherwise (never set, or naming a since-deleted
// kit) - callers must not surface a dangling reference.
func validPrimaryKitID(primaryKitID *string, kits map[string]repository.KeycapKit) *string {
	if primaryKitID == nil {
		return nil
	}
	if _, ok := kits[*primaryKitID]; !ok {
		return nil
	}
	return primaryKitID
}
