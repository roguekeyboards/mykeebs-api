package cascadedelete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

func deleteBuildImages(ctx context.Context, images repository.BuildImageStore, build *repository.Build) error {
	errs := make([]error, len(build.Images))
	var wg sync.WaitGroup
	i := 0
	for _, entry := range build.Images {
		idx := i
		wg.Go(func() {
			errs[idx] = images.DeleteBuildImage(ctx, entry.Path)
		})
		i++
	}
	wg.Wait()
	return errors.Join(errs...)
}

func deleteKeyboardImages(ctx context.Context, images repository.KeyboardImageStore, kb *repository.Keyboard) error {
	errs := make([]error, len(kb.Images))
	var wg sync.WaitGroup
	i := 0
	for _, entry := range kb.Images {
		idx := i
		wg.Go(func() {
			errs[idx] = images.DeleteKeyboardImage(ctx, entry.Path)
		})
		i++
	}
	wg.Wait()
	return errors.Join(errs...)
}

// DeleteKeyboard deletes the keyboard identified by (ownerID, keyboardID),
// applying onDelete's policy toward any build that still references it:
//
//   - OnDeleteBlock: if any build references keyboardID, deletes nothing
//     and returns a *BlockedError listing those build ids.
//   - OnDeleteCascade: deletes every build referencing keyboardID first,
//     then the keyboard. Returns the deleted build ids.
//
// Each item's S3 image objects are deleted before its DynamoDB record, so
// a failed call can be retried to completion. A missing keyboard is not an
// error. DeleteKeyboard does no authorization; ownerID must already be the
// caller's own subject.
func DeleteKeyboard(
	ctx context.Context,
	keyboardRepo repository.KeyboardRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	keyboardImages repository.KeyboardImageStore,
	ownerID, keyboardID string,
	onDelete OnDelete,
) (Result, error) {
	switch onDelete {
	case OnDeleteBlock, OnDeleteCascade:
	default:
		return Result{}, fmt.Errorf("deleting keyboard %q: unknown on_delete value %q", keyboardID, onDelete)
	}

	deleteKeyboard := func() error {
		kb, err := keyboardRepo.Get(ctx, ownerID, keyboardID)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("getting keyboard %q for image cleanup: %w", keyboardID, err)
		}
		if err := deleteKeyboardImages(ctx, keyboardImages, kb); err != nil {
			return fmt.Errorf("deleting images for keyboard %q: %w", keyboardID, err)
		}
		if err := keyboardRepo.Delete(ctx, keyboardID); err != nil {
			return fmt.Errorf("deleting keyboard %q: %w", keyboardID, err)
		}
		return nil
	}

	buildIDs, err := buildRepo.FindBuildsReferencingKeyboard(ctx, ownerID, keyboardID)
	if err != nil {
		return Result{}, fmt.Errorf("finding builds referencing keyboard %q: %w", keyboardID, err)
	}

	if onDelete == OnDeleteBlock {
		if len(buildIDs) > 0 {
			return Result{}, &BlockedError{BuildIDs: buildIDs}
		}
		return Result{}, deleteKeyboard()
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
				errs[i] = fmt.Errorf("deleting images for build %q referencing keyboard %q: %w", buildID, keyboardID, err)
				return
			}
			if err := buildRepo.Delete(ctx, buildID); err != nil {
				errs[i] = fmt.Errorf("cascade-deleting build %q referencing keyboard %q: %w", buildID, keyboardID, err)
			}
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return Result{}, err
	}

	if err := deleteKeyboard(); err != nil {
		return Result{}, fmt.Errorf("deleting keyboard %q after cascading %d build(s): %w", keyboardID, len(buildIDs), err)
	}

	return Result{DeletedBuildIDs: buildIDs}, nil
}
