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

// handleMutationError writes 404 for repository.ErrNotFound, 409 for
// repository.ErrImageLimitReached, or a logged 500 for any other error, and
// reports whether it wrote a response.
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

// handleTransactionError is handleMutationError plus a 409 for
// repository.ErrMutationConflict.
func handleTransactionError(w http.ResponseWriter, r *http.Request, err error, logFields ...any) bool {
	if errors.Is(err, repository.ErrMutationConflict) {
		log.FromContext(r.Context()).Warn("mutation conflict", logFields...)
		problem.Conflict(w, "the resource is being modified concurrently, please retry")
		return true
	}
	return handleMutationError(w, r, err, logFields...)
}

// handleClearImageError is handleMutationError with repository.ErrNotFound
// as success: the item was deleted after its image object was.
func handleClearImageError(w http.ResponseWriter, r *http.Request, err error, logFields ...any) bool {
	if errors.Is(err, repository.ErrNotFound) {
		return false
	}
	return handleMutationError(w, r, err, logFields...)
}

// reserveUpload counts one upload against the daily limit, writing 429 once
// it's reached or a logged 500 if counting fails, and reports whether it
// wrote a response.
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
