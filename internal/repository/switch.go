package repository

import (
	"context"
	"fmt"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// SwitchMaterial is the housing/stem material makeup of a switch.
type SwitchMaterial struct {
	TopHousing    *string `dynamodbav:"top_housing,omitempty" json:"top_housing,omitempty"`
	BottomHousing *string `dynamodbav:"bottom_housing,omitempty" json:"bottom_housing,omitempty"`
	Stem          *string `dynamodbav:"stem,omitempty" json:"stem,omitempty"`
}

// SwitchForce is a switch's nominal actuation/bottom-out force, in grams.
type SwitchForce struct {
	Actuation *float64 `dynamodbav:"actuation,omitempty" json:"actuation,omitempty"`
	BottomOut *float64 `dynamodbav:"bottom_out,omitempty" json:"bottom_out,omitempty"`
}

// SwitchSpring is a switch's spring material, plus its length and travel
// distances in mm.
type SwitchSpring struct {
	Material    *string  `dynamodbav:"material,omitempty" json:"material,omitempty"`
	PreTravel   *float64 `dynamodbav:"pre_travel,omitempty" json:"pre_travel,omitempty"`
	TotalTravel *float64 `dynamodbav:"total_travel,omitempty" json:"total_travel,omitempty"`
	Length      *float64 `dynamodbav:"length,omitempty" json:"length,omitempty"`
}

// SwitchMods is how the owner modded a switch. The stock fields on Switch
// keep describing it as bought. Its zero value is an unmodded switch.
type SwitchMods struct {
	Film   SwitchFilm      `dynamodbav:"film" json:"film"`
	Stem   SwitchStemMod   `dynamodbav:"stem" json:"stem"`
	Spring SwitchSpringMod `dynamodbav:"spring" json:"spring"`
}

// IsZero reports whether m records no mods.
func (m SwitchMods) IsZero() bool {
	return m == SwitchMods{}
}

// SwitchFilm is the film added between a switch's housings. Thickness is
// in mm.
type SwitchFilm struct {
	Brand     *string  `dynamodbav:"brand,omitempty" json:"brand,omitempty"`
	Material  *string  `dynamodbav:"material,omitempty" json:"material,omitempty"`
	Thickness *float64 `dynamodbav:"thickness,omitempty" json:"thickness,omitempty"`
}

// SwitchStemMod is a modded stem. A nil Name is the stock stem.
type SwitchStemMod struct {
	Name     *string `dynamodbav:"name,omitempty" json:"name,omitempty"`
	Material *string `dynamodbav:"material,omitempty" json:"material,omitempty"`
	Lube     *string `dynamodbav:"lube,omitempty" json:"lube,omitempty"`
}

// SwitchSpringMod is a modded spring. A nil Name is the stock spring.
// Length is in mm, Actuation and BottomOut in grams.
type SwitchSpringMod struct {
	Name      *string  `dynamodbav:"name,omitempty" json:"name,omitempty"`
	Material  *string  `dynamodbav:"material,omitempty" json:"material,omitempty"`
	Length    *float64 `dynamodbav:"length,omitempty" json:"length,omitempty"`
	Actuation *float64 `dynamodbav:"actuation,omitempty" json:"actuation,omitempty"`
	BottomOut *float64 `dynamodbav:"bottom_out,omitempty" json:"bottom_out,omitempty"`
	Lube      *string  `dynamodbav:"lube,omitempty" json:"lube,omitempty"`
}

// Switch is a mechanical keyboard switch. UserID is the DynamoDB partition
// key and ID the sort key.
type Switch struct {
	UserID       string          `dynamodbav:"user_id" json:"-"`
	ID           string          `dynamodbav:"id" json:"id"`
	Brand        string          `dynamodbav:"brand" json:"brand"`
	Manufacturer *string         `dynamodbav:"manufacturer,omitempty" json:"manufacturer,omitempty"`
	Name         string          `dynamodbav:"name" json:"name"`
	Type         string          `dynamodbav:"type" json:"type"`
	Pins         *int            `dynamodbav:"pins,omitempty" json:"pins,omitempty"`
	FactoryLubed *bool           `dynamodbav:"factory_lubed,omitempty" json:"factory_lubed,omitempty"`
	Material     SwitchMaterial  `dynamodbav:"material" json:"material"`
	Force        SwitchForce     `dynamodbav:"force" json:"force"`
	Spring       SwitchSpring    `dynamodbav:"spring" json:"spring"`
	Mods         SwitchMods      `dynamodbav:"mods" json:"mods"`
	Purchases    BulkPurchases   `dynamodbav:"purchases,omitempty" json:"purchases,omitempty"`
	Notes        *string         `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility   Visibility      `dynamodbav:"visibility" json:"visibility"`
	ImagePath    *SwitchImageKey `dynamodbav:"image_path,omitempty" json:"-"`

	// ImageStatus is empty on images stored before moderation; read it
	// through [ImageStatus.Effective].
	ImageStatus          ImageStatus `dynamodbav:"image_status,omitempty" json:"-"`
	ImageRejectionReason *string     `dynamodbav:"image_rejection_reason,omitempty" json:"-"`
}

// SwitchRepository provides access to switches. List and Get take the
// owner explicitly; the writes act on the caller from ctx.
type SwitchRepository interface {
	// List returns up to limit of ownerID's switches whose Visibility is in
	// visibilities, ordered by ID. nextCursor is empty after the last page,
	// which can be short or empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, limit int, cursor string) (switches []Switch, nextCursor string, err error)

	// Get ignores visibility. It returns ErrNotFound if the switch doesn't
	// exist.
	Get(ctx context.Context, ownerID, id string) (*Switch, error)

	// Create sets UserID from ctx; sw.ID must already be set. It returns
	// ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, sw Switch) (*Switch, error)

	// Update returns ErrNotFound if the caller has no switch with sw.ID.
	Update(ctx context.Context, sw Switch) (*Switch, error)

	// Delete is idempotent. Delete the image object first: its key is on
	// the item.
	Delete(ctx context.Context, id string) error

	// Split creates copied and applies changes to switch id's purchases,
	// atomically. Only the purchases named in changes are written, so
	// concurrent changes to the others survive. It returns
	// ErrMutationConflict if the purchase count or a changed purchase's
	// quantity differs from what changes read, or the switch is gone, and
	// ErrAlreadyExists on a copy ID collision.
	Split(ctx context.Context, id string, copied Switch, changes SplitChanges) error

	// DeleteAll removes every switch the caller owns. Delete their image
	// objects first. Idempotent.
	DeleteAll(ctx context.Context) error

	// SetImagePath also sets ImageStatus to pending. It returns ErrNotFound
	// if id doesn't exist.
	SetImagePath(ctx context.Context, id string, key SwitchImageKey) error

	// ClearImagePath also clears the moderation status, and returns the
	// cleared key, or nil if none was set. It returns ErrNotFound if id
	// doesn't exist.
	ClearImagePath(ctx context.Context, id string) (*SwitchImageKey, error)

	// SetImageStatus sets the image's status to `to` and its rejection
	// reason to reason (cleared when nil), only while ImagePath is forPath
	// and the status is from (a missing status counts as approved). It
	// returns ok=false, not an error, if that condition fails or the item
	// doesn't exist.
	SetImageStatus(ctx context.Context, ownerID, id string, forPath SwitchImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// SplitChanges is what a split does to the original switch's purchases.
// Count is how many purchases it had when the split read it.
type SplitChanges struct {
	Count     int
	Purchases []PurchaseSplit
}

// PurchaseSplit is one purchase a split took from. Quantity is its
// quantity when read; Rest is what's left of it, or nil if all of it was
// taken.
type PurchaseSplit struct {
	Index    int
	Quantity int
	Rest     *BulkPurchase
}

// SwitchImageKey is a switch image's object key in a [SwitchImageStore].
type SwitchImageKey string

// NewSwitchImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. Each upload gets its own key because upload URLs are
// single-use. It returns ErrNoUserID if ctx has no user.
func NewSwitchImageKey(ctx context.Context, switchID, uploadID string) (SwitchImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return SwitchImageKey(fmt.Sprintf("switches/%s/%s/image/%s", ownerID, switchID, uploadID)), nil
}

// SwitchImageStore holds switch image objects.
type SwitchImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key SwitchImageKey, public bool) (url string, err error)

	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key SwitchImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key SwitchImageKey) error

	Copy(ctx context.Context, from, to SwitchImageKey) error
}
