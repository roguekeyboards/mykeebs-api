package repository

import (
	"context"
	"fmt"
	"math"
	"sort"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// KeyboardMaterialColor is a physical part described by material and color
// (top case, bottom case, or weight).
type KeyboardMaterialColor struct {
	Material *string `dynamodbav:"material,omitempty" json:"material,omitempty"`
	Color    *string `dynamodbav:"color,omitempty" json:"color,omitempty"`
}

// KeyboardDesign is a keyboard's physical case makeup.
type KeyboardDesign struct {
	TopCase    KeyboardMaterialColor `dynamodbav:"top_case" json:"top_case"`
	BottomCase KeyboardMaterialColor `dynamodbav:"bottom_case" json:"bottom_case"`
	Weight     KeyboardMaterialColor `dynamodbav:"weight" json:"weight"`
}

// KeyboardPlate is one of a keyboard's plates. A plate with no purchase
// came with the keyboard. Seq orders a keyboard's plates.
type KeyboardPlate struct {
	ID        string           `dynamodbav:"id" json:"id"`
	Material  string           `dynamodbav:"material" json:"material"`
	Color     *string          `dynamodbav:"color,omitempty" json:"color,omitempty"`
	Thickness *float64         `dynamodbav:"thickness,omitempty" json:"thickness,omitempty"`
	Purchase  KeyboardPurchase `dynamodbav:"purchase" json:"purchase"`
	Seq       int              `dynamodbav:"seq" json:"-"`
}

// KeyboardPCB is one of a keyboard's PCBs. A PCB with no purchase came
// with the keyboard. Seq orders a keyboard's PCBs.
type KeyboardPCB struct {
	ID           string           `dynamodbav:"id" json:"id"`
	Thickness    *float64         `dynamodbav:"thickness,omitempty" json:"thickness,omitempty"`
	Firmware     *string          `dynamodbav:"firmware,omitempty" json:"firmware,omitempty"`
	Assembly     *string          `dynamodbav:"assembly,omitempty" json:"assembly,omitempty"`
	Connectivity *string          `dynamodbav:"connectivity,omitempty" json:"connectivity,omitempty"`
	Purchase     KeyboardPurchase `dynamodbav:"purchase" json:"purchase"`
	Seq          int              `dynamodbav:"seq" json:"-"`
}

// SortedPlates flattens a Plates map into a slice ordered by Seq, then ID.
func SortedPlates(plates map[string]KeyboardPlate) []KeyboardPlate {
	return sortedBySeq(plates, func(p KeyboardPlate) (int, string) { return p.Seq, p.ID })
}

// SortedPCBs flattens a PCBs map into a slice ordered by Seq, then ID.
func SortedPCBs(pcbs map[string]KeyboardPCB) []KeyboardPCB {
	return sortedBySeq(pcbs, func(p KeyboardPCB) (int, string) { return p.Seq, p.ID })
}

// KeyboardPlatesMap builds a Plates map from an ordered slice, assigning
// Seq by position: the inverse of [SortedPlates].
func KeyboardPlatesMap(plates []KeyboardPlate) map[string]KeyboardPlate {
	if len(plates) == 0 {
		return nil
	}
	out := make(map[string]KeyboardPlate, len(plates))
	for i, p := range plates {
		p.Seq = i
		out[p.ID] = p
	}
	return out
}

// KeyboardPCBsMap is [KeyboardPlatesMap] for PCBs.
func KeyboardPCBsMap(pcbs []KeyboardPCB) map[string]KeyboardPCB {
	if len(pcbs) == 0 {
		return nil
	}
	out := make(map[string]KeyboardPCB, len(pcbs))
	for i, p := range pcbs {
		p.Seq = i
		out[p.ID] = p
	}
	return out
}

func sortedBySeq[T any](m map[string]T, key func(T) (int, string)) []T {
	out := make([]T, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		si, idi := key(out[i])
		sj, idj := key(out[j])
		if si != sj {
			return si < sj
		}
		return idi < idj
	})
	return out
}

// KeyboardPurchase is where/how much a keyboard was bought, plus its order
// lifecycle.
type KeyboardPurchase struct {
	Vendor                *string  `dynamodbav:"vendor,omitempty" json:"vendor,omitempty"`
	Price                 *float64 `dynamodbav:"price,omitempty" json:"price,omitempty"`
	OrderDate             *string  `dynamodbav:"order_date,omitempty" json:"order_date,omitempty"`
	DeliveryDate          *string  `dynamodbav:"delivery_date,omitempty" json:"delivery_date,omitempty"`
	EstimatedDeliveryDate *string  `dynamodbav:"estimated_delivery_date,omitempty" json:"estimated_delivery_date,omitempty"`
	OrderStatus           *string  `dynamodbav:"order_status,omitempty" json:"order_status,omitempty"`
}

