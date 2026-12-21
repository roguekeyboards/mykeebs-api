package repository

import (
	"context"
	"fmt"
	"math"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// KeycapKitPurchase is one kit's purchase. A set has no purchase of its
// own.
type KeycapKitPurchase struct {
	Vendor                *string  `dynamodbav:"vendor,omitempty" json:"vendor,omitempty"`
	Price                 *float64 `dynamodbav:"price,omitempty" json:"price,omitempty"`
	OrderDate             *string  `dynamodbav:"order_date,omitempty" json:"order_date,omitempty"`
	DeliveryDate          *string  `dynamodbav:"delivery_date,omitempty" json:"delivery_date,omitempty"`
	EstimatedDeliveryDate *string  `dynamodbav:"estimated_delivery_date,omitempty" json:"estimated_delivery_date,omitempty"`
	OrderStatus           *string  `dynamodbav:"order_status,omitempty" json:"order_status,omitempty"`
}

// KeycapKit is one purchase within a KeycapSet (e.g. "Base", "Extension").
// KitID is unique within its set, not globally.
type KeycapKit struct {
	KitID     string             `dynamodbav:"kit_id" json:"kit_id"`
	Name      string             `dynamodbav:"name" json:"name"`
	ImagePath *KeycapKitImageKey `dynamodbav:"image_path,omitempty" json:"-"`
	Purchase  KeycapKitPurchase  `dynamodbav:"purchase" json:"purchase"`
	Seq       int                `dynamodbav:"seq" json:"-"`

	// ImageStatus is empty on images stored before moderation; read it
	// through [ImageStatus.Effective].
	ImageStatus          ImageStatus `dynamodbav:"image_status,omitempty" json:"-"`
	ImageRejectionReason *string     `dynamodbav:"image_rejection_reason,omitempty" json:"-"`
}

// KeycapSet is a keycap set. UserID is the DynamoDB partition key and ID the
// sort key.
type KeycapSet struct {
	UserID       string     `dynamodbav:"user_id" json:"-"`
	ID           string     `dynamodbav:"id" json:"id"`
	Brand        string     `dynamodbav:"brand" json:"brand"`
	Name         string     `dynamodbav:"name" json:"name"`
	Profile      *string    `dynamodbav:"profile,omitempty" json:"profile,omitempty"`
	Material     *string    `dynamodbav:"material,omitempty" json:"material,omitempty"`
	LegendMethod *string    `dynamodbav:"legend_method,omitempty" json:"legend_method,omitempty"`
	Notes        *string    `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility   Visibility `dynamodbav:"visibility" json:"visibility"`
	// Kits is keyed by KitID so one kit can be updated without rewriting
	// the item.
	Kits map[string]KeycapKit `dynamodbav:"kits,omitempty" json:"kits,omitempty"`
	// PrimaryKitID names the kit whose image represents the set. Reads
	// treat a dangling reference as absent.
	PrimaryKitID *string `dynamodbav:"primary_kit_id,omitempty" json:"primary_kit_id,omitempty"`
}

// SortedKits flattens a Kits map into a slice ordered by Seq, then KitID.
func SortedKits(kits map[string]KeycapKit) []KeycapKit {
	return sortedBySeq(kits, func(k KeycapKit) (int, string) { return k.Seq, k.KitID })
}

// orderStatusProgression ranks order statuses by progress, since the
// lookup catalog's order doesn't encode it.
var orderStatusProgression = map[string]int{
	"Planned":   0,
	"Ordered":   1,
	"Shipped":   2,
	"Delivered": 3,
}

// AggregateOrderStatus returns the least-progressed order status across
// kits, so a set isn't Delivered while a kit is still Ordered. Cancelled
// kits are ignored unless every kit is Cancelled, which makes the set
// Cancelled. It returns nil if no kit has a status, or if any status is
// unrecognized.
func AggregateOrderStatus(kits map[string]KeycapKit) *string {
	statuses := make([]*string, 0, len(kits))
	for _, k := range kits {
		statuses = append(statuses, k.Purchase.OrderStatus)
	}
	return leastProgressedOrderStatus(statuses)
}

func leastProgressedOrderStatus(statuses []*string) *string {
	var least string
	haveLeast := false
	sawCancelled := false

	for _, s := range statuses {
		if s == nil {
			continue
		}
		status := *s

		if status == "Cancelled" {
			sawCancelled = true
			continue
		}

		rank, ok := orderStatusProgression[status]
		if !ok {
			return nil
		}

		if !haveLeast || rank < orderStatusProgression[least] {
			least = status
			haveLeast = true
		}
	}

	if haveLeast {
		return &least
	}

	if sawCancelled {
		cancelled := "Cancelled"
		return &cancelled
	}

	return nil
}

// TotalCost sums the kits' known prices, rounded to cents so map iteration
// order can't change the result, or returns nil if none is known.
func (s KeycapSet) TotalCost() *float64 {
	var total float64
	priced := false
	for _, k := range s.Kits {
		if k.Purchase.Price == nil {
			continue
		}
		total += *k.Purchase.Price
		priced = true
	}
	if !priced {
		return nil
	}

	total = math.Round(total*100) / 100
	return &total
}

// KeycapSetRepository provides access to keycap sets.
type KeycapSetRepository interface {
	// List returns up to limit of ownerID's keycap sets whose Visibility is
	// in visibilities, ordered by ID. nextCursor is empty after the last
	// page, which can be short or empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, limit int, cursor string) (sets []KeycapSet, nextCursor string, err error)

	// Get ignores visibility. It returns ErrNotFound if the set doesn't
	// exist.
	Get(ctx context.Context, ownerID, id string) (*KeycapSet, error)

	// Create sets UserID from ctx; ks.ID must already be set. It returns
	// ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, ks KeycapSet) (*KeycapSet, error)

	// Update leaves Kits and PrimaryKitID untouched. It returns ErrNotFound
	// if the caller has no keycap set with ks.ID.
	Update(ctx context.Context, ks KeycapSet) (*KeycapSet, error)

	// Delete is idempotent. Delete the kits' image objects first: their
	// keys are on the item.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every keycap set the caller owns. Delete their image
	// objects first. Idempotent.
	DeleteAll(ctx context.Context) error

	// AddKit adds kit after every existing one and returns it as stored;
	// kit.KitID must already be set and kit.Seq is ignored. primary true
	// makes the new kit primary atomically with the add; nil leaves
	// PrimaryKitID untouched. It returns ErrNotFound if the set doesn't
	// exist, or a wrapped error if kit.KitID is already in use.
	AddKit(ctx context.Context, setID string, kit KeycapKit, primary *bool) (*KeycapKit, error)

	// UpdateKit returns ErrNotFound if setID or the kit doesn't exist.
	// primary nil leaves PrimaryKitID untouched, true makes this kit
	// primary, and false clears it if this kit is primary. That change isn't
	// atomic with the rest and never fails the call, since reads treat a
	// dangling PrimaryKitID as absent.
	UpdateKit(ctx context.Context, setID string, kit KeycapKit, primary *bool) (*KeycapKit, error)

	// DeleteKit also clears PrimaryKitID if it named the kit, with
	// UpdateKit's primary=false caveats, and is idempotent for a missing
	// kitID. Delete the kit's image object first: its key is on the kit. It
	// returns ErrNotFound if setID doesn't exist.
	DeleteKit(ctx context.Context, setID, kitID string) error

	// SetKitImagePath also sets ImageStatus to pending. It returns
	// ErrNotFound if setID or the kit doesn't exist.
	SetKitImagePath(ctx context.Context, setID, kitID string, key KeycapKitImageKey) error

	// ClearKitImagePath also clears the moderation status, and returns the
	// cleared key, or nil if none was set. It returns ErrNotFound if setID
	// or the kit doesn't exist.
	ClearKitImagePath(ctx context.Context, setID, kitID string) (*KeycapKitImageKey, error)

	// SetKitImageStatus sets the kit image's status to `to` and its
	// rejection reason to reason (cleared when nil), only while ImagePath is
	// forPath and the status is from (a missing status counts as approved).
	// It returns ok=false, not an error, if that condition fails or the item
	// doesn't exist.
	SetKitImageStatus(ctx context.Context, ownerID, setID, kitID string, forPath KeycapKitImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// KeycapKitImageKey is a kit image's object key in a [KeycapKitImageStore].
type KeycapKitImageKey string

// NewKeycapKitImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. Each upload gets its own key because upload URLs are
// single-use. It returns ErrNoUserID if ctx has no user.
func NewKeycapKitImageKey(ctx context.Context, setID, kitID, uploadID string) (KeycapKitImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return KeycapKitImageKey(fmt.Sprintf("keycap-sets/%s/%s/kits/%s/image/%s", ownerID, setID, kitID, uploadID)), nil
}

// KeycapKitImageStore holds keycap kit image objects.
type KeycapKitImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key KeycapKitImageKey, public bool) (url string, err error)

	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key KeycapKitImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key KeycapKitImageKey) error
}
