package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
	"github.com/roguekeyboards/mykeebs-api/internal/ecpartvalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/ownerprefs"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

// ListECParts lists the {userId} owner's EC parts the caller may read, per
// [authz.ReadableVisibilities], optionally only those of the part_type query
// param's type. Prices follow
// [repository.ProfilePreferences.ShowPriceSummary].
func ListECParts(repo repository.ECPartRepository, er repoapi.ECPart) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		partType := repository.ECPartType(r.URL.Query().Get("part_type"))

		visibilities := authz.ReadableVisibilities(r.Context(), ownerID)

		parts, nextCursor, err := repo.List(r.Context(), ownerID, visibilities, partType, parseListLimit(r), r.URL.Query().Get("cursor"))
		if errors.Is(err, repository.ErrInvalidCursor) {
			problem.BadRequest(w, "invalid pagination cursor; restart from the first page")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("listing EC parts", log.Error, err)
			problem.Internal(w, "failed to list EC parts")
			return
		}

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err)
			problem.Internal(w, "failed to list EC parts")
			return
		}

		ctx := r.Context()
		isOwner := authz.IsOwner(ctx, ownerID)
		showPrice := ownerPrefs.ShowPriceSummary(isOwner)
		items := make([]api.ECPart, len(parts))
		errs := make([]error, len(parts))
		var wg sync.WaitGroup
		for i, p := range parts {
			wg.Go(func() {
				item, err := er.ToAPI(ctx, p, isOwner, ownerPrefs)
				if err != nil {
					errs[i] = fmt.Errorf("mapping EC part %q to API: %w", p.ID, err)
					return
				}
				if !showPrice {
					er.StripPrices(&item)
				}
				items[i] = item
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(ctx).Error("mapping EC parts to API", log.Error, err)
			problem.Internal(w, "failed to list EC parts")
			return
		}

		page := api.ECPartListPage{Items: &items}
		if nextCursor != "" {
			page.NextCursor = &nextCursor
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(page)
	}
}

// GetECPart returns 404, not 403, for an EC part the caller can't read, so
// its existence isn't revealed.
func GetECPart(repo repository.ECPartRepository, er repoapi.ECPart) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("ecPartId")

		p, err := repo.Get(r.Context(), ownerID, id)
		if errors.Is(err, repository.ErrNotFound) {
			problem.NotFound(w, "resource not found")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("getting EC part", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to get EC part")
			return
		}

		if !authz.CanReadVisibility(r.Context(), ownerID, p.Visibility) {
			log.DeniedRead(r.Context(), "EC part", ownerID, string(p.Visibility), log.ECPartID, id)
			problem.NotFound(w, "resource not found")
			return
		}

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to get EC part")
			return
		}

		out, err := er.ToAPI(r.Context(), *p, authz.IsOwner(r.Context(), ownerID), ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping EC part to API", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to get EC part")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

func decodeECPartInput(w http.ResponseWriter, r *http.Request) (repository.ECPart, bool) {
	var in api.ECPartInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		problem.BadRequest(w, "invalid request body")
		return repository.ECPart{}, false
	}

	p := repoapi.ECPart{}.ToRepo(in)
	if !writeLookupErrors(w, lookup.ValidateECPart(r.Context(), p)) {
		return repository.ECPart{}, false
	}
	if !writePurchaseErrors(w, purchasevalidate.BulkPurchases(p.Purchases)) {
		return repository.ECPart{}, false
	}

	if !writeECPartErrors(w, ecpartvalidate.Validate(p)) {
		return repository.ECPart{}, false
	}

	return p, true
}

