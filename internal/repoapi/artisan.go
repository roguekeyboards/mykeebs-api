package repoapi

import (
	"context"

	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Artisan maps repository.Artisan to and from its wire representations,
// resolving the keycap set it references.
type Artisan struct {
	Images        repository.ArtisanImageStore
	KeycapSetRepo repository.KeycapSetRepository
}

// ToAPI maps a repository.Artisan to its wire representation. The owner
// always sees their own purchase.price; a non-owner sees it only if
// ownerPrefs.ShowPriceToOthers. keycap_set is resolved from the owner's
// keycap sets and left out when that set no longer exists. Returns an error
// if a stored purchase date doesn't match dateLayout, the keycap set can't
// be read, or the image fails to sign. usage is what the owner's current
// builds use.
func (a Artisan) ToAPI(
	ctx context.Context, art repository.Artisan, isOwner bool, ownerPrefs repository.ProfilePreferences, usage availability.Usage,
) (api.Artisan, error) {
	purchase, err := a.purchaseToAPI(art.Purchase, isOwner, ownerPrefs)
	if err != nil {
		return api.Artisan{}, err
	}

	keycapSet, err := keycapSetRefToAPI(ctx, a.KeycapSetRepo, art.UserID, art.KeycapSetID)
	if err != nil {
		return api.Artisan{}, err
	}

	image, err := imageToAPI(ctx, a.Images, art.ImagePath, art.ImageStatus, art.ImageRejectionReason, isOwner)
	if err != nil {
		return api.Artisan{}, err
	}

	return api.Artisan{
		Id:         art.ID,
		Maker:      art.Maker,
		Name:       art.Name,
		Colorway:   art.Colorway,
		Size:       art.Size,
		Profile:    art.Profile,
		Row:        art.Row,
		Material:   art.Material,
		KeycapSet:  keycapSet,
		Purchase:   purchase,
		Available:  usage.ArtisanAvailable(art),
		Notes:      art.Notes,
		Visibility: ownerVisibility(art.Visibility, isOwner),
		Image:      image,
	}, nil
}

// ToRepo maps an ArtisanInput to a repository.Artisan, leaving UserID, ID
// and the image unset.
func (a Artisan) ToRepo(in api.ArtisanInput) repository.Artisan {
	return repository.Artisan{
		Maker:       in.Maker,
		Name:        in.Name,
		Colorway:    in.Colorway,
		Size:        in.Size,
		Profile:     in.Profile,
		Row:         in.Row,
		Material:    in.Material,
		KeycapSetID: in.KeycapSetId,
		Purchase:    a.purchaseToRepo(in.Purchase),
		Notes:       in.Notes,
		Visibility:  repository.Visibility(in.Visibility),
	}
}

// StripPrices clears the prices [Artisan.ToAPI] sets on out.
func (a Artisan) StripPrices(out *api.Artisan) {
	out.Purchase = Keyboard{}.stripPurchasePrice(out.Purchase)
}

func (a Artisan) purchaseToAPI(p repository.ArtisanPurchase, isOwner bool, ownerPrefs repository.ProfilePreferences) (*api.Purchase, error) {
	return Keyboard{}.purchaseToAPI(repository.KeyboardPurchase(p), isOwner, ownerPrefs)
}

func (a Artisan) purchaseToRepo(p *api.PurchaseInput) repository.ArtisanPurchase {
	return repository.ArtisanPurchase(Keyboard{}.purchaseToRepo(p))
}
