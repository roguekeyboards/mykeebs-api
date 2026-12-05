package cascadedelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/builddelete"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// DeleteECPart deletes an EC part, applying onDelete to the builds that use it.
func DeleteECPart(
	ctx context.Context,
	ecPartRepo repository.ECPartRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	ecPartImages repository.ECPartImageStore,
	ownerID, ecPartID string,
	onDelete OnDelete,
) (Result, error) {
	switch onDelete {
	case OnDeleteBlock, OnDeleteCascade:
	default:
		return Result{}, fmt.Errorf("deleting EC part %q: unknown on_delete value %q", ecPartID, onDelete)
	}

	deletePart := func() error {
		p, err := ecPartRepo.Get(ctx, ownerID, ecPartID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("getting EC part %q for image cleanup: %w", ecPartID, err)
		}
		if p.ImagePath != nil {
			if err := ecPartImages.Delete(ctx, *p.ImagePath); err != nil {
				return fmt.Errorf("deleting image for EC part %q: %w", ecPartID, err)
			}
		}
		if err := ecPartRepo.Delete(ctx, ecPartID); err != nil {
			return fmt.Errorf("deleting EC part %q: %w", ecPartID, err)
		}
		return nil
	}

	buildIDs, err := buildRepo.FindBuildsReferencingECPart(ctx, ownerID, ecPartID)
	if err != nil {
		return Result{}, fmt.Errorf("finding builds referencing EC part %q: %w", ecPartID, err)
	}

	if onDelete == OnDeleteBlock {
		if len(buildIDs) > 0 {
			return Result{}, &BlockedError{BuildIDs: buildIDs}
		}
		return Result{}, deletePart()
	}

	errs := make([]error, len(buildIDs))
	var wg sync.WaitGroup
	for i, buildID := range buildIDs {
		wg.Go(func() {
			b, err := buildRepo.Get(ctx, ownerID, buildID)
			if errors.Is(err, repository.ErrNotFound) {
				return
			}
			if err != nil {
				errs[i] = fmt.Errorf("getting build %q for image cleanup: %w", buildID, err)
				return
			}
			if err := builddelete.DeleteImages(ctx, buildImages, b); err != nil {
				errs[i] = fmt.Errorf("deleting images for build %q referencing EC part %q: %w", buildID, ecPartID, err)
				return
			}
			if err := buildRepo.Delete(ctx, buildID); err != nil {
				errs[i] = fmt.Errorf("cascade-deleting build %q referencing EC part %q: %w", buildID, ecPartID, err)
			}
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return Result{}, err
	}

	if err := deletePart(); err != nil {
		return Result{}, fmt.Errorf("deleting EC part %q after cascading %d build(s): %w", ecPartID, len(buildIDs), err)
	}

	return Result{DeletedBuildIDs: buildIDs}, nil
}
