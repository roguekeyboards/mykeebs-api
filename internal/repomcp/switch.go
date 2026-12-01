package repomcp

import (
	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
)

// Switch maps repository.Switch to and from its MCP tool shape. It has no
// dependencies - unlike repoapi.Switch, this never signs an image URL;
// ToMCP reports only HasImage.
type Switch struct{}

// ToMCP maps a repository.Switch to its MCP tool shape. Optional fields
// pass through as pointers rather than being dereferenced, so a recorded
// zero survives the round trip instead of being indistinguishable from
// unset - the same reason [repoapi.Switch.ToAPI] keeps them. The nested
// material/force/spring groups still collapse to nil when every field in
// them is unset, so an all-empty group is omitted entirely. The owner
// always sees their own purchases' prices; a non-owner sees them only if
// ownerPrefs.ShowPriceToOthers. usage is what the owner's current builds
// use.
func (s Switch) ToMCP(sw repository.Switch, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) schema.Switch {
	out := schema.Switch{
		ID:                sw.ID,
		Brand:             sw.Brand,
		Manufacturer:      sw.Manufacturer,
		Name:              sw.Name,
		Type:              sw.Type,
		Pins:              sw.Pins,
		FactoryLubed:      sw.FactoryLubed,
		Material:          s.materialToMCP(sw.Material),
		Force:             s.forceToMCP(sw.Force),
		Spring:            s.springToMCP(sw.Spring),
		Mods:              s.modsToMCP(sw.Mods),
		Purchases:         bulkPurchasesToMCP(sw.Purchases, isOwner, ownerPrefs, func(p schema.SwitchPurchase) schema.SwitchPurchase { return p }),
		TotalQuantity:     sw.Purchases.TotalQuantity(),
		AvailableQuantity: usage.SwitchQuantity(sw),
		OrderStatus:       sw.Purchases.OrderStatus(),
		Notes:             sw.Notes,
		Visibility:        ownerVisibility(sw.Visibility, isOwner),
		HasImage:          sw.ImagePath != nil && sw.ImageStatus.VisibleTo(isOwner),
	}
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.TotalCost = sw.Purchases.TotalPrice()
	}
	out.Currency = ownerPrefs.CurrencyFor(out.TotalCost)
	out.ImageStatus, out.ImageRejectionReason = imageStatusToMCP(sw.ImagePath != nil, sw.ImageStatus, sw.ImageRejectionReason, isOwner)

	return out
}

// ToMCPSummary maps a repository.Switch to the abbreviated shape
// list_switches returns. Lifts the purchases' order_status into it, so a
// switch still on order is visible while browsing a list. Price is shown per
// ownerPrefs.ShowPriceToMe (owner) or ownerPrefs.ShowPriceToOthers
// (non-owner) - unlike [Switch.ToMCP], the owner isn't unconditionally
// shown price here.
func (s Switch) ToMCPSummary(sw repository.Switch, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) schema.SwitchSummary {
	summary := schema.SwitchSummary{
		ID:                sw.ID,
		Brand:             sw.Brand,
		Name:              sw.Name,
		Type:              sw.Type,
		AvailableQuantity: usage.SwitchQuantity(sw),
		OrderStatus:       sw.Purchases.OrderStatus(),
		HasImage:          sw.ImagePath != nil && sw.ImageStatus.VisibleTo(isOwner),
	}
	if ownerPrefs.ShowPriceSummary(isOwner) {
		summary.Price = sw.Purchases.TotalPrice()
	}
	summary.Currency = ownerPrefs.CurrencyFor(summary.Price)
	if isOwner {
		v := string(sw.Visibility)
		summary.Visibility = &v
	}

	return summary
}

func (s Switch) materialToMCP(m repository.SwitchMaterial) *schema.SwitchMaterial {
	if m.TopHousing == nil && m.BottomHousing == nil && m.Stem == nil {
		return nil
	}

	return &schema.SwitchMaterial{
		TopHousing:    m.TopHousing,
		BottomHousing: m.BottomHousing,
		Stem:          m.Stem,
	}
}

func (s Switch) forceToMCP(f repository.SwitchForce) *schema.SwitchForce {
	if f.Actuation == nil && f.BottomOut == nil {
		return nil
	}

	return &schema.SwitchForce{
		Actuation: f.Actuation,
		BottomOut: f.BottomOut,
	}
}

