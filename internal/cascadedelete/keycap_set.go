package cascadedelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

func deleteKeycapSetImages(ctx context.Context, images repository.KeycapKitImageStore, ks *repository.KeycapSet) error {
	errs := make([]error, len(ks.Kits))
	var wg sync.WaitGroup
	i := 0
	for _, kit := range ks.Kits {
		idx := i
		i++
		if kit.ImagePath == nil {
			continue
		}
		wg.Go(func() {
			errs[idx] = images.Delete(ctx, *kit.ImagePath)
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// DeleteKeycapSet deletes the keycap set identified by (ownerID, setID),
// applying onDelete's policy toward any build that still references any
// kit in the set:
//
//   - OnDeleteBlock: if any build references any kit in setID, deletes
//     nothing and returns a *BlockedError listing those build ids.
//   - OnDeleteCascade: deletes every build referencing any kit in setID
//     first, then the set. Returns the deleted build ids.
//
// Each item's S3 image objects are deleted before its DynamoDB record, so
// a failed call can be retried to completion. A missing set is not an
// error. DeleteKeycapSet does no authorization; ownerID must already be the
// caller's own subject.
func DeleteKeycapSet(
	ctx context.Context,
	keycapSetRepo repository.KeycapSetRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	kitImages repository.KeycapKitImageStore,
	ownerID, setID string,
	onDelete OnDelete,
) (Result, error) {
	switch onDelete {
	case OnDeleteBlock, OnDeleteCascade:
	default:
		return Result{}, fmt.Errorf("deleting keycap set %q: unknown on_delete value %q", setID, onDelete)
	}

	deleteSet := func() error {
		ks, err := keycapSetRepo.Get(ctx, ownerID, setID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("getting keycap set %q for image cleanup: %w", setID, err)
		}
		if err := deleteKeycapSetImages(ctx, kitImages, ks); err != nil {
			return fmt.Errorf("deleting images for keycap set %q: %w", setID, err)
		}
		if err := keycapSetRepo.Delete(ctx, setID); err != nil {
			return fmt.Errorf("deleting keycap set %q: %w", setID, err)
		}
		return nil
	}

	buildIDs, err := buildRepo.FindBuildsReferencingKeycapSet(ctx, ownerID, setID)
	if err != nil {
		return Result{}, fmt.Errorf("finding builds referencing keycap set %q: %w", setID, err)
	}

	if onDelete == OnDeleteBlock {
		if len(buildIDs) > 0 {
			return Result{}, &BlockedError{BuildIDs: buildIDs}
		}
		return Result{}, deleteSet()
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
				errs[i] = fmt.Errorf("deleting images for build %q referencing keycap set %q: %w", buildID, setID, err)
				return
			}
			if err := buildRepo.Delete(ctx, buildID); err != nil {
				errs[i] = fmt.Errorf("cascade-deleting build %q referencing keycap set %q: %w", buildID, setID, err)
			}
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return Result{}, err
	}

	if err := deleteSet(); err != nil {
		return Result{}, fmt.Errorf("deleting keycap set %q after cascading %d build(s): %w", setID, len(buildIDs), err)
	}

	return Result{DeletedBuildIDs: buildIDs}, nil
}