// CreateECPart returns 404, not 403, when {userId} isn't the caller.
func CreateECPart(repo repository.ECPartRepository, er repoapi.ECPart) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authz.IsOwner(r.Context(), r.PathValue("userId")) {
			problem.NotFound(w, "resource not found")
			return
		}

		p, ok := decodeECPartInput(w, r)
		if !ok {
			return
		}
		p.ID = uuid.NewString()

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.ECPartID, p.ID)
			problem.Internal(w, "failed to create EC part")
			return
		}

		created, err := repo.Create(r.Context(), p)
		if errors.Is(err, repository.ErrAlreadyExists) {
			problem.Conflict(w, "EC part already exists")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("creating EC part", log.Error, err, log.ECPartID, p.ID)
			problem.Internal(w, "failed to create EC part")
			return
		}

		out, err := er.ToAPI(r.Context(), *created, true, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping EC part to API", log.Error, err, log.ECPartID, created.ID)
			problem.Internal(w, "failed to create EC part")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateECPart returns 404 when {userId} isn't the caller or the EC part
// doesn't exist.
func UpdateECPart(repo repository.ECPartRepository, er repoapi.ECPart) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("ecPartId")

		if !authz.IsOwner(r.Context(), r.PathValue("userId")) {
			problem.NotFound(w, "resource not found")
			return
		}

		p, ok := decodeECPartInput(w, r)
		if !ok {
			return
		}
		p.ID = id

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to update EC part")
			return
		}

		updated, err := repo.Update(r.Context(), p)
		if handleMutationError(w, r, err, log.ECPartID, id) {
			return
		}

		out, err := er.ToAPI(r.Context(), *updated, true, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping EC part to API", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to update EC part")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// SetECPartImage returns a presigned PUT URL for the part's image. It
// presigns before recording the new path, and deletes the previous object
// before the pointer moves, as in [SetSwitchImage]. Each URL counts against
// the daily upload limit.
func SetECPartImage(repo repository.ECPartRepository, images repository.ECPartImageStore, uploads *uploadlimit.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("ecPartId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.SetECPartImageJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		if !writeLookupErrors(w, lookup.ValidateImageContentType(r.Context(), in.ContentType)) {
			return
		}

		p, err := repo.Get(r.Context(), ownerID, id)
		if handleMutationError(w, r, err, log.ECPartID, id) {
			return
		}

		if reserveUpload(w, r, uploads, log.ECPartID, id) {
			return
		}

		key, err := repository.NewECPartImageKey(r.Context(), id, uuid.NewString())
		if err != nil {
			log.FromContext(r.Context()).Error("building EC part image key", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to set EC part image")
			return
		}

		uploadURL, err := images.PresignPut(r.Context(), key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(r.Context()).Error("presigning EC part image upload", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to set EC part image")
			return
		}

		if p.ImagePath != nil {
			if err := images.Delete(r.Context(), *p.ImagePath); err != nil {
				log.FromContext(r.Context()).Error("deleting previous EC part image object", log.Error, err, log.ECPartID, id)
				problem.Internal(w, "failed to set EC part image")
				return
			}
		}

		err = repo.SetImagePath(r.Context(), id, key)
		if handleMutationError(w, r, err, log.ECPartID, id) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(api.ImageUpload{UploadUrl: uploadURL})
	}
}

// DeleteECPartImage deletes the object before the record, and returns 204
// for a part with no image.
func DeleteECPartImage(repo repository.ECPartRepository, images repository.ECPartImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("ecPartId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		p, err := repo.Get(r.Context(), ownerID, id)
		if handleMutationError(w, r, err, log.ECPartID, id) {
			return
		}

		if p.ImagePath == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := images.Delete(r.Context(), *p.ImagePath); err != nil {
			log.FromContext(r.Context()).Error("deleting EC part image object", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to delete EC part image")
			return
		}

		_, err = repo.ClearImagePath(r.Context(), id)
		if handleClearImageError(w, r, err, log.ECPartID, id) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// DeleteECPart returns 404 for another user's part and applies the
// on_delete query param (default block) per [cascadedelete.DeleteECPart].
func DeleteECPart(
	ecPartRepo repository.ECPartRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	ecPartImages repository.ECPartImageStore,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("ecPartId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		onDelete, ok := cascadedelete.ParseOnDelete(r.URL.Query().Get("on_delete"))
		if !ok {
			problem.BadRequest(w, "on_delete must be block or cascade")
			return
		}

		result, err := cascadedelete.DeleteECPart(r.Context(), ecPartRepo, buildRepo, buildImages, ecPartImages, ownerID, id, onDelete)
		if blocked, ok := errors.AsType[*cascadedelete.BlockedError](err); ok {
			problem.StillReferenced(w, "EC part is still used by one or more builds", blocked.BuildIDs)
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("deleting EC part", log.Error, err, log.ECPartID, id)
			problem.Internal(w, "failed to delete EC part")
			return
		}

		if onDelete == cascadedelete.OnDeleteCascade {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(api.CascadeDeleteResult{DeletedBuildIds: result.DeletedBuildIDs})
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
