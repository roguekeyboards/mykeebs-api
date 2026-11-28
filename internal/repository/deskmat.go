package repository

import (
	"context"
	"fmt"
	"sort"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// DeskmatPurchase is where/how much a deskmat was bought, plus its order
// lifecycle.
type DeskmatPurchase struct {
	Vendor                *string  `dynamodbav:"vendor,omitempty" json:"vendor,omitempty"`
	Price                 *float64 `dynamodbav:"price,omitempty" json:"price,omitempty"`
	OrderDate             *string  `dynamodbav:"order_date,omitempty" json:"order_date,omitempty"`
	DeliveryDate          *string  `dynamodbav:"delivery_date,omitempty" json:"delivery_date,omitempty"`
	EstimatedDeliveryDate *string  `dynamodbav:"estimated_delivery_date,omitempty" json:"estimated_delivery_date,omitempty"`
	OrderStatus           *string  `dynamodbav:"order_status,omitempty" json:"order_status,omitempty"`
}

// DeskmatImageEntry is one value in the Deskmat.Images map (keyed by image
// id). Seq orders images, as in [KeyboardImageEntry].
type DeskmatImageEntry struct {
	Path DeskmatImageKey `dynamodbav:"path" json:"-"`
	Seq  int             `dynamodbav:"seq" json:"-"`

	// Status is empty on images stored before moderation; read it through
	// ImageStatus.Effective. RejectionReason is set only when rejected.
	Status          ImageStatus `dynamodbav:"status,omitempty" json:"-"`
	RejectionReason *string     `dynamodbav:"rejection_reason,omitempty" json:"-"`
}

// DeskmatImage is an image id paired with its stored entry, the ordered
// element type the API/MCP layers work with.
type DeskmatImage struct {
	ImageID string
	Path    DeskmatImageKey
	Seq     int

	// Status is the entry's effective status, never empty.
	Status          ImageStatus
	RejectionReason *string
}

// SortedDeskmatImages flattens an Images map into a slice ordered by Seq
// (ascending), the order images were added in.
func SortedDeskmatImages(images map[string]DeskmatImageEntry) []DeskmatImage {
	out := make([]DeskmatImage, 0, len(images))
	for id, entry := range images {
		out = append(out, DeskmatImage{
			ImageID:         id,
			Path:            entry.Path,
			Seq:             entry.Seq,
			Status:          entry.Status.Effective(),
			RejectionReason: entry.RejectionReason,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// DeskmatImagesMap builds an Images map from an ordered slice, assigning Seq
// by position: the inverse of [SortedDeskmatImages].
func DeskmatImagesMap(images []DeskmatImage) map[string]DeskmatImageEntry {
	if len(images) == 0 {
		return nil
	}
	out := make(map[string]DeskmatImageEntry, len(images))
	for i, img := range images {
		out[img.ImageID] = DeskmatImageEntry{Path: img.Path, Seq: i}
	}
	return out
}

// Deskmat is a deskmat in a user's collection, or shared with the caller.
// UserID is the DynamoDB partition key (the owner's IdP-issued user ID); ID
// is the sort key. Only Brand, Name, and Visibility are required, per
// api/openapi.yaml's DeskmatInput schema; every other optional field is a
// pointer so nil ("not provided") round-trips distinctly from an explicit
// zero value.
//
// KeycapSetID names one of the owner's keycap sets. Deleting that set
// leaves it in place, so reads must treat a dangling reference as absent.
type Deskmat struct {
	UserID        string          `dynamodbav:"user_id" json:"-"`
	ID            string          `dynamodbav:"id" json:"id"`
	Brand         string          `dynamodbav:"brand" json:"brand"`
	Name          string          `dynamodbav:"name" json:"name"`
	WidthMM       *float64        `dynamodbav:"width_mm,omitempty" json:"width_mm,omitempty"`
	HeightMM      *float64        `dynamodbav:"height_mm,omitempty" json:"height_mm,omitempty"`
	ThicknessMM   *float64        `dynamodbav:"thickness_mm,omitempty" json:"thickness_mm,omitempty"`
	Material      *string         `dynamodbav:"material,omitempty" json:"material,omitempty"`
	StitchedEdges *bool           `dynamodbav:"stitched_edges,omitempty" json:"stitched_edges,omitempty"`
	KeycapSetID   *string         `dynamodbav:"keycap_set_id,omitempty" json:"keycap_set_id,omitempty"`
	Purchase      DeskmatPurchase `dynamodbav:"purchase" json:"purchase"`
	Notes         *string         `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility    Visibility      `dynamodbav:"visibility" json:"visibility"`
	// Images is keyed by image id; [SortedDeskmatImages] orders it.
	Images map[string]DeskmatImageEntry `dynamodbav:"images,omitempty" json:"-"`
}

// DeskmatRepository provides access to deskmats. List and Get take the
// owner explicitly; the writes act on the caller from ctx.
type DeskmatRepository interface {
	// List returns up to limit deskmats owned by ownerID whose Visibility
	// is in visibilities, ordered by ID. cursor, if non-empty, resumes from
	// a previous call's returned cursor; the returned cursor is empty when
	// there are no more pages. Only the last page has fewer than limit,
	// and it can be empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, limit int, cursor string) (deskmats []Deskmat, nextCursor string, err error)

	// Get returns the deskmat owned by ownerID with the given id, or
	// ErrNotFound if it doesn't exist, whatever its visibility.
	Get(ctx context.Context, ownerID, id string) (*Deskmat, error)

	// Create stores dm (UserID is set from ctx, dm.ID must already be set).
	// Returns ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, dm Deskmat) (*Deskmat, error)

	// Update replaces the caller's deskmat (UserID is set from ctx, dm.ID
	// must already be set to the deskmat being updated). Images are left
	// untouched. Returns ErrNotFound if no deskmat with that id exists for
	// the caller.
	Update(ctx context.Context, dm Deskmat) (*Deskmat, error)

	// Delete removes the caller's deskmat with the given id. Callers clean
	// up its images themselves, before calling Delete. Idempotent: a
	// nonexistent id is not an error.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every deskmat the caller owns. Callers clean up
	// images themselves, before calling DeleteAll. Idempotent.
	DeleteAll(ctx context.Context) error

	// AddImage adds image (image.ImageID must be set) to the deskmat's
	// Images map with a server-assigned Seq that sorts it after every
	// existing image, with Status pending; image.Seq and image.Status are
	// ignored. Returns ErrNotFound if the deskmat doesn't exist,
	// ErrImageLimitReached if it already has MaxImagesPerItem images, or a
	// wrapped duplicate-id error if image.ImageID is already present.
	AddImage(ctx context.Context, deskmatID string, image DeskmatImage) error

	// DeleteImage removes imageID from deskmatID's Images map and returns
	// the key that was cleared, or nil if it wasn't there. Idempotent: an
	// imageID not present is not an error. Returns ErrNotFound if deskmatID
	// doesn't exist for the owner.
	DeleteImage(ctx context.Context, deskmatID, imageID string) (*DeskmatImageKey, error)

	// SetImageStatus sets the matching image's moderation status to `to` and
	// its rejection reason to reason (cleared when nil), conditioned on Path
	// still equalling forPath and the status still being from (a missing
	// status counts as approved). Returns ok=false (not an error) if that
	// condition fails or the item doesn't exist.
	SetImageStatus(ctx context.Context, ownerID, deskmatID, imageID string, forPath DeskmatImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// DeskmatImageKey is the object key an image is stored under in a
// DeskmatImageStore.
type DeskmatImageKey string

// NewDeskmatImageKey builds the deterministic object key for imageID's
// image within deskmatID. ownerID comes from ctx, not a parameter, so a
// caller can't build a key addressing anyone else's prefix.
func NewDeskmatImageKey(ctx context.Context, deskmatID, imageID string) (DeskmatImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return DeskmatImageKey(fmt.Sprintf("deskmats/%s/%s/images/%s", ownerID, deskmatID, imageID)), nil
}

// DeskmatImageStore holds deskmat image objects.
type DeskmatImageStore interface {
	// SignGet returns a signed GET URL for key on the images distribution.
	SignGet(ctx context.Context, key DeskmatImageKey) (url string, err error)

	// PresignPut returns a short-lived presigned PUT URL for key, locked
	// to contentType and size via the Content-Type and Content-Length the
	// upload must match.
	// Single-use: the upload must also send If-None-Match: *, so once an
	// object exists at key the URL can't write it again.
	PresignPut(ctx context.Context, key DeskmatImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent: a nonexistent key is
	// not an error, matching S3's own DeleteObject semantics.
	Delete(ctx context.Context, key DeskmatImageKey) error
}
