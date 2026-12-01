package repoapi

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
)

// Switch maps repository.Switch to and from its wire representations.
type Switch struct {
	Images repository.SwitchImageStore
}

// ToAPI maps a repository.Switch to its wire representation. The owner
// always sees their own purchases' prices; a non-owner sees them only if
// ownerPrefs.ShowPriceToOthers. usage is what the owner's current builds
// use. Returns an error if a stored purchase date doesn't match dateLayout,
// or an image fails to sign.
func (s Switch) ToAPI(ctx context.Context, sw repository.Switch, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage) (api.Switch, error) {
	purchases, err := bulkPurchasesToAPI(sw.Purchases, isOwner, ownerPrefs)
	if err != nil {
		return api.Switch{}, err
	}

	image, err := imageToAPI(ctx, s.Images, sw.ImagePath, sw.ImageStatus, sw.ImageRejectionReason, isOwner)
	if err != nil {
		return api.Switch{}, fmt.Errorf("signing switch image: %w", err)
	}

	out := api.Switch{
		Id:                sw.ID,
		Brand:             sw.Brand,
		Manufacturer:      sw.Manufacturer,
		Name:              sw.Name,
		Type:              sw.Type,
		Pins:              sw.Pins,
		FactoryLubed:      sw.FactoryLubed,
		Material:          s.materialToAPI(sw.Material),
		Force:             s.forceToAPI(sw.Force),
		Spring:            s.springToAPI(sw.Spring),
		Mods:              s.modsToAPI(sw.Mods),
		Purchases:         purchases,
		TotalQuantity:     sw.Purchases.TotalQuantity(),
		AvailableQuantity: usage.SwitchQuantity(sw),
		OrderStatus:       sw.Purchases.OrderStatus(),
		Notes:             sw.Notes,
		Visibility:        ownerVisibility(sw.Visibility, isOwner),
		Image:             image,
	}
	if ownerPrefs.ShowPriceSingle(isOwner) {
		out.TotalCost = sw.Purchases.TotalPrice()
	}
	out.Currency = ownerPrefs.CurrencyFor(out.TotalCost)

	return out, nil
}

// ToRepo maps a generated SwitchInput (already schema-validated by the
// OpenAPI request validator) to a repository.Switch. It does not set UserID
// or ID - those come from the request's path/caller, not the body, and stay
// the handler's responsibility.
func (s Switch) ToRepo(in api.SwitchInput) repository.Switch {
	return repository.Switch{
		Brand:        in.Brand,
		Manufacturer: in.Manufacturer,
		Name:         in.Name,
		Type:         in.Type,
		Pins:         in.Pins,
		FactoryLubed: in.FactoryLubed,
		Material:     s.materialToRepo(in.Material),
		Force:        s.forceToRepo(in.Force),
		Spring:       s.springToRepo(in.Spring),
		Mods:         s.modsToRepo(in.Mods),
		Purchases:    bulkPurchasesToRepo(in.Purchases),
		Notes:        in.Notes,
		Visibility:   repository.Visibility(in.Visibility),
	}
}

// SplitToRequest maps a generated SwitchSplitInput (already
// schema-validated) to a switchsplit.Request.
func (s Switch) SplitToRequest(in api.SwitchSplitInput) switchsplit.Request {
	entries := make([]switchsplit.Entry, len(in.Purchases))
	for i, p := range in.Purchases {
		entries[i] = switchsplit.Entry{Purchase: p.Purchase, Count: p.Count}
	}
	return switchsplit.Request{Entries: entries, Mods: s.modsToRepo(&in.Mods)}
}

// StripPrices clears the prices [Switch.ToAPI] sets on out.
func (s Switch) StripPrices(out *api.Switch) {
	out.TotalCost = nil
	out.Currency = nil
	out.Purchases = stripBulkPurchasePrices(out.Purchases)
}

func (s Switch) materialToAPI(m repository.SwitchMaterial) *api.SwitchMaterial {
	if m.TopHousing == nil && m.BottomHousing == nil && m.Stem == nil {
		return nil
	}

	return &api.SwitchMaterial{
		TopHousing:    m.TopHousing,
		BottomHousing: m.BottomHousing,
		Stem:          m.Stem,
	}
}

func (s Switch) materialToRepo(m *api.SwitchMaterial) repository.SwitchMaterial {
	if m == nil {
		return repository.SwitchMaterial{}
	}

	return repository.SwitchMaterial{
		TopHousing:    m.TopHousing,
		BottomHousing: m.BottomHousing,
		Stem:          m.Stem,
	}
}

func (s Switch) forceToAPI(f repository.SwitchForce) *api.SwitchForce {
	if f.Actuation == nil && f.BottomOut == nil {
		return nil
	}

	return &api.SwitchForce{
		Actuation: f.Actuation,
		BottomOut: f.BottomOut,
	}
}

func (s Switch) forceToRepo(f *api.SwitchForce) repository.SwitchForce {
	if f == nil {
		return repository.SwitchForce{}
	}

	return repository.SwitchForce{
		Actuation: f.Actuation,
		BottomOut: f.BottomOut,
	}
}

func (s Switch) springToAPI(sp repository.SwitchSpring) *api.SwitchSpring {
	if sp.Material == nil && sp.PreTravel == nil && sp.TotalTravel == nil && sp.Length == nil {
		return nil
	}

	return &api.SwitchSpring{
		Material:    sp.Material,
		PreTravel:   sp.PreTravel,
		TotalTravel: sp.TotalTravel,
		Length:      sp.Length,
	}
}

func (s Switch) springToRepo(sp *api.SwitchSpring) repository.SwitchSpring {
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

func (s Switch) modsToAPI(m repository.SwitchMods) *api.SwitchMods {
	if m == (repository.SwitchMods{}) {
		return nil
	}

	out := &api.SwitchMods{}
	if f := m.Film; f != (repository.SwitchFilm{}) {
		out.Film = &api.SwitchFilm{Brand: f.Brand, Material: f.Material, Thickness: f.Thickness}
	}
	if st := m.Stem; st != (repository.SwitchStemMod{}) {
		out.Stem = &api.SwitchStemMod{Name: st.Name, Material: st.Material, Lube: st.Lube}
	}
	if sp := m.Spring; sp != (repository.SwitchSpringMod{}) {
		out.Spring = &api.SwitchSpringMod{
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

func (s Switch) modsToRepo(m *api.SwitchMods) repository.SwitchMods {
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
