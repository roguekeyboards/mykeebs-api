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

// Artisan is an artisan keycap. UserID is the DynamoDB partition key and ID
// the sort key. KeycapSetID names one of the owner's keycap sets; deleting
// that set leaves it in place, so reads treat a dangling reference as absent.
type Artisan struct {
	UserID               string           `dynamodbav:"user_id" json:"-"`
	ID                   string           `dynamodbav:"id" json:"id"`
	Maker                string           `dynamodbav:"maker" json:"maker"`
	Name                 string           `dynamodbav:"name" json:"name"`
	Colorway             *string          `dynamodbav:"colorway,omitempty" json:"colorway,omitempty"`
	Size                 *string          `dynamodbav:"size,omitempty" json:"size,omitempty"`
	Profile              *string          `dynamodbav:"profile,omitempty" json:"profile,omitempty"`
	Row                  *string          `dynamodbav:"row,omitempty" json:"row,omitempty"`
	Material             *string          `dynamodbav:"material,omitempty" json:"material,omitempty"`
	KeycapSetID          *string          `dynamodbav:"keycap_set_id,omitempty" json:"keycap_set_id,omitempty"`
	Purchase             ArtisanPurchase  `dynamodbav:"purchase" json:"purchase"`
	Notes                *string          `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility           Visibility       `dynamodbav:"visibility" json:"visibility"`
	ImagePath            *ArtisanImageKey `dynamodbav:"image_path,omitempty" json:"-"`
	ImageStatus          ImageStatus      `dynamodbav:"image_status,omitempty" json:"-"`
	ImageRejectionReason *string          `dynamodbav:"image_rejection_reason,omitempty" json:"-"`
}

// ArtisanRepository provides access to artisans. List and Get take the
// owner explicitly; the writes act on the caller from ctx.
type ArtisanRepository interface {
	// List returns up to limit of ownerID's artisans whose Visibility is in
	// visibilities, ordered by ID and, when keycapSetID is non-empty,
	// filtered to it. A cursor issued under a different keycapSetID is
	// ErrInvalidCursor. nextCursor is empty after the last page, which can
	// be short or empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, keycapSetID string, limit int, cursor string) (artisans []Artisan, nextCursor string, err error)

	// Get ignores visibility. It returns ErrNotFound if the artisan doesn't
	// exist.
	Get(ctx context.Context, ownerID, id string) (*Artisan, error)

	// Create sets UserID from ctx; a.ID must already be set. It returns
	// ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, a Artisan) (*Artisan, error)

	// Update keeps the artisan's image. It returns ErrNotFound if the caller
	// has no artisan with a.ID.
	Update(ctx context.Context, a Artisan) (*Artisan, error)

	// Delete is idempotent. Delete the image object first: its key is on
	// the item.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every artisan the caller owns. Delete their image
	// objects first. Idempotent.
	DeleteAll(ctx context.Context) error

	// SetImagePath also sets ImageStatus to pending. It returns ErrNotFound
	// if id doesn't exist.
	SetImagePath(ctx context.Context, id string, key ArtisanImageKey) error

	// ClearImagePath also clears the moderation status, and returns the
	// cleared key, or nil if none was set. It returns ErrNotFound if id
	// doesn't exist.
	ClearImagePath(ctx context.Context, id string) (*ArtisanImageKey, error)

	// SetImageStatus sets the image's status to `to` and its rejection
	// reason to reason (cleared when nil), only while ImagePath is forPath
	// and the status is from. It returns ok=false, not an error, if that
	// condition fails or the item doesn't exist.
	SetImageStatus(ctx context.Context, ownerID, id string, forPath ArtisanImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// ArtisanImageKey is an artisan image's object key in an [ArtisanImageStore].
type ArtisanImageKey string

// NewArtisanImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. Each upload gets its own key because upload URLs are
// single-use. It returns ErrNoUserID if ctx has no user.
func NewArtisanImageKey(ctx context.Context, artisanID, uploadID string) (ArtisanImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}
	return ArtisanImageKey(fmt.Sprintf("artisans/%s/%s/image/%s", ownerID, artisanID, uploadID)), nil
}

// ArtisanImageStore holds artisan image objects.
type ArtisanImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key ArtisanImageKey, public bool) (url string, err error)
	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key ArtisanImageKey, contentType string, size int64) (url string, err error)
	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key ArtisanImageKey) error
}
