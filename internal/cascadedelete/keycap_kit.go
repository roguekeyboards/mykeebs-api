package cascadedelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// DeleteKeycapKit deletes the kit identified by (setID, kitID) from the
// caller's keycap set, applying onDelete's policy toward any build that
// still references it:
//
//   - OnDeleteBlock: if any build references (setID, kitID), deletes
//     nothing and returns a *BlockedError listing those build ids.
//   - OnDeleteCascade: deletes every build referencing (setID, kitID)
//     first, then the kit. Returns the deleted build ids.
//
// Each item's S3 image objects are deleted before its DynamoDB record, so
// a failed call can be retried to completion. A missing kit is not an
// error. DeleteKeycapKit does no authorization; ownerID must already be the
// caller's own subject.
func DeleteKeycapKit(
	ctx context.Context,
	keycapSetRepo repository.KeycapSetRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	kitImages repository.KeycapKitImageStore,
	ownerID, setID, kitID string,
	onDelete OnDelete,
) (Result, error) {
	switch onDelete {
	case OnDeleteBlock, OnDeleteCascade:
	default:
		return Result{}, fmt.Errorf("deleting keycap kit %q/%q: unknown on_delete value %q", setID, kitID, onDelete)
	}

	deleteKit := func() error {
		ks, err := keycapSetRepo.Get(ctx, ownerID, setID)
		if err != nil {
			return fmt.Errorf("getting keycap set %q for kit %q image cleanup: %w", setID, kitID, err)
		}
		kit, ok := ks.Kits[kitID]
		if !ok {
			return nil
		}
		if kit.ImagePath != nil {
			if err := kitImages.Delete(ctx, *kit.ImagePath); err != nil {
				return fmt.Errorf("deleting image for keycap kit %q/%q: %w", setID, kitID, err)
			}
		}
		if err := keycapSetRepo.DeleteKit(ctx, setID, kitID); err != nil {
			return fmt.Errorf("deleting keycap kit %q/%q: %w", setID, kitID, err)
		}
		return nil
	}

	buildIDs, err := buildRepo.FindBuildsReferencingKeycapKit(ctx, ownerID, setID, kitID)
	if err != nil {
		return Result{}, fmt.Errorf("finding builds referencing keycap kit %q/%q: %w", setID, kitID, err)
	}

	if onDelete == OnDeleteBlock {
		if len(buildIDs) > 0 {
			return Result{}, &BlockedError{BuildIDs: buildIDs}
		}
		return Result{}, deleteKit()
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
				errs[i] = fmt.Errorf("deleting images for build %q referencing keycap kit %q/%q: %w", buildID, setID, kitID, err)
				return
			}
			if err := buildRepo.Delete(ctx, buildID); err != nil {
				errs[i] = fmt.Errorf("cascade-deleting build %q referencing keycap kit %q/%q: %w", buildID, setID, kitID, err)
			}
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return Result{}, err
	}

	if err := deleteKit(); err != nil {
		return Result{}, fmt.Errorf("deleting keycap kit %q/%q after cascading %d build(s): %w", setID, kitID, len(buildIDs), err)
	}

	return Result{DeletedBuildIDs: buildIDs}, nil
}
