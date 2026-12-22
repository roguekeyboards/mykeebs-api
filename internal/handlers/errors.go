package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

// handleMutationError reports whether it wrote an error response.
func handleMutationError(w http.ResponseWriter, r *http.Request, err error, logFields ...any) bool {
	if errors.Is(err, repository.ErrNotFound) {
		problem.NotFound(w, "resource not found")
		return true
	}
	if errors.Is(err, repository.ErrImageLimitReached) {
		problem.Conflict(w, fmt.Sprintf("the item already has %d images, the maximum; delete one first", repository.MaxImagesPerItem))
		return true
	}
	if err != nil {
		log.FromContext(r.Context()).Error("mutation failed", append([]any{log.Error, err}, logFields...)...)
		problem.Internal(w, "an internal error occurred")
		return true
	}
	return false
}

func handleTransactionError(w http.ResponseWriter, r *http.Request, err error, logFields ...any) bool {
	if errors.Is(err, repository.ErrMutationConflict) {
		log.FromContext(r.Context()).Warn("mutation conflict", logFields...)
		problem.Conflict(w, "the resource is being modified concurrently, please retry")
		return true
	}
	return handleMutationError(w, r, err, logFields...)
}

func handleReorderImagesError(w http.ResponseWriter, r *http.Request, err error, logFields ...any) bool {
	if errors.Is(err, repository.ErrMutationConflict) {
		problem.Conflict(w, "image_ids doesn't match the item's current images; fetch the item again and send every image's id")
		return true
	}
	return handleMutationError(w, r, err, logFields...)
}

// handleClearImageError treats [repository.ErrNotFound] as success: the item was deleted after its
// image object was.
func handleClearImageError(w http.ResponseWriter, r *http.Request, err error, logFields ...any) bool {
	if errors.Is(err, repository.ErrNotFound) {
		return false
	}
	return handleMutationError(w, r, err, logFields...)
}

// reserveUpload reports whether it wrote an error response.
func reserveUpload(w http.ResponseWriter, r *http.Request, uploads *uploadlimit.Limiter, logFields ...any) bool {
	err := uploads.Reserve(r.Context())
	if errors.Is(err, repository.ErrUploadLimitReached) {
		log.FromContext(r.Context()).Warn("daily upload limit reached", logFields...)
		problem.TooManyRequests(w, uploadsUnavailable)
		return true
	}
	if err != nil {
		log.FromContext(r.Context()).Error("reserving upload", append([]any{log.Error, err}, logFields...)...)
		problem.Internal(w, "an internal error occurred")
		return true
	}
	return false
}

func galleryFull(w http.ResponseWriter, r *http.Request, images int) bool {
	return images >= repository.MaxImagesPerItem && handleMutationError(w, r, repository.ErrImageLimitReached)
}

const uploadsUnavailable = "image uploads aren't available at the moment"
