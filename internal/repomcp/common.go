package repomcp

import (
	"context"
	"math"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ownerVisibility returns v for the item's owner and nil for anyone else.
func ownerVisibility(v repository.Visibility, isOwner bool) *string {
	if !isOwner {
		return nil
	}
	out := string(v)

	return &out
}

func anyVisible[T any](images map[string]T, statusOf func(T) repository.ImageStatus, isOwner bool) bool {
	for _, img := range images {
		if statusOf(img).VisibleTo(isOwner) {
			return true
		}
	}

	return false
}

type imageURLs[K any] interface {
	GetURL(ctx context.Context, key K, public bool) (string, error)
}

// imageURL gives an image of a public item its public copy's URL.
func imageURL[K any](ctx context.Context, urls imageURLs[K], path *K, status repository.ImageStatus, public bool) (*string, error) {
	if path == nil || !status.Downloadable() {
		return nil, nil //nolint:nilnil // no downloadable image is a valid, expected result
	}
	url, err := urls.GetURL(ctx, *path, public)
	if err != nil {
		return nil, err
	}

	return &url, nil
}

func imageStatusToMCP(hasImage bool, status repository.ImageStatus, reason *string, isOwner bool) (*string, *string) {
	if !isOwner || !hasImage {
		return nil, nil
	}
	out := string(status.Effective())

	return &out, reason
}

// convertPtr converts a pointer to one string type into a pointer to
// another, keeping nil.
func convertPtr[To, From ~string](v *From) *To {
	if v == nil {
		return nil
	}
	return new(To(*v))
}

// sumKnownCosts returns nil if every component is nil.
func sumKnownCosts(components ...*float64) *float64 {
	var total float64
	var haveAny bool
	for _, c := range components {
		if c == nil {
			continue
		}
		total += *c
		haveAny = true
	}

	if !haveAny {
		return nil //nolint:nilnil // no known-priced components is a valid, expected result
	}

	return &total
}

func roundCents(cost *float64) *float64 {
	if cost == nil {
		return nil
	}
	rounded := math.Round(*cost*100) / 100
	return &rounded
}

func findKit(kitID *string, kits map[string]repository.KeycapKit) *repository.KeycapKit {
	if kitID == nil {
		return nil
	}
	kit, ok := kits[*kitID]
	if !ok {
		return nil
	}
	return &kit
}
