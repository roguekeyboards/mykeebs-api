package repoapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Deskmat maps repository.Deskmat to and from its wire representations,
// resolving the keycap set it references.
type Deskmat struct {
	Images        repository.DeskmatImageStore
	KeycapSetRepo repository.KeycapSetRepository
}

// ToAPI maps a repository.Deskmat to its wire representation. The owner
// always sees their own purchase.price; a non-owner sees it only if
// ownerPrefs.ShowPriceToOthers. keycap_set is resolved from the owner's
// keycap sets and left out when that set no longer exists. Returns an error
// if a stored purchase date doesn't match dateLayout, the keycap set can't
// be read, or an image fails to sign.
func (d Deskmat) ToAPI(ctx context.Context, dm repository.Deskmat, isOwner bool, ownerPrefs repository.ProfilePreferences) (api.Deskmat, error) {
	purchase, err := d.purchaseToAPI(dm.Purchase, isOwner, ownerPrefs)
	if err != nil {
		return api.Deskmat{}, err
	}

	keycapSet, err := d.keycapSetToAPI(ctx, dm.UserID, dm.KeycapSetID)
	if err != nil {
		return api.Deskmat{}, err
	}

	imgs, err := galleryImagesToAPI(ctx, repository.SortedDeskmatImages(dm.Images), isOwner, d.galleryImage)
	if err != nil {
		return api.Deskmat{}, fmt.Errorf("deskmat images: %w", err)
	}

	return api.Deskmat{
		Id:            dm.ID,
		Brand:         dm.Brand,
		Name:          dm.Name,
		WidthMm:       dm.WidthMM,
		HeightMm:      dm.HeightMM,
		ThicknessMm:   dm.ThicknessMM,
		Material:      dm.Material,
		StitchedEdges: dm.StitchedEdges,
		KeycapSet:     keycapSet,
		Purchase:      purchase,
		Notes:         dm.Notes,
		Visibility:    ownerVisibility(dm.Visibility, isOwner),
		Images:        imgs,
	}, nil
}

func (d Deskmat) galleryImage(img repository.DeskmatImage) galleryImage {
	return galleryImage{
		id:     img.ImageID,
		status: img.Status,
		reason: img.RejectionReason,
		signGet: func(ctx context.Context) (string, error) {
			return d.Images.SignGet(ctx, img.Path)
		},
	}
}

func (d Deskmat) keycapSetToAPI(ctx context.Context, ownerID string, id *string) (*api.KeycapSetRef, error) {
	if id == nil {
		return nil, nil //nolint:nilnil // no keycap set is a valid, expected result
	}

	ks, err := d.KeycapSetRepo.Get(ctx, ownerID, *id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil //nolint:nilnil // a deleted keycap set reads as none
	}
	if err != nil {
		return nil, fmt.Errorf("getting keycap set %q: %w", *id, err)
	}

	return &api.KeycapSetRef{Id: ks.ID, Brand: ks.Brand, Name: ks.Name, Profile: ks.Profile}, nil
}

// ToRepo maps a DeskmatInput to a repository.Deskmat, leaving UserID, ID
// and Images unset.
func (d Deskmat) ToRepo(in api.DeskmatInput) repository.Deskmat {
	return repository.Deskmat{
		Brand:         in.Brand,
		Name:          in.Name,
		WidthMM:       in.WidthMm,
		HeightMM:      in.HeightMm,
		ThicknessMM:   in.ThicknessMm,
		Material:      in.Material,
		StitchedEdges: in.StitchedEdges,
		KeycapSetID:   in.KeycapSetId,
		Purchase:      d.purchaseToRepo(in.Purchase),
		Notes:         in.Notes,
		Visibility:    repository.Visibility(in.Visibility),
	}
}

// StripPrices clears the prices [Deskmat.ToAPI] sets on out.
func (d Deskmat) StripPrices(out *api.Deskmat) {
	out.Purchase = Keyboard{}.stripPurchasePrice(out.Purchase)
}

func (d Deskmat) purchaseToAPI(p repository.DeskmatPurchase, isOwner bool, ownerPrefs repository.ProfilePreferences) (*api.Purchase, error) {
	return Keyboard{}.purchaseToAPI(repository.KeyboardPurchase(p), isOwner, ownerPrefs)
}

func (d Deskmat) purchaseToRepo(p *api.PurchaseInput) repository.DeskmatPurchase {
	return repository.DeskmatPurchase(Keyboard{}.purchaseToRepo(p))
}