// KeyboardImageEntry is one value in [Keyboard.Images]. Seq sets its place in the
// display order.
type KeyboardImageEntry struct {
	Path KeyboardImageKey `dynamodbav:"path" json:"-"`
	Seq  int              `dynamodbav:"seq" json:"-"`

	// Status is empty on images stored before moderation; read it through
	// [ImageStatus.Effective].
	Status          ImageStatus `dynamodbav:"status,omitempty" json:"-"`
	RejectionReason *string     `dynamodbav:"rejection_reason,omitempty" json:"-"`
}

// KeyboardImage is an image id paired with its stored entry.
type KeyboardImage struct {
	ImageID string
	Path    KeyboardImageKey
	Seq     int

	// Status is never empty.
	Status          ImageStatus
	RejectionReason *string
}

// SortedKeyboardImages flattens an Images map into a slice ordered by Seq.
func SortedKeyboardImages(images map[string]KeyboardImageEntry) []KeyboardImage {
	out := make([]KeyboardImage, 0, len(images))
	for id, entry := range images {
		out = append(out, KeyboardImage{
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

// KeyboardImagesMap builds an Images map from an ordered slice, assigning
// Seq by position: the inverse of [SortedKeyboardImages].
func KeyboardImagesMap(images []KeyboardImage) map[string]KeyboardImageEntry {
	if len(images) == 0 {
		return nil
	}
	out := make(map[string]KeyboardImageEntry, len(images))
	for i, img := range images {
		out[img.ImageID] = KeyboardImageEntry{Path: img.Path, Seq: i}
	}
	return out
}

// Keyboard is a mechanical keyboard. Purchase.Price is the base price,
// excluding plates and PCBs that carry their own purchase.
type Keyboard struct {
	UserID string         `dynamodbav:"user_id" json:"-"`
	ID     string         `dynamodbav:"id" json:"id"`
	Brand  string         `dynamodbav:"brand" json:"brand"`
	Name   string         `dynamodbav:"name" json:"name"`
	Size   *string        `dynamodbav:"size,omitempty" json:"size,omitempty"`
	Layout *string        `dynamodbav:"layout,omitempty" json:"layout,omitempty"`
	Design KeyboardDesign `dynamodbav:"design" json:"design"`
	// Plates and PCBs are keyed by part id; [SortedPlates] and [SortedPCBs]
	// order them.
	Plates     map[string]KeyboardPlate `dynamodbav:"plates,omitempty" json:"-"`
	PCBs       map[string]KeyboardPCB   `dynamodbav:"pcbs,omitempty" json:"-"`
	Purchase   KeyboardPurchase         `dynamodbav:"purchase" json:"purchase"`
	Notes      *string                  `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility Visibility               `dynamodbav:"visibility" json:"visibility"`
	// Images is keyed by image id; [SortedKeyboardImages] orders it.
	Images map[string]KeyboardImageEntry `dynamodbav:"images,omitempty" json:"-"`
}

// Plate returns the keyboard's plate with the given id, or nil if id is nil
// or the keyboard has no such plate.
func (kb Keyboard) Plate(id *string) *KeyboardPlate {
	if id == nil {
		return nil
	}
	p, ok := kb.Plates[*id]
	if !ok {
		return nil
	}
	return &p
}

// PCB returns the keyboard's PCB with the given id, or nil if id is nil or
// the keyboard has no such PCB.
func (kb Keyboard) PCB(id *string) *KeyboardPCB {
	if id == nil {
		return nil
	}
	p, ok := kb.PCBs[*id]
	if !ok {
		return nil
	}
	return &p
}

// Price is p's purchase price, or nil if p is nil.
func (p *KeyboardPlate) Price() *float64 {
	if p == nil {
		return nil
	}
	return p.Purchase.Price
}

// Price is p's purchase price, or nil if p is nil.
func (p *KeyboardPCB) Price() *float64 {
	if p == nil {
		return nil
	}
	return p.Purchase.Price
}

// TotalCost sums the base price and every plate's and PCB's known price,
// rounded to cents, or returns nil if none is known.
func (kb Keyboard) TotalCost() *float64 {
	prices := []*float64{kb.Purchase.Price}
	for _, p := range kb.Plates {
		prices = append(prices, p.Purchase.Price)
	}
	for _, p := range kb.PCBs {
		prices = append(prices, p.Purchase.Price)
	}

	var total float64
	priced := false
	for _, p := range prices {
		if p == nil {
			continue
		}
		total += *p
		priced = true
	}
	if !priced {
		return nil
	}

	total = math.Round(total*100) / 100
	return &total
}

// KeyboardRepository provides access to keyboards.
type KeyboardRepository interface {
	// List returns up to limit of ownerID's keyboards whose Visibility is
	// in visibilities, ordered by ID. nextCursor is empty after the last
	// page, which can be short or empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, limit int, cursor string) (keyboards []Keyboard, nextCursor string, err error)

	// Get ignores visibility. It returns ErrNotFound if the keyboard
	// doesn't exist.
	Get(ctx context.Context, ownerID, id string) (*Keyboard, error)

	// Create sets UserID from ctx; kb.ID must already be set. It returns
	// ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, kb Keyboard) (*Keyboard, error)

	// Update leaves Plates, PCBs and Images untouched. It returns
	// ErrNotFound if the caller has no keyboard with kb.ID.
	Update(ctx context.Context, kb Keyboard) (*Keyboard, error)

	// AddPlate adds plate after every existing one and returns it as
	// stored; plate.ID must already be set and plate.Seq is ignored. It
	// returns ErrNotFound if the keyboard doesn't exist, or a wrapped error
	// if plate.ID is already in use.
	AddPlate(ctx context.Context, keyboardID string, plate KeyboardPlate) (*KeyboardPlate, error)

	// UpdatePlate keeps the plate's Seq. It returns ErrNotFound if
	// keyboardID or the plate doesn't exist.
	UpdatePlate(ctx context.Context, keyboardID string, plate KeyboardPlate) (*KeyboardPlate, error)

	// DeletePlate is idempotent for a missing plateID. It returns
	// ErrNotFound if keyboardID doesn't exist.
	DeletePlate(ctx context.Context, keyboardID, plateID string) error

	// AddPCB is AddPlate for PCBs.
	AddPCB(ctx context.Context, keyboardID string, pcb KeyboardPCB) (*KeyboardPCB, error)

	// UpdatePCB is UpdatePlate for PCBs.
	UpdatePCB(ctx context.Context, keyboardID string, pcb KeyboardPCB) (*KeyboardPCB, error)

	// DeletePCB is DeletePlate for PCBs.
	DeletePCB(ctx context.Context, keyboardID, pcbID string) error

	// Delete is idempotent. Delete the image objects first: their keys are
	// on the item.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every keyboard the caller owns. Delete their image
	// objects first. Idempotent.
	DeleteAll(ctx context.Context) error

	// AddImage adds image after every existing one, with Status pending;
	// image.ImageID must be set, and image.Seq and image.Status are ignored.
	// It returns ErrNotFound if the keyboard doesn't exist,
	// ErrImageLimitReached if it already has [MaxImagesPerItem] images, or a
	// wrapped error if image.ImageID is already present.
	AddImage(ctx context.Context, keyboardID string, image KeyboardImage) error

	// DeleteImage returns the cleared key, or nil if imageID wasn't present.
	// It returns ErrNotFound if keyboardID doesn't exist.
	DeleteImage(ctx context.Context, keyboardID, imageID string) (*KeyboardImageKey, error)

	// ReorderImages puts the images in the order of imageIDs, which must
	// not be empty or hold duplicates. It returns ErrNotFound if keyboardID
	// doesn't exist, or ErrMutationConflict, changing nothing, if imageIDs
	// isn't exactly the keyboard's images.
	ReorderImages(ctx context.Context, keyboardID string, imageIDs []string) error

	// SetImageStatus sets the image's status to `to` and its rejection
	// reason to reason (cleared when nil), only while Path is forPath and
	// the status is from (a missing status counts as approved). It returns
	// ok=false, not an error, if that condition fails or the item doesn't
	// exist.
	SetImageStatus(ctx context.Context, ownerID, keyboardID, imageID string, forPath KeyboardImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// KeyboardImageKey is a keyboard image's object key in a
// [KeyboardImageStore].
type KeyboardImageKey string

// NewKeyboardImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. It returns ErrNoUserID if ctx has no user.
func NewKeyboardImageKey(ctx context.Context, keyboardID, imageID string) (KeyboardImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return KeyboardImageKey(fmt.Sprintf("keyboards/%s/%s/images/%s", ownerID, keyboardID, imageID)), nil
}

// KeyboardImageStore holds keyboard image objects.
type KeyboardImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key KeyboardImageKey, public bool) (url string, err error)

	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key KeyboardImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key KeyboardImageKey) error
}
