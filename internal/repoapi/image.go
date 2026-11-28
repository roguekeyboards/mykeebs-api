package repoapi

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

type imageSigner[K any] interface {
	SignGet(ctx context.Context, key K) (string, error)
}

// imageToAPI maps an item's single image. It's nil unless path is set and
// the caller may see the image, and has no URL once the image is rejected.
func imageToAPI[K any](
	ctx context.Context, signer imageSigner[K], path *K, status repository.ImageStatus, reason *string, isOwner bool,
) (*api.Image, error) {
	if path == nil || !status.VisibleTo(isOwner) {
		return nil, nil //nolint:nilnil // no visible image is a valid, expected result
	}

	var out api.Image
	out.Status, out.RejectionReason = imageStatusToAPI(status, reason, isOwner)
	if status.Downloadable() {
		url, err := signer.SignGet(ctx, *path)
		if err != nil {
			return nil, err
		}
		out.Url = &url
	}

	return &out, nil
}

type galleryImage struct {
	id      string
	status  repository.ImageStatus
	reason  *string
	signGet func(context.Context) (string, error)
}

// galleryImagesToAPI keeps the images the caller may see and signs a GET
// URL for each one not rejected, concurrently. images must already be
// ordered by Seq.
func galleryImagesToAPI[T any](ctx context.Context, images []T, isOwner bool, read func(T) galleryImage) (*[]api.GalleryImage, error) {
	var visible []galleryImage
	for _, img := range images {
		if g := read(img); g.status.VisibleTo(isOwner) {
			visible = append(visible, g)
		}
	}
	if len(visible) == 0 {
		return nil, nil //nolint:nilnil // no images is a valid, expected result
	}

	out := make([]api.GalleryImage, len(visible))
	errs := make([]error, len(visible))

	var wg sync.WaitGroup
	for i, img := range visible {
		wg.Go(func() {
			out[i] = api.GalleryImage{ImageId: img.id}
			out[i].Status, out[i].RejectionReason = imageStatusToAPI(img.status, img.reason, isOwner)
			if !img.status.Downloadable() {
				return
			}
			url, err := img.signGet(ctx)
			if err != nil {
				errs[i] = fmt.Errorf("signing image %q: %w", img.id, err)
				return
			}
			out[i].Url = &url
		})
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return &out, nil
}

// imageStatusToAPI is the moderation status and rejection reason the
// caller sees: both are the owner's alone.
func imageStatusToAPI(status repository.ImageStatus, reason *string, isOwner bool) (*api.ImageStatus, *string) {
	if !isOwner {
		return nil, nil
	}
	out := api.ImageStatus(status.Effective())
	return &out, reason
}
