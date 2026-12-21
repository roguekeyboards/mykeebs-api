// Package imagepublish keeps the unsigned public copies of item images in
// step with each item's visibility and moderation. It never invalidates the
// images distribution.
package imagepublish

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Item is an item whose images are published together. For
// imagekey.KeycapKit, ID is the keycap set's id; for imagekey.Profile, it is
// empty.
type Item struct {
	Entity  imagekey.Entity
	OwnerID string
	ID      string
}

// ItemOf returns the Item ref belongs to.
func ItemOf(ref imagekey.Ref) Item {
	return Item{Entity: ref.Entity, OwnerID: ref.OwnerID, ID: ref.ItemID}
}

// Syncer syncs one item's public image copies.
type Syncer interface {
	Sync(ctx context.Context, item Item) error
}

// SyncOrLog runs s.Sync on item and logs an error instead of returning it.
func SyncOrLog(ctx context.Context, s Syncer, item Item) {
	if err := s.Sync(ctx, item); err != nil {
		log.FromContext(ctx).Error("syncing public image copies", log.Error, err,
			"entity", item.Entity, log.OwnerID, item.OwnerID, "item_id", item.ID)
	}
}

// Publisher syncs items' public image copies.
type Publisher struct {
	Keyboards  repository.KeyboardRepository
	Builds     repository.BuildRepository
	Switches   repository.SwitchRepository
	ECParts    repository.ECPartRepository
	Deskmats   repository.DeskmatRepository
	Artisans   repository.ArtisanRepository
	KeycapSets repository.KeycapSetRepository
	Profiles   repository.ProfileRepository
	Store      repository.PublicImageStore
}

// MissingFilesError lists approved images Sync skipped because their file
// is missing.
type MissingFilesError struct {
	Keys []string
}

// Error implements error.
func (e *MissingFilesError) Error() string {
	return fmt.Sprintf("%d approved image(s) have no file: %s", len(e.Keys), strings.Join(e.Keys, ", "))
}

// Sync gives item's approved images a public copy while item is public (a
// profile: discoverable), and removes every other copy under item. It
// skips an image whose file is missing and returns a *MissingFilesError
// after syncing the rest.
func (p *Publisher) Sync(ctx context.Context, item Item) error {
	prefix, err := imagekey.ItemPrefix(item.Entity, item.OwnerID, item.ID)
	if err != nil {
		return err
	}
	want, err := p.publicImages(ctx, item)
	if err != nil {
		return fmt.Errorf("reading %s %q of %q: %w", item.Entity, item.ID, item.OwnerID, err)
	}
	have, err := p.Store.List(ctx, prefix)
	if err != nil {
		return err
	}

	var missing []string
	for _, key := range want {
		if slices.Contains(have, key) {
			continue
		}
		err := p.Store.Publish(ctx, key)
		if errors.Is(err, repository.ErrNotFound) {
			missing = append(missing, key)
		} else if err != nil {
			return err
		}
	}
	for _, key := range have {
		if !slices.Contains(want, key) {
			if err := p.Store.Unpublish(ctx, key); err != nil {
				return err
			}
		}
	}
	if len(missing) > 0 {
		return &MissingFilesError{Keys: missing}
	}
	return nil
}

// SyncAll runs Sync on every item with an approved image, calling synced
// after each. skipped are the keys imagekey can't parse. It carries on past
// missing files and returns one *MissingFilesError listing them all.
func (p *Publisher) SyncAll(ctx context.Context, synced func(Item)) (skipped []string, err error) {
	items := map[Item]bool{}
	err = p.Store.EachImage(ctx, func(key string) error {
		if ref, err := imagekey.Parse(key); err == nil {
			items[ItemOf(ref)] = true
		} else {
			skipped = append(skipped, key)
		}
		return nil
	})
	if err != nil {
		return skipped, err
	}

	var missing []string
	for _, item := range slices.SortedFunc(maps.Keys(items), compareItems) {
		err := p.Sync(ctx, item)
		if m, ok := errors.AsType[*MissingFilesError](err); ok {
			missing = append(missing, m.Keys...)
		} else if err != nil {
			return skipped, err
		}
		synced(item)
	}
	if len(missing) > 0 {
		return skipped, &MissingFilesError{Keys: missing}
	}
	return skipped, nil
}

