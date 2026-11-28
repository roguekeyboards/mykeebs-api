// Package deskmatdelete deletes a deskmat and its images. No build
// references a deskmat, so unlike
// [github.com/roguekeyboards/mykeebs-api/internal/cascadedelete] nothing
// blocks or cascades.
package deskmatdelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Delete removes the caller's deskmat id, its image objects before its
// record, so a failure at either step can be retried with nothing
// orphaned. A deskmat that's already gone is not an error.
func Delete(ctx context.Context, repo repository.DeskmatRepository, images repository.DeskmatImageStore, ownerID, id string) error {
	dm, err := repo.Get(ctx, ownerID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("getting deskmat %q for image cleanup: %w", id, err)
	}

	keys := make([]repository.DeskmatImageKey, 0, len(dm.Images))
	for _, entry := range dm.Images {
		keys = append(keys, entry.Path)
	}

	errs := make([]error, len(keys))
	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Go(func() { errs[i] = images.Delete(ctx, key) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("deleting images for deskmat %q: %w", id, err)
	}

	if err := repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("deleting deskmat %q: %w", id, err)
	}

	return nil
}
