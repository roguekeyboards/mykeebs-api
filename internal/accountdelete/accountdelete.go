// Package accountdelete deletes a user's whole account: every image they
// own, every build, keyboard, switch, EC part, deskmat, artisan and keycap
// set, then their profile.
package accountdelete

import (
	"context"
	"fmt"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ItemStore is one table of the caller's items.
type ItemStore interface {
	DeleteAll(ctx context.Context) error
}

// Notifier tells the operator an account was deleted.
type Notifier interface {
	Notify(ctx context.Context, userID string) error
}

// NoticeFailed is logged when a notice can't be sent. template.yaml's
// AccountDeleteNoticeFailedFilter matches it, so keep the two in step.
const NoticeFailed = "account delete notice failed; remove the user from the identity provider by hand"

// Account holds what [Account.Delete] deletes from.
type Account struct {
	Images     repository.OwnerImageStore
	Builds     ItemStore
	Keyboards  ItemStore
	Switches   ItemStore
	ECParts    ItemStore
	Deskmats   ItemStore
	Artisans   ItemStore
	KeycapSets ItemStore
	Profiles   repository.ProfileRepository
	// Notices may be nil, to send none.
	Notices Notifier
}

// Delete deletes everything the caller on ctx owns: the item tables, then
// every image by key prefix (so an image added meanwhile is still swept),
// then the profile. Every step is idempotent, so a failed call can be
// retried. It then notifies the operator; a failed notice is logged as
// [NoticeFailed], not returned.
func (a Account) Delete(ctx context.Context) error {
	for _, items := range []struct {
		name  string
		store ItemStore
	}{
		{"builds", a.Builds},
		{"keyboards", a.Keyboards},
		{"switches", a.Switches},
		{"EC parts", a.ECParts},
		{"deskmats", a.Deskmats},
		{"artisans", a.Artisans},
		{"keycap sets", a.KeycapSets},
	} {
		if err := items.store.DeleteAll(ctx); err != nil {
			return fmt.Errorf("deleting %s: %w", items.name, err)
		}
	}
	if err := a.Images.DeleteAll(ctx); err != nil {
		return fmt.Errorf("deleting images: %w", err)
	}
	if err := a.Profiles.Delete(ctx); err != nil {
		return fmt.Errorf("deleting profile: %w", err)
	}
	if a.Notices != nil {
		userID, _ := apictx.UserID(ctx)
		// The data is gone; a caller hanging up mustn't cancel the notice.
		if err := a.Notices.Notify(context.WithoutCancel(ctx), userID); err != nil {
			log.FromContext(ctx).Error(NoticeFailed, log.OwnerID, userID, log.Error, err)
		}
	}
	return nil
}
