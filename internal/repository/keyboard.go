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

// sortedBySeq orders by seq, then id, so entries stored before they had a
// seq (all 0) keep a stable order.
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

// KeyboardImageEntry is one value in [Keyboard.Images]. Seq orders images by
// when they were added.
type KeyboardImageEntry struct {
	Path KeyboardImageKey `dynamodbav:"path" json:"-"`
	Seq  int              `dynamodbav:"seq" json:"-"`

	// Status is empty on images stored before moderation; read it through
	// [ImageStatus.Effective]. RejectionReason is set only when rejected.
	Status          ImageStatus `dynamodbav:"status,omitempty" json:"-"`
	RejectionReason *string     `dynamodbav:"rejection_reason,omitempty" json:"-"`
}

// KeyboardImage is an image id paired with its stored entry.
type KeyboardImage struct {
	ImageID string
	Path    KeyboardImageKey
	Seq     int

	// Status is the entry's effective status, never empty.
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

// Keyboard is a mechanical keyboard in a user's collection. Purchase.Price
// is the base price, excluding plates and PCBs that carry their own
// purchase.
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

// TotalCost sums the base price and every plate's and PCB's price, skipping
// unknown ones, or returns nil if none is known. Rounded to cents, like
// [KeycapSet.TotalCost].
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
	// List returns up to limit keyboards owned by ownerID whose Visibility
	// is in visibilities, ordered by ID. cursor, if non-empty, resumes from
	// a previous call's returned cursor; the returned cursor is empty when
	// there are no more pages. Only the last page has fewer than limit,
	// and it can be empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, limit int, cursor string) (keyboards []Keyboard, nextCursor string, err error)

	// Get returns the keyboard owned by ownerID with the given id, or
	// ErrNotFound if it doesn't exist, whatever its visibility.
	Get(ctx context.Context, ownerID, id string) (*Keyboard, error)

	// Create stores kb (UserID is set from ctx, kb.ID must already be set).
	// Returns ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, kb Keyboard) (*Keyboard, error)

	// Update replaces the caller's keyboard (UserID is set from ctx, kb.ID
	// must already be set to the keyboard being updated). Plates, PCBs and
	// Images are left untouched. Returns ErrNotFound if no keyboard with
	// that id exists for the caller.
	Update(ctx context.Context, kb Keyboard) (*Keyboard, error)

	// AddPlate adds plate (plate.ID must already be set) to keyboardID's
	// Plates with a server-assigned Seq that sorts it after every existing
	// plate; plate.Seq is ignored. Returns the stored plate, ErrNotFound if
	// the keyboard doesn't exist, or a wrapped duplicate-id error if
	// plate.ID is already in use (practically unreachable given a fresh
	// UUID).
	AddPlate(ctx context.Context, keyboardID string, plate KeyboardPlate) (*KeyboardPlate, error)

	// UpdatePlate replaces the plate matching plate.ID, keeping its Seq.
	// Returns ErrNotFound if keyboardID or the plate doesn't exist.
	UpdatePlate(ctx context.Context, keyboardID string, plate KeyboardPlate) (*KeyboardPlate, error)

	// DeletePlate removes plateID from keyboardID's Plates. Idempotent: a
	// plateID not present is not an error. Returns ErrNotFound if
	// keyboardID doesn't exist for the owner.
	DeletePlate(ctx context.Context, keyboardID, plateID string) error

	// AddPCB is AddPlate for PCBs.
	AddPCB(ctx context.Context, keyboardID string, pcb KeyboardPCB) (*KeyboardPCB, error)

	// UpdatePCB is UpdatePlate for PCBs.
	UpdatePCB(ctx context.Context, keyboardID string, pcb KeyboardPCB) (*KeyboardPCB, error)

	// DeletePCB is DeletePlate for PCBs.
	DeletePCB(ctx context.Context, keyboardID, pcbID string) error

	// Delete removes the caller's keyboard with the given id. Delete its image
	// objects first: their keys are on the item. Idempotent.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every keyboard the caller owns. Delete their image
	// objects first. Idempotent.
	DeleteAll(ctx context.Context) error

	// AddImage adds image (image.ImageID must be set) to the keyboard's Images
	// map with a server-assigned Seq that sorts it after every existing image,
	// with Status pending; image.Seq and image.Status are ignored. Returns
	// ErrNotFound if the keyboard doesn't exist, ErrImageLimitReached if it
	// already has MaxImagesPerItem images, or a wrapped duplicate-id error
	// if image.ImageID is already present.
	AddImage(ctx context.Context, keyboardID string, image KeyboardImage) error

	// DeleteImage removes imageID from keyboardID's Images map and returns
	// the key that was cleared, or nil if it wasn't there. Idempotent: an
	// imageID not present is not an error. Returns ErrNotFound if keyboardID
	// doesn't exist for the owner.
	DeleteImage(ctx context.Context, keyboardID, imageID string) (*KeyboardImageKey, error)

	// SetImageStatus sets the matching image's moderation status to `to` and
	// its rejection reason to reason (cleared when nil), conditioned on Path
	// still equalling forPath and the status still being from (a missing
	// status counts as approved).
	// Returns ok=false (not an error) if that condition fails or the item
	// doesn't exist.
	SetImageStatus(ctx context.Context, ownerID, keyboardID, imageID string, forPath KeyboardImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// KeyboardImageKey is the object key an image is stored under in a
// KeyboardImageStore.
type KeyboardImageKey string

// NewKeyboardImageKey builds the deterministic object key for imageID's
// image within keyboardID. ownerID comes from ctx, not a parameter, so a
// caller can't build a key addressing anyone else's prefix.
func NewKeyboardImageKey(ctx context.Context, keyboardID, imageID string) (KeyboardImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return KeyboardImageKey(fmt.Sprintf("keyboards/%s/%s/images/%s", ownerID, keyboardID, imageID)), nil
}

// KeyboardImageStore holds keyboard image objects.
type KeyboardImageStore interface {
	// SignGet returns a signed GET URL for key on the images distribution.
	SignGet(ctx context.Context, key KeyboardImageKey) (url string, err error)

	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key KeyboardImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key KeyboardImageKey) error
}