func (s Switch) springToMCP(sp repository.SwitchSpring) *schema.SwitchSpring {
	if sp.Material == nil && sp.PreTravel == nil && sp.TotalTravel == nil && sp.Length == nil {
		return nil
	}

	return &schema.SwitchSpring{
		Material:    sp.Material,
		PreTravel:   sp.PreTravel,
		TotalTravel: sp.TotalTravel,
		Length:      sp.Length,
	}
}

func (s Switch) modsToMCP(m repository.SwitchMods) *schema.SwitchMods {
	if m == (repository.SwitchMods{}) {
		return nil
	}

	out := &schema.SwitchMods{}
	if f := m.Film; f != (repository.SwitchFilm{}) {
		out.Film = &schema.SwitchFilm{Brand: f.Brand, Material: f.Material, Thickness: f.Thickness}
	}
	if st := m.Stem; st != (repository.SwitchStemMod{}) {
		out.Stem = &schema.SwitchStemMod{Name: st.Name, Material: st.Material, Lube: st.Lube}
	}
	if sp := m.Spring; sp != (repository.SwitchSpringMod{}) {
		out.Spring = &schema.SwitchSpringMod{
			Name:      sp.Name,
			Material:  sp.Material,
			Length:    sp.Length,
			Actuation: sp.Actuation,
			BottomOut: sp.BottomOut,
			Lube:      sp.Lube,
		}
	}
	return out
}

// SplitFromMCP maps a split_switch tool argument to a switchsplit.Request.
func (s Switch) SplitFromMCP(in schema.SplitSwitchInput) switchsplit.Request {
	entries := make([]switchsplit.Entry, len(in.Purchases))
	for i, p := range in.Purchases {
		entries[i] = switchsplit.Entry{Purchase: p.Purchase, Count: p.Count}
	}
	return switchsplit.Request{Entries: entries, Mods: s.modsFromMCP(&in.Mods)}
}

// FromMCP maps a create_switch/update_switch tool argument to its
// repository shape. ID and UserID are left unset: the caller sets ID
// (fresh for a create, the target's for an update), and UserID comes from
// ctx in the repository layer.
func (s Switch) FromMCP(in schema.SwitchInput) repository.Switch {
	return repository.Switch{
		Brand:        in.Brand,
		Manufacturer: in.Manufacturer,
		Name:         in.Name,
		Type:         in.Type,
		Pins:         in.Pins,
		FactoryLubed: in.FactoryLubed,
		Material:     s.materialFromMCP(in.Material),
		Force:        s.forceFromMCP(in.Force),
		Spring:       s.springFromMCP(in.Spring),
		Mods:         s.modsFromMCP(in.Mods),
		Purchases:    bulkPurchasesFromMCP(in.Purchases, func(p schema.SwitchPurchaseInput) schema.SwitchPurchaseInput { return p }),
		Notes:        in.Notes,
		Visibility:   repository.Visibility(in.Visibility),
	}
}

func (s Switch) materialFromMCP(m *schema.SwitchMaterial) repository.SwitchMaterial {
	if m == nil {
		return repository.SwitchMaterial{}
	}

	return repository.SwitchMaterial{
		TopHousing:    m.TopHousing,
		BottomHousing: m.BottomHousing,
		Stem:          m.Stem,
	}
}

func (s Switch) forceFromMCP(f *schema.SwitchForce) repository.SwitchForce {
	if f == nil {
		return repository.SwitchForce{}
	}

	return repository.SwitchForce{
		Actuation: f.Actuation,
		BottomOut: f.BottomOut,
	}
}

func (s Switch) springFromMCP(sp *schema.SwitchSpring) repository.SwitchSpring {
	if sp == nil {
		return repository.SwitchSpring{}
	}

	return repository.SwitchSpring{
		Material:    sp.Material,
		PreTravel:   sp.PreTravel,
		TotalTravel: sp.TotalTravel,
		Length:      sp.Length,
	}
}

func (s Switch) modsFromMCP(m *schema.SwitchMods) repository.SwitchMods {
	var out repository.SwitchMods
	if m == nil {
		return out
	}

	if f := m.Film; f != nil {
		out.Film = repository.SwitchFilm{Brand: f.Brand, Material: f.Material, Thickness: f.Thickness}
	}
	if st := m.Stem; st != nil {
		out.Stem = repository.SwitchStemMod{Name: st.Name, Material: st.Material, Lube: st.Lube}
	}
	if sp := m.Spring; sp != nil {
		out.Spring = repository.SwitchSpringMod{
			Name:      sp.Name,
			Material:  sp.Material,
			Length:    sp.Length,
			Actuation: sp.Actuation,
			BottomOut: sp.BottomOut,
			Lube:      sp.Lube,
		}
	}
	return out
}
