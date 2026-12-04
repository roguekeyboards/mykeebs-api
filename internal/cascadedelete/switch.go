package cascadedelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// DeleteSwitch deletes the switch identified by (ownerID, switchID),
// applying onDelete's policy toward any build that still references it:
//
//   - OnDeleteBlock: if any build references switchID, deletes nothing and
//     returns a *BlockedError listing those build ids.
//   - OnDeleteCascade: deletes every build referencing switchID first, then
//     the switch. Returns the deleted build ids.
//
// Each item's S3 image objects are deleted before its DynamoDB record, so
// a failed call can be retried to completion. A missing switch is not an
// error. DeleteSwitch does no authorization; ownerID must already be the
// caller's own subject.
func DeleteSwitch(
	ctx context.Context,
	switchRepo repository.SwitchRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	switchImages repository.SwitchImageStore,
	ownerID, switchID string,
	onDelete OnDelete,
) (Result, error) {
	switch onDelete {
	case OnDeleteBlock, OnDeleteCascade:
	default:
		return Result{}, fmt.Errorf("deleting switch %q: unknown on_delete value %q", switchID, onDelete)
	}

	deleteSwitch := func() error {
		sw, err := switchRepo.Get(ctx, ownerID, switchID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("getting switch %q for image cleanup: %w", switchID, err)
		}
		if sw.ImagePath != nil {
			if err := switchImages.Delete(ctx, *sw.ImagePath); err != nil {
				return fmt.Errorf("deleting image for switch %q: %w", switchID, err)
			}
		}
		if err := switchRepo.Delete(ctx, switchID); err != nil {
			return fmt.Errorf("deleting switch %q: %w", switchID, err)
		}
		return nil
	}

	buildIDs, err := buildRepo.FindBuildsReferencingSwitch(ctx, ownerID, switchID)
	if err != nil {
		return Result{}, fmt.Errorf("finding builds referencing switch %q: %w", switchID, err)
	}

	if onDelete == OnDeleteBlock {
		if len(buildIDs) > 0 {
			return Result{}, &BlockedError{BuildIDs: buildIDs}
		}
		return Result{}, deleteSwitch()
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
				errs[i] = fmt.Errorf("deleting images for build %q referencing switch %q: %w", buildID, switchID, err)
				return
			}
			if err := buildRepo.Delete(ctx, buildID); err != nil {
				errs[i] = fmt.Errorf("cascade-deleting build %q referencing switch %q: %w", buildID, switchID, err)
			}
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return Result{}, err
	}

	if err := deleteSwitch(); err != nil {
		return Result{}, fmt.Errorf("deleting switch %q after cascading %d build(s): %w", switchID, len(buildIDs), err)
	}

	return Result{DeletedBuildIDs: buildIDs}, nil
}
