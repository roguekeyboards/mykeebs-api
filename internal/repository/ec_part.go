package repository

import (
	"context"
	"fmt"
	"slices"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// ECPartType is which electro-capacitive building block an ECPart is. It
// decides which of ECPart's per-type sub-objects may be set.
type ECPartType string

// The EC part types.
const (
	ECPartTypeDomes    ECPartType = "domes"
	ECPartTypeSliders  ECPartType = "sliders"
	ECPartTypeHousings ECPartType = "housings"
	ECPartTypeSprings  ECPartType = "springs"
	ECPartTypeRings    ECPartType = "rings"
)

// ECPartTypes lists every ECPartType, in display order.
var ECPartTypes = []ECPartType{ECPartTypeDomes, ECPartTypeSliders, ECPartTypeHousings, ECPartTypeSprings, ECPartTypeRings}

// Valid reports whether t is one of ECPartTypes.
func (t ECPartType) Valid() bool {
	return slices.Contains(ECPartTypes, t)
}

// ECPartSize is the key size a slider or housing fits.
type ECPartSize string

// The EC part sizes.
const (
	ECPartSize1U ECPartSize = "1U"
	ECPartSize2U ECPartSize = "2U"
)

// ECPartSizes lists every ECPartSize.
var ECPartSizes = []ECPartSize{ECPartSize1U, ECPartSize2U}

// Valid reports whether s is one of ECPartSizes.
func (s ECPartSize) Valid() bool {
	return slices.Contains(ECPartSizes, s)
}

// ECSliderStem is the keycap mount a slider takes: MX's cross stem, or the
// round stem OEM (Topre-style) keycaps fit.
type ECSliderStem string

// The slider stems.
const (
	ECSliderStemMX  ECSliderStem = "MX"
	ECSliderStemOEM ECSliderStem = "OEM"
)

// ECSliderStems lists every ECSliderStem.
var ECSliderStems = []ECSliderStem{ECSliderStemMX, ECSliderStemOEM}

// Valid reports whether s is one of ECSliderStems.
func (s ECSliderStem) Valid() bool {
	return slices.Contains(ECSliderStems, s)
}

// ECDomes is the domes-specific detail of an ECPart. Weight is in grams.
type ECDomes struct {
	Weight   *float64 `dynamodbav:"weight,omitempty" json:"weight,omitempty"`
	Material *string  `dynamodbav:"material,omitempty" json:"material,omitempty"`
	Color    *string  `dynamodbav:"color,omitempty" json:"color,omitempty"`
}

// ECSliders is the sliders-specific detail of an ECPart.
type ECSliders struct {
	Size     *ECPartSize   `dynamodbav:"size,omitempty" json:"size,omitempty"`
	Stem     *ECSliderStem `dynamodbav:"stem,omitempty" json:"stem,omitempty"`
	Material *string       `dynamodbav:"material,omitempty" json:"material,omitempty"`
}

// ECHousings is the housings-specific detail of an ECPart.
type ECHousings struct {
	Size     *ECPartSize `dynamodbav:"size,omitempty" json:"size,omitempty"`
	Material *string     `dynamodbav:"material,omitempty" json:"material,omitempty"`
}

// ECSprings is the springs-specific detail of an ECPart.
type ECSprings struct {
	Material *string `dynamodbav:"material,omitempty" json:"material,omitempty"`
}

// ECRings is the silencing-rings-specific detail of an ECPart. Thickness is
// in millimetres.
type ECRings struct {
	Material  *string  `dynamodbav:"material,omitempty" json:"material,omitempty"`
	Thickness *float64 `dynamodbav:"thickness,omitempty" json:"thickness,omitempty"`
}

// ECPart is one electro-capacitive building block. UserID is the DynamoDB
// partition key and ID the sort key. At most the sub-object matching
// PartType is set, as checked by
// [github.com/roguekeyboards/mykeebs-api/internal/ecpartvalidate.Validate].
type ECPart struct {
	UserID               string          `dynamodbav:"user_id" json:"-"`
	ID                   string          `dynamodbav:"id" json:"id"`
	Brand                string          `dynamodbav:"brand" json:"brand"`
	Name                 string          `dynamodbav:"name" json:"name"`
	PartType             ECPartType      `dynamodbav:"part_type" json:"part_type"`
	Domes                *ECDomes        `dynamodbav:"domes,omitempty" json:"domes,omitempty"`
	Sliders              *ECSliders      `dynamodbav:"sliders,omitempty" json:"sliders,omitempty"`
	Housings             *ECHousings     `dynamodbav:"housings,omitempty" json:"housings,omitempty"`
	Springs              *ECSprings      `dynamodbav:"springs,omitempty" json:"springs,omitempty"`
	Rings                *ECRings        `dynamodbav:"rings,omitempty" json:"rings,omitempty"`
	Purchases            BulkPurchases   `dynamodbav:"purchases,omitempty" json:"purchases,omitempty"`
	Notes                *string         `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility           Visibility      `dynamodbav:"visibility" json:"visibility"`
	ImagePath            *ECPartImageKey `dynamodbav:"image_path,omitempty" json:"-"`
	ImageStatus          ImageStatus     `dynamodbav:"image_status,omitempty" json:"-"`
	ImageRejectionReason *string         `dynamodbav:"image_rejection_reason,omitempty" json:"-"`
}

// ECPartRepository provides access to EC parts. List and Get take the
// owner explicitly; the writes act on the caller from ctx.
type ECPartRepository interface {
	// List returns up to limit of ownerID's EC parts whose Visibility is in
	// visibilities, ordered by ID and, when partType is non-empty, filtered
	// to it. A cursor issued under a different partType is
	// ErrInvalidCursor. nextCursor is empty after the last page, which can
	// be short or empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, partType ECPartType, limit int, cursor string) (parts []ECPart, nextCursor string, err error)
	// Get ignores visibility. It returns ErrNotFound if the part doesn't
	// exist.
	Get(ctx context.Context, ownerID, id string) (*ECPart, error)
	// Create sets UserID from ctx; p.ID must already be set. It returns
	// ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, p ECPart) (*ECPart, error)
	// Update keeps the part's image. It returns ErrNotFound if the caller
	// has no part with p.ID.
	Update(ctx context.Context, p ECPart) (*ECPart, error)
	// Delete is idempotent. Delete the image object first: its key is on
	// the item.
	Delete(ctx context.Context, id string) error
	// DeleteAll removes every EC part the caller owns. Delete their image
	// objects first. Idempotent.
	DeleteAll(ctx context.Context) error
	// SetImagePath also sets ImageStatus to pending. It returns ErrNotFound
	// if id doesn't exist.
	SetImagePath(ctx context.Context, id string, key ECPartImageKey) error
	// ClearImagePath also clears the moderation status, and returns the
	// cleared key, or nil if none was set. It returns ErrNotFound if id
	// doesn't exist.
	ClearImagePath(ctx context.Context, id string) (*ECPartImageKey, error)
	// SetImageStatus sets the image's status to `to` and its rejection
	// reason to reason (cleared when nil), only while ImagePath is forPath
	// and the status is from. It returns ok=false, not an error, if that
	// condition fails or the item doesn't exist.
	SetImageStatus(ctx context.Context, ownerID, id string, forPath ECPartImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// ECPartImageKey is an EC part image's object key in an [ECPartImageStore].
type ECPartImageKey string

// NewECPartImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. Each upload gets its own key because upload URLs are
// single-use. It returns ErrNoUserID if ctx has no user.
func NewECPartImageKey(ctx context.Context, partID, uploadID string) (ECPartImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}
	return ECPartImageKey(fmt.Sprintf("ec-parts/%s/%s/image/%s", ownerID, partID, uploadID)), nil
}

// ECPartImageStore holds EC part image objects.
type ECPartImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key ECPartImageKey, public bool) (url string, err error)
	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key ECPartImageKey, contentType string, size int64) (url string, err error)
	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key ECPartImageKey) error
}
