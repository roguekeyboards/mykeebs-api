package cascadedelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ArtisanResult is a DeleteArtisan call's success return value.
// DeletedBuildIDs is empty except in cascade mode.
type ArtisanResult struct {
	Result
}

// DeleteArtisan deletes the artisan identified by (ownerID, artisanID),
// applying onDelete's policy toward any build that still references it:
//
//   - OnDeleteBlock: if any build references artisanID, deletes nothing and
//     returns a *BlockedError listing those build ids.
//   - OnDeleteCascade: deletes every build referencing artisanID first, then
//     the artisan. Returns the deleted build ids.
//
// Each item's S3 image objects are deleted before its DynamoDB record, so
// a failed call can be retried to completion. A missing artisan is not an
// error. DeleteArtisan does no authorization; ownerID must already be the
// caller's own subject.
func DeleteArtisan(
	ctx context.Context,
	artisanRepo repository.ArtisanRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	artisanImages repository.ArtisanImageStore,
	ownerID, artisanID string,
	onDelete OnDelete,
) (ArtisanResult, error) {
	switch onDelete {
	case OnDeleteBlock, OnDeleteCascade:
	default:
		return ArtisanResult{}, fmt.Errorf("deleting artisan %q: unknown on_delete value %q", artisanID, onDelete)
	}

	deleteArtisan := func() error {
		a, err := artisanRepo.Get(ctx, ownerID, artisanID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("getting artisan %q for image cleanup: %w", artisanID, err)
		}
		if a.ImagePath != nil {
			if err := artisanImages.Delete(ctx, *a.ImagePath); err != nil {
				return fmt.Errorf("deleting image for artisan %q: %w", artisanID, err)
			}
		}
		if err := artisanRepo.Delete(ctx, artisanID); err != nil {
			return fmt.Errorf("deleting artisan %q: %w", artisanID, err)
		}
		return nil
	}

	buildIDs, err := buildRepo.FindBuildsReferencingArtisan(ctx, ownerID, artisanID)
	if err != nil {
		return ArtisanResult{}, fmt.Errorf("finding builds referencing artisan %q: %w", artisanID, err)
	}

	if onDelete == OnDeleteBlock {
		if len(buildIDs) > 0 {
			return ArtisanResult{}, &BlockedError{BuildIDs: buildIDs}
		}
		return ArtisanResult{}, deleteArtisan()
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
			if err := deleteBuildImages(ctx, buildImages, b); err != nil {
				errs[i] = fmt.Errorf("deleting images for build %q referencing artisan %q: %w", buildID, artisanID, err)
				return
			}
			if err := buildRepo.Delete(ctx, buildID); err != nil {
				errs[i] = fmt.Errorf("cascade-deleting build %q referencing artisan %q: %w", buildID, artisanID, err)
			}
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return ArtisanResult{}, err
	}

	if err := deleteArtisan(); err != nil {
		return ArtisanResult{}, fmt.Errorf("deleting artisan %q after cascading %d build(s): %w", artisanID, len(buildIDs), err)
	}

	return ArtisanResult{Result: Result{DeletedBuildIDs: buildIDs}}, nil
}
