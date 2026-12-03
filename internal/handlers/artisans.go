package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/artisanrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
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

// ListArtisans lists the {userId} owner's artisans the caller may read, per
// [authz.ReadableVisibilities]. Prices follow
// [repository.ProfilePreferences.ShowPriceSummary].
func ListArtisans(repo repository.ArtisanRepository, buildRepo repository.BuildRepository, ar repoapi.Artisan) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		limit := parseListLimit(r)
		cursor := r.URL.Query().Get("cursor")
		keycapSetID := r.URL.Query().Get("keycap_set_id")

		visibilities := authz.ReadableVisibilities(r.Context(), ownerID)

		artisans, nextCursor, err := repo.List(r.Context(), ownerID, visibilities, keycapSetID, limit, cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			problem.BadRequest(w, "invalid pagination cursor; restart from the first page")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("listing artisans", log.Error, err)
			problem.Internal(w, "failed to list artisans")
			return
		}

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err)
			problem.Internal(w, "failed to list artisans")
			return
		}

		usage, err := availability.Load(r.Context(), buildRepo, ownerID)
		if err != nil {
			log.FromContext(r.Context()).Error("loading build usage", log.Error, err)
			problem.Internal(w, "failed to list artisans")
			return
		}

		items := make([]api.Artisan, len(artisans))
		errs := make([]error, len(artisans))

		ctx := r.Context()
		isOwner := authz.IsOwner(ctx, ownerID)
		showPrice := ownerPrefs.ShowPriceSummary(isOwner)
		var wg sync.WaitGroup
		for i, a := range artisans {
			wg.Go(func() {
				item, err := ar.ToAPI(ctx, a, isOwner, ownerPrefs, usage)
				if err != nil {
					errs[i] = fmt.Errorf("mapping artisan %q to API: %w", a.ID, err)
					return
				}
				if !showPrice {
					ar.StripPrices(&item)
				}
				items[i] = item
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(r.Context()).Error("mapping artisans to API", log.Error, err)
			problem.Internal(w, "failed to list artisans")
			return
		}

		page := api.ArtisanListPage{Items: &items}
		if nextCursor != "" {
			page.NextCursor = &nextCursor
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(page)
	}
}

// GetArtisan returns 404, not 403, for an artisan the caller can't read, so
// its existence isn't revealed.
func GetArtisan(repo repository.ArtisanRepository, buildRepo repository.BuildRepository, ar repoapi.Artisan) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("artisanId")

		a, err := repo.Get(r.Context(), ownerID, id)
		if errors.Is(err, repository.ErrNotFound) {
			problem.NotFound(w, "resource not found")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("getting artisan", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to get artisan")
			return
		}

		if !authz.CanReadVisibility(r.Context(), ownerID, a.Visibility) {
			log.DeniedRead(r.Context(), "artisan", ownerID, string(a.Visibility), log.ArtisanID, id)
			problem.NotFound(w, "resource not found")
			return
		}

		isOwner := authz.IsOwner(r.Context(), ownerID)
		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to get artisan")
			return
		}

		usage, err := availability.Load(r.Context(), buildRepo, ownerID)
		if err != nil {
			log.FromContext(r.Context()).Error("loading build usage", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to get artisan")
			return
		}

		out, err := ar.ToAPI(r.Context(), *a, isOwner, ownerPrefs, usage)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping artisan to API", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to get artisan")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// decodeArtisanInput writes the error response itself when the body is
// invalid.
func decodeArtisanInput(
	ctx context.Context, w http.ResponseWriter, r *http.Request, ownerID string, keycapSetRepo repository.KeycapSetRepository,
) (a repository.Artisan, ok bool) {
	var in api.ArtisanInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		problem.BadRequest(w, "invalid request body")
		return repository.Artisan{}, false
	}

	a = repoapi.Artisan{}.ToRepo(in)

	if !writeLookupErrors(w, lookup.ValidateArtisan(ctx, a)) {
		return repository.Artisan{}, false
	}
	if !writePurchaseErrors(w, purchasevalidate.ArtisanPurchase(a.Purchase)) {
		return repository.Artisan{}, false
	}

	fieldErrs, err := artisanrefs.ValidateReferences(ctx, ownerID, a, keycapSetRepo)
	if err != nil {
		log.FromContext(ctx).Error("validating artisan references", log.Error, err)
		problem.Internal(w, "failed to validate artisan")
		return repository.Artisan{}, false
	}
	if !writeReferenceErrors(w, fieldErrs) {
		return repository.Artisan{}, false
	}

	return a, true
}

