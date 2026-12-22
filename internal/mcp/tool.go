package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	ctxpkg "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

// defaultListLimit is api/openapi.yaml's Limit param default.
const defaultListLimit = 20

var errNoCaller = errors.New("no caller identity on context")

func resolveOwnerID(ctx context.Context, userID string) (string, error) {
	if id := strings.TrimSpace(userID); id != "" {
		return id, nil
	}

	subject, err := callerSubject(ctx)
	if err != nil {
		log.FromContext(ctx).Error("MCP tool ran with no caller identity on context")
		return "", err
	}

	return subject, nil
}

func callerSubject(ctx context.Context) (string, error) {
	subject, ok := ctxpkg.UserID(ctx)
	if !ok || subject == "" {
		return "", errNoCaller
	}

	return subject, nil
}

func callerPreferences(ctx context.Context, prefs repository.PreferencesReader) (repository.ProfilePreferences, error) {
	subject, err := callerSubject(ctx)
	if err != nil {
		return repository.ProfilePreferences{}, err
	}

	return prefs.GetPreferences(ctx, subject)
}

// ownedReadable returns notFoundErr both when the item doesn't exist and when
// the caller can't read it. A blank userID means the caller's own collection.
func ownedReadable[T any](
	ctx context.Context,
	get func(ctx context.Context, ownerID, id string) (*T, error),
	visibilityOf func(T) repository.Visibility,
	entityName string,
	notFoundErr error,
	idLogField string,
	userID, id string,
) (*T, error) {
	ownerID, err := resolveOwnerID(ctx, userID)
	if err != nil {
		return nil, err
	}

	item, err := get(ctx, ownerID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, notFoundErr
	}
	if err != nil {
		log.FromContext(ctx).Error("getting "+entityName, idLogField, id, log.Error, err)
		return nil, errors.New("failed to get " + entityName)
	}

	if !authz.CanReadVisibility(ctx, ownerID, visibilityOf(*item)) {
		log.DeniedRead(ctx, entityName, ownerID, string(visibilityOf(*item)), idLogField, id)
		return nil, notFoundErr
	}

	return item, nil
}

// The mutation errors name no entity: the tool name already does.
var (
	errMutationNotFound = errors.New("resource not found")
	errMutationConflict = errors.New("the resource is being modified concurrently, please retry")
	errMutationFailed   = errors.New("failed to mutate resource")
)

var errImageLimitReached = fmt.Errorf("the item already has %d images, the maximum; delete one first", repository.MaxImagesPerItem)

func handleMutationError(ctx context.Context, err error, logFields ...any) error {
	if errors.Is(err, repository.ErrNotFound) {
		return errMutationNotFound
	}
	if errors.Is(err, repository.ErrImageLimitReached) {
		return errImageLimitReached
	}
	if err != nil {
		log.FromContext(ctx).Error("mutation failed", append([]any{log.Error, err}, logFields...)...)
		return errMutationFailed
	}
	return nil
}

var errUploadsUnavailable = errors.New("image uploads aren't available at the moment")

func reserveUpload(ctx context.Context, uploads *uploadlimit.Limiter, logFields ...any) error {
	err := uploads.Reserve(ctx)
	if errors.Is(err, repository.ErrUploadLimitReached) {
		log.FromContext(ctx).Warn("daily upload limit reached", logFields...)
		return errUploadsUnavailable
	}
	if err != nil {
		log.FromContext(ctx).Error("reserving upload", append([]any{log.Error, err}, logFields...)...)
		return errMutationFailed
	}
	return nil
}

func galleryFull(images int) error {
	if images >= repository.MaxImagesPerItem {
		return errImageLimitReached
	}
	return nil
}

func handleTransactionError(ctx context.Context, err error, logFields ...any) error {
	if errors.Is(err, repository.ErrMutationConflict) {
		log.FromContext(ctx).Warn("mutation conflict", logFields...)
		return errMutationConflict
	}
	return handleMutationError(ctx, err, logFields...)
}

var errImagesChanged = errors.New("image_ids doesn't match the item's current images; list its images again and send every id")

func handleReorderImagesError(ctx context.Context, err error, logFields ...any) error {
	if errors.Is(err, repository.ErrMutationConflict) {
		return errImagesChanged
	}
	return handleMutationError(ctx, err, logFields...)
}

// handleClearImageError treats ErrNotFound as success: the item was deleted
// after its image object was.
func handleClearImageError(ctx context.Context, err error, logFields ...any) error {
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	return handleMutationError(ctx, err, logFields...)
}

func listLimit(limit *int) int {
	if limit == nil {
		return defaultListLimit
	}
	return *limit
}

func syncPublicImages(ctx context.Context, publisher imagepublish.Syncer, entity imagekey.Entity, id string) {
	ownerID, _ := ctxpkg.UserID(ctx)
	imagepublish.SyncOrLog(ctx, publisher, imagepublish.Item{Entity: entity, OwnerID: ownerID, ID: id})
}
