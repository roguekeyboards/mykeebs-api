package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	ctxpkg "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

// defaultListLimit is api/openapi.yaml's Limit param default.
const defaultListLimit = 20

// errNoCaller fails closed if a request ever reaches a tool without a
// verified caller.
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

// ownedReadable gets the entity id from userID's collection (the caller's
// when blank), returning notFoundErr both when it doesn't exist and when the
// caller can't read it.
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

// handleMutationError maps repository.ErrNotFound to errMutationNotFound,
// repository.ErrImageLimitReached to errImageLimitReached, and any other
// error to a logged errMutationFailed.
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

// reserveUpload counts one upload against the daily limit, returning
// errUploadsUnavailable once it's reached or a logged errMutationFailed if
// counting fails.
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

// handleTransactionError is handleMutationError plus errMutationConflict for
// repository.ErrMutationConflict.
func handleTransactionError(ctx context.Context, err error, logFields ...any) error {
	if errors.Is(err, repository.ErrMutationConflict) {
		log.FromContext(ctx).Warn("mutation conflict", logFields...)
		return errMutationConflict
	}
	return handleMutationError(ctx, err, logFields...)
}

// handleClearImageError is handleMutationError with repository.ErrNotFound
// as success: the item was deleted after its image object was.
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