func compareItems(a, b Item) int {
	return cmp.Or(cmp.Compare(a.Entity, b.Entity), cmp.Compare(a.OwnerID, b.OwnerID), cmp.Compare(a.ID, b.ID))
}

func (p *Publisher) publicImages(ctx context.Context, item Item) ([]string, error) {
	keys, err := p.readPublicImages(ctx, item)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil
	}
	return keys, err
}

func (p *Publisher) readPublicImages(ctx context.Context, item Item) ([]string, error) {
	switch item.Entity {
	case imagekey.Keyboard:
		kb, err := p.Keyboards.Get(ctx, item.OwnerID, item.ID)
		if err != nil || kb.Visibility != repository.VisibilityPublic {
			return nil, err
		}
		var keys []string
		for _, e := range kb.Images {
			keys = appendApproved(keys, string(e.Path), e.Status)
		}
		return keys, nil
	case imagekey.Build:
		b, err := p.Builds.Get(ctx, item.OwnerID, item.ID)
		if err != nil || b.Visibility != repository.VisibilityPublic {
			return nil, err
		}
		var keys []string
		for _, e := range b.Images {
			keys = appendApproved(keys, string(e.Path), e.Status)
		}
		return keys, nil
	case imagekey.Deskmat:
		dm, err := p.Deskmats.Get(ctx, item.OwnerID, item.ID)
		if err != nil || dm.Visibility != repository.VisibilityPublic {
			return nil, err
		}
		var keys []string
		for _, e := range dm.Images {
			keys = appendApproved(keys, string(e.Path), e.Status)
		}
		return keys, nil
	case imagekey.Switch:
		sw, err := p.Switches.Get(ctx, item.OwnerID, item.ID)
		if err != nil || sw.Visibility != repository.VisibilityPublic || sw.ImagePath == nil {
			return nil, err
		}
		return appendApproved(nil, string(*sw.ImagePath), sw.ImageStatus), nil
	case imagekey.ECPart:
		part, err := p.ECParts.Get(ctx, item.OwnerID, item.ID)
		if err != nil || part.Visibility != repository.VisibilityPublic || part.ImagePath == nil {
			return nil, err
		}
		return appendApproved(nil, string(*part.ImagePath), part.ImageStatus), nil
	case imagekey.Artisan:
		a, err := p.Artisans.Get(ctx, item.OwnerID, item.ID)
		if err != nil || a.Visibility != repository.VisibilityPublic || a.ImagePath == nil {
			return nil, err
		}
		return appendApproved(nil, string(*a.ImagePath), a.ImageStatus), nil
	case imagekey.KeycapKit:
		set, err := p.KeycapSets.Get(ctx, item.OwnerID, item.ID)
		if err != nil || set.Visibility != repository.VisibilityPublic {
			return nil, err
		}
		var keys []string
		for _, kit := range set.Kits {
			if kit.ImagePath != nil {
				keys = appendApproved(keys, string(*kit.ImagePath), kit.ImageStatus)
			}
		}
		return keys, nil
	case imagekey.Profile:
		prof, err := p.Profiles.Get(ctx, item.OwnerID)
		if err != nil || !prof.Discoverable || prof.AvatarPath == nil {
			return nil, err
		}
		return appendApproved(nil, string(*prof.AvatarPath), prof.AvatarStatus), nil
	}
	return nil, fmt.Errorf("unhandled entity %q", item.Entity)
}

func appendApproved(keys []string, key string, status repository.ImageStatus) []string {
	if status.Downloadable() {
		return append(keys, key)
	}
	return keys
}