// CreateArtisan returns 404, not 403, when {userId} isn't the caller.
func CreateArtisan(repo repository.ArtisanRepository, keycapSetRepo repository.KeycapSetRepository, ar repoapi.Artisan) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		a, ok := decodeArtisanInput(r.Context(), w, r, ownerID, keycapSetRepo)
		if !ok {
			return
		}

		a.ID = uuid.NewString()

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.ArtisanID, a.ID)
			problem.Internal(w, "failed to create artisan")
			return
		}

		created, err := repo.Create(r.Context(), a)
		if errors.Is(err, repository.ErrAlreadyExists) {
			problem.Conflict(w, "artisan already exists")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("creating artisan", log.Error, err, log.ArtisanID, a.ID)
			problem.Internal(w, "failed to create artisan")
			return
		}

		out, err := ar.ToAPI(r.Context(), *created, true, ownerPrefs, availability.Usage{})
		if err != nil {
			log.FromContext(r.Context()).Error("mapping artisan to API", log.Error, err, log.ArtisanID, created.ID)
			problem.Internal(w, "failed to create artisan")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateArtisan returns 404 when {userId} isn't the caller or the artisan
// doesn't exist.
func UpdateArtisan(
	repo repository.ArtisanRepository, keycapSetRepo repository.KeycapSetRepository, buildRepo repository.BuildRepository, ar repoapi.Artisan,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("artisanId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		a, ok := decodeArtisanInput(r.Context(), w, r, ownerID, keycapSetRepo)
		if !ok {
			return
		}

		a.ID = id

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to update artisan")
			return
		}

		usage, err := availability.Load(r.Context(), buildRepo, ownerID)
		if err != nil {
			log.FromContext(r.Context()).Error("loading build usage", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to update artisan")
			return
		}

		updated, err := repo.Update(r.Context(), a)
		if handleMutationError(w, r, err, log.ArtisanID, id) {
			return
		}

		out, err := ar.ToAPI(r.Context(), *updated, true, ownerPrefs, usage)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping artisan to API", log.Error, err, log.ArtisanID, updated.ID)
			problem.Internal(w, "failed to update artisan")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// DeleteArtisan returns 404 for another user's artisan and applies the
// on_delete query param (default block) per [cascadedelete.DeleteArtisan].
func DeleteArtisan(
	artisanRepo repository.ArtisanRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	artisanImages repository.ArtisanImageStore,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("artisanId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		onDelete, ok := cascadedelete.ParseOnDelete(r.URL.Query().Get("on_delete"))
		if !ok {
			problem.BadRequest(w, "on_delete must be block or cascade")
			return
		}

		result, err := cascadedelete.DeleteArtisan(r.Context(), artisanRepo, buildRepo, buildImages, artisanImages, ownerID, id, onDelete)
		if blocked, ok := errors.AsType[*cascadedelete.BlockedError](err); ok {
			problem.StillReferenced(w, "artisan is still used by one or more builds", blocked.BuildIDs)
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("deleting artisan", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to delete artisan")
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

// SetArtisanImage returns a presigned PUT URL for the image. It presigns
// before recording the new path, and deletes the previous object before the
// pointer moves, as in [SetSwitchImage]. Each URL counts against the daily
// upload limit.
func SetArtisanImage(repo repository.ArtisanRepository, images repository.ArtisanImageStore, uploads *uploadlimit.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("artisanId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.SetArtisanImageJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		if !writeLookupErrors(w, lookup.ValidateImageContentType(r.Context(), in.ContentType)) {
			return
		}

		a, err := repo.Get(r.Context(), ownerID, id)
		if handleMutationError(w, r, err, log.ArtisanID, id) {
			return
		}

		if reserveUpload(w, r, uploads, log.ArtisanID, id) {
			return
		}

		key, err := repository.NewArtisanImageKey(r.Context(), id, uuid.NewString())
		if err != nil {
			log.FromContext(r.Context()).Error("building artisan image key", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to set artisan image")
			return
		}

		uploadURL, err := images.PresignPut(r.Context(), key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(r.Context()).Error("presigning artisan image upload", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to set artisan image")
			return
		}

		if a.ImagePath != nil {
			if err := images.Delete(r.Context(), *a.ImagePath); err != nil {
				log.FromContext(r.Context()).Error("deleting previous artisan image object", log.Error, err, log.ArtisanID, id)
				problem.Internal(w, "failed to set artisan image")
				return
			}
		}

		err = repo.SetImagePath(r.Context(), id, key)
		if handleMutationError(w, r, err, log.ArtisanID, id) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(api.ImageUpload{UploadUrl: uploadURL})
	}
}

// DeleteArtisanImage deletes the object before the record, and returns 204
// for an artisan with no image.
func DeleteArtisanImage(repo repository.ArtisanRepository, images repository.ArtisanImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("artisanId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		a, err := repo.Get(r.Context(), ownerID, id)
		if handleMutationError(w, r, err, log.ArtisanID, id) {
			return
		}

		if a.ImagePath == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := images.Delete(r.Context(), *a.ImagePath); err != nil {
			log.FromContext(r.Context()).Error("deleting artisan image object", log.Error, err, log.ArtisanID, id)
			problem.Internal(w, "failed to delete artisan image")
			return
		}

		_, err = repo.ClearImagePath(r.Context(), id)
		if handleClearImageError(w, r, err, log.ArtisanID, id) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
