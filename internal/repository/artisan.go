package repository

import (
	"context"
	"fmt"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// ArtisanPurchase is where/how much an artisan was bought, plus its order
// lifecycle.
type ArtisanPurchase struct {
	Vendor                *string  `dynamodbav:"vendor,omitempty" json:"vendor,omitempty"`
	Price                 *float64 `dynamodbav:"price,omitempty" json:"price,omitempty"`
	OrderDate             *string  `dynamodbav:"order_date,omitempty" json:"order_date,omitempty"`
	DeliveryDate          *string  `dynamodbav:"delivery_date,omitempty" json:"delivery_date,omitempty"`
	EstimatedDeliveryDate *string  `dynamodbav:"estimated_delivery_date,omitempty" json:"estimated_delivery_date,omitempty"`
	OrderStatus           *string  `dynamodbav:"order_status,omitempty" json:"order_status,omitempty"`
}

// Artisan is an artisan keycap in a user's collection, or shared with the
// caller. UserID is the DynamoDB partition key (the owner's IdP-issued user
// ID); ID is the sort key. Only Maker, Name, and Visibility are required,
// per api/openapi.yaml's ArtisanInput schema.
//
// KeycapSetID names one of the owner's keycap sets. Deleting that set
// leaves it in place, so reads must treat a dangling reference as absent.
type Artisan struct {
	UserID      string           `dynamodbav:"user_id" json:"-"`
	ID          string           `dynamodbav:"id" json:"id"`
	Maker       string           `dynamodbav:"maker" json:"maker"`
	Name        string           `dynamodbav:"name" json:"name"`
	Colorway    *string          `dynamodbav:"colorway,omitempty" json:"colorway,omitempty"`
	Size        *string          `dynamodbav:"size,omitempty" json:"size,omitempty"`
	Profile     *string          `dynamodbav:"profile,omitempty" json:"profile,omitempty"`
	Row         *string          `dynamodbav:"row,omitempty" json:"row,omitempty"`
	Material    *string          `dynamodbav:"material,omitempty" json:"material,omitempty"`
	KeycapSetID *string          `dynamodbav:"keycap_set_id,omitempty" json:"keycap_set_id,omitempty"`
	Purchase    ArtisanPurchase  `dynamodbav:"purchase" json:"purchase"`
	Notes       *string          `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility  Visibility       `dynamodbav:"visibility" json:"visibility"`
	ImagePath   *ArtisanImageKey `dynamodbav:"image_path,omitempty" json:"-"`
	// ImageStatus is ImagePath's moderation status.
	// ImageRejectionReason is set only when rejected.
	ImageStatus          ImageStatus `dynamodbav:"image_status,omitempty" json:"-"`
	ImageRejectionReason *string     `dynamodbav:"image_rejection_reason,omitempty" json:"-"`
}

// ArtisanRepository provides access to artisans. List and Get take the
// owner explicitly; the writes act on the caller from ctx.
type ArtisanRepository interface {
	// List returns up to limit artisans owned by ownerID whose Visibility
	// is in visibilities, ordered by ID. If keycapSetID is non-empty, only
	// artisans whose KeycapSetID equals it are returned. cursor, if
	// non-empty, resumes from a previous call's returned cursor; one issued
	// under a different keycapSetID is ErrInvalidCursor. The returned cursor
	// is empty when there are no more pages. Only the last page has fewer
	// than limit, and it can be empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, keycapSetID string, limit int, cursor string) (artisans []Artisan, nextCursor string, err error)

	// Get returns the artisan owned by ownerID with the given id, or
	// ErrNotFound if it doesn't exist, whatever its visibility.
	Get(ctx context.Context, ownerID, id string) (*Artisan, error)

	// Create stores a (UserID is set from ctx, a.ID must already be set).
	// Returns ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, a Artisan) (*Artisan, error)

	// Update replaces the caller's artisan's body fields, keeping its
	// image. Returns ErrNotFound if no artisan with a.ID exists for the
	// caller.
	Update(ctx context.Context, a Artisan) (*Artisan, error)

	// Delete removes the caller's artisan with the given id. Callers clean
	// up its image first. Idempotent.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every artisan the caller owns. Callers clean up
	// images themselves. Idempotent.
	DeleteAll(ctx context.Context) error

	// SetImagePath sets the caller's artisan's ImagePath, with ImageStatus
	// pending. Returns ErrNotFound if id doesn't exist.
	SetImagePath(ctx context.Context, id string, key ArtisanImageKey) error

	// ClearImagePath clears the caller's artisan's ImagePath and its
	// moderation status, returning the cleared key, or nil if none was
	// set. Returns ErrNotFound if id doesn't exist.
	ClearImagePath(ctx context.Context, id string) (*ArtisanImageKey, error)

	// SetImageStatus sets the artisan's image's moderation status to `to`
	// and its rejection reason to reason (cleared when nil), conditioned on
	// ImagePath still equalling forPath and the status still being from.
	// Returns ok=false (not an error) if that condition fails or the item
	// doesn't exist.
	SetImageStatus(ctx context.Context, ownerID, id string, forPath ArtisanImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// ArtisanImageKey is the object key an artisan's image is stored under in
// an ArtisanImageStore.
type ArtisanImageKey string

// NewArtisanImageKey builds the object key for one upload of artisanID's
// image, with ownerID from ctx so a caller can't address anyone else's
// prefix. Each upload gets its own key because upload URLs are single-use.
func NewArtisanImageKey(ctx context.Context, artisanID, uploadID string) (ArtisanImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}
	return ArtisanImageKey(fmt.Sprintf("artisans/%s/%s/image/%s", ownerID, artisanID, uploadID)), nil
}

// ArtisanImageStore stores an artisan's image object in a private object
// store, addressed by ArtisanImageKey.
type ArtisanImageStore interface {
	// SignGet returns a signed GET URL for key on the images distribution.
	SignGet(ctx context.Context, key ArtisanImageKey) (url string, err error)
	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key ArtisanImageKey, contentType string, size int64) (url string, err error)
	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key ArtisanImageKey) error
}
