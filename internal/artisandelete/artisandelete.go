// Package artisandelete deletes an artisan and its image, behind the REST
// delete and MCP delete_artisan.
package artisandelete

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Delete removes the caller's artisan id, its image object before its
// record, so a failure at either step can be retried with nothing
// orphaned. An artisan that's already gone is not an error.
func Delete(ctx context.Context, repo repository.ArtisanRepository, images repository.ArtisanImageStore, ownerID, id string) error {
	a, err := repo.Get(ctx, ownerID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("getting artisan %q for image cleanup: %w", id, err)
	}

	if a.ImagePath != nil {
		if err := images.Delete(ctx, *a.ImagePath); err != nil {
			return fmt.Errorf("deleting image for artisan %q: %w", id, err)
		}
	}

	if err := repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("deleting artisan %q: %w", id, err)
	}

	return nil
}
