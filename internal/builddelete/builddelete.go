// Package builddelete deletes a build and its images.
package builddelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Delete deletes ownerID's build id, its image objects before its record,
// so a failure at either step can be retried with nothing orphaned. A build
// that's already gone is not an error.
func Delete(ctx context.Context, repo repository.BuildRepository, images repository.BuildImageStore, ownerID, id string) error {
	b, err := repo.Get(ctx, ownerID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("getting build %q for image cleanup: %w", id, err)
	}

	if err := DeleteImages(ctx, images, b); err != nil {
		return fmt.Errorf("deleting images for build %q: %w", id, err)
	}

	err = repo.Delete(ctx, id)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("deleting build %q: %w", id, err)
	}

	return nil
}

// DeleteImages deletes every image object of b, concurrently.
func DeleteImages(ctx context.Context, images repository.BuildImageStore, b *repository.Build) error {
	errs := make([]error, 0, len(b.Images))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, entry := range b.Images {
		wg.Go(func() {
			if err := images.DeleteBuildImage(ctx, entry.Path); err != nil {
				mu.Lock()
				errs = append(errs, err)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}
