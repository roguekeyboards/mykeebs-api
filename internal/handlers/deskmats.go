package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/deskmatdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/deskmatrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/ownerprefs"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

// ListDeskmats returns a handler for GET /v1/users/{userId}/deskmats.
func ListDeskmats(repo repository.DeskmatRepository, dr repoapi.Deskmat) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		limit := parseListLimit(r)
		cursor := r.URL.Query().Get("cursor")

		visibilities := authz.ReadableVisibilities(r.Context(), ownerID)

		deskmats, nextCursor, err := repo.List(r.Context(), ownerID, visibilities, limit, cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			problem.BadRequest(w, "invalid pagination cursor; restart from the first page")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("listing deskmats", log.Error, err)
			problem.Internal(w, "failed to list deskmats")
			return
		}

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err)
			problem.Internal(w, "failed to list deskmats")
			return
		}

		items := make([]api.Deskmat, len(deskmats))
		errs := make([]error, len(deskmats))

		ctx := r.Context()
		isOwner := authz.IsOwner(ctx, ownerID)
		showPrice := ownerPrefs.ShowPriceSummary(isOwner)
		var wg sync.WaitGroup
		for i, dm := range deskmats {
			wg.Go(func() {
				item, err := dr.ToAPI(ctx, dm, isOwner, ownerPrefs)
				if err != nil {
					errs[i] = fmt.Errorf("mapping deskmat %q to API: %w", dm.ID, err)
					return
				}
				if !showPrice {
					dr.StripPrices(&item)
				}
				items[i] = item
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(r.Context()).Error("mapping deskmats to API", log.Error, err)
			problem.Internal(w, "failed to list deskmats")
			return
		}

		page := api.DeskmatListPage{Items: &items}
		if nextCursor != "" {
			page.NextCursor = &nextCursor
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(page)
	}
}

// GetDeskmat returns a handler for GET /v1/users/{userId}/deskmats/{deskmatId}.
func GetDeskmat(repo repository.DeskmatRepository, dr repoapi.Deskmat) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("deskmatId")

		dm, err := repo.Get(r.Context(), ownerID, id)
		if errors.Is(err, repository.ErrNotFound) {
			problem.NotFound(w, "resource not found")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("getting deskmat", log.Error, err, log.DeskmatID, id)
			problem.Internal(w, "failed to get deskmat")
			return
		}

		if !authz.CanReadVisibility(r.Context(), ownerID, dm.Visibility) {
			log.DeniedRead(r.Context(), "deskmat", ownerID, string(dm.Visibility), log.DeskmatID, id)
			problem.NotFound(w, "resource not found")
			return
		}

		isOwner := authz.IsOwner(r.Context(), ownerID)
		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.DeskmatID, id)
			problem.Internal(w, "failed to get deskmat")
			return
		}

		out, err := dr.ToAPI(r.Context(), *dm, isOwner, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping deskmat to API", log.Error, err, log.DeskmatID, id)
			problem.Internal(w, "failed to get deskmat")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

func decodeDeskmatInput(
	w http.ResponseWriter, r *http.Request, ownerID string, keycapSetRepo repository.KeycapSetRepository,
) (dm repository.Deskmat, ok bool) {
	ctx := r.Context()

	var in api.DeskmatInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		problem.BadRequest(w, "invalid request body")
		return repository.Deskmat{}, false
	}

	dm = repoapi.Deskmat{}.ToRepo(in)

	if !writeLookupErrors(w, lookup.ValidateDeskmat(ctx, dm)) {
		return repository.Deskmat{}, false
	}
	if !writePurchaseErrors(w, purchasevalidate.DeskmatPurchase(dm.Purchase)) {
		return repository.Deskmat{}, false
	}

	fieldErrs, err := deskmatrefs.ValidateReferences(ctx, ownerID, dm, keycapSetRepo)
	if err != nil {
		log.FromContext(ctx).Error("validating deskmat references", log.Error, err)
		problem.Internal(w, "failed to validate deskmat")
		return repository.Deskmat{}, false
	}
	if !writeDeskmatRefErrors(w, fieldErrs) {
		return repository.Deskmat{}, false
	}

	return dm, true
}

// CreateDeskmat returns a handler for POST /v1/users/{userId}/deskmats.
func CreateDeskmat(repo repository.DeskmatRepository, keycapSetRepo repository.KeycapSetRepository, dr repoapi.Deskmat) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		dm, ok := decodeDeskmatInput(w, r, ownerID, keycapSetRepo)
		if !ok {
			return
		}

		dm.ID = uuid.NewString()

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.DeskmatID, dm.ID)
			problem.Internal(w, "failed to create deskmat")
			return
		}

		created, err := repo.Create(r.Context(), dm)
		if errors.Is(err, repository.ErrAlreadyExists) {
			problem.Conflict(w, "deskmat already exists")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("creating deskmat", log.Error, err, log.DeskmatID, dm.ID)
			problem.Internal(w, "failed to create deskmat")
			return
		}

		out, err := dr.ToAPI(r.Context(), *created, true, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping deskmat to API", log.Error, err, log.DeskmatID, created.ID)
			problem.Internal(w, "failed to create deskmat")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateDeskmat returns a handler for PUT /v1/users/{userId}/deskmats/{deskmatId}.
func UpdateDeskmat(repo repository.DeskmatRepository, keycapSetRepo repository.KeycapSetRepository, publisher imagepublish.Syncer, dr repoapi.Deskmat) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("deskmatId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		dm, ok := decodeDeskmatInput(w, r, ownerID, keycapSetRepo)
		if !ok {
			return
		}

		dm.ID = id

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.DeskmatID, id)
			problem.Internal(w, "failed to update deskmat")
			return
		}

		updated, err := repo.Update(r.Context(), dm)
		if handleMutationError(w, r, err, log.DeskmatID, id) {
			return
		}

		imagepublish.SyncOrLog(r.Context(), publisher, imagepublish.Item{Entity: imagekey.Deskmat, OwnerID: ownerID, ID: id})

		out, err := dr.ToAPI(r.Context(), *updated, true, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping deskmat to API", log.Error, err, log.DeskmatID, updated.ID)
			problem.Internal(w, "failed to update deskmat")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// DeleteDeskmat returns a handler for DELETE /v1/users/{userId}/deskmats/{deskmatId}.
func DeleteDeskmat(repo repository.DeskmatRepository, images repository.DeskmatImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("deskmatId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		if err := deskmatdelete.Delete(r.Context(), repo, images, ownerID, id); err != nil {
			log.FromContext(r.Context()).Error("deleting deskmat", log.Error, err, log.DeskmatID, id)
			problem.Internal(w, "failed to delete deskmat")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// AddDeskmatImage returns a handler for POST /v1/users/{userId}/deskmats/{deskmatId}/images. It
// presigns before recording the image.
func AddDeskmatImage(repo repository.DeskmatRepository, images repository.DeskmatImageStore, uploads *uploadlimit.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		deskmatID := r.PathValue("deskmatId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.CreateDeskmatImageJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		if !writeLookupErrors(w, lookup.ValidateImageContentType(r.Context(), in.ContentType)) {
			return
		}

		dm, err := repo.Get(r.Context(), ownerID, deskmatID)
		if handleMutationError(w, r, err, log.DeskmatID, deskmatID) {
			return
		}

		if galleryFull(w, r, len(dm.Images)) {
			return
		}

		if reserveUpload(w, r, uploads, log.DeskmatID, deskmatID) {
			return
		}

		imageID := uuid.NewString()

		key, err := repository.NewDeskmatImageKey(r.Context(), deskmatID, imageID)
		if err != nil {
			log.FromContext(r.Context()).Error("building deskmat image key", log.Error, err, log.DeskmatID, deskmatID)
			problem.Internal(w, "failed to add deskmat image")
			return
		}

		uploadURL, err := images.PresignPut(r.Context(), key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(r.Context()).Error("presigning deskmat image upload", log.Error, err, log.DeskmatID, deskmatID)
			problem.Internal(w, "failed to add deskmat image")
			return
		}

		err = repo.AddImage(r.Context(), deskmatID, repository.DeskmatImage{ImageID: imageID, Path: key})
		if handleMutationError(w, r, err, log.DeskmatID, deskmatID) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(api.GalleryImageUpload{ImageId: imageID, UploadUrl: uploadURL})
	}
}

// ReorderDeskmatImages returns a handler for PUT /v1/users/{userId}/deskmats/{deskmatId}/images.
func ReorderDeskmatImages(repo repository.DeskmatRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		deskmatID := r.PathValue("deskmatId")

		if !authz.IsOwner(r.Context(), r.PathValue("userId")) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.ReorderDeskmatImagesJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		err := repo.ReorderImages(r.Context(), deskmatID, in.ImageIds)
		if handleReorderImagesError(w, r, err, log.DeskmatID, deskmatID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// DeleteDeskmatImage returns a handler for DELETE
// /v1/users/{userId}/deskmats/{deskmatId}/images/{imageId}. It deletes the object before the
// record.
func DeleteDeskmatImage(repo repository.DeskmatRepository, images repository.DeskmatImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		deskmatID := r.PathValue("deskmatId")
		imageID := r.PathValue("imageId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		dm, err := repo.Get(r.Context(), ownerID, deskmatID)
		if handleMutationError(w, r, err, log.DeskmatID, deskmatID) {
			return
		}

		entry, ok := dm.Images[imageID]
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := images.Delete(r.Context(), entry.Path); err != nil {
			log.FromContext(r.Context()).Error("deleting deskmat image object", log.Error, err, log.DeskmatID, deskmatID)
			problem.Internal(w, "failed to delete deskmat image")
			return
		}

		_, err = repo.DeleteImage(r.Context(), deskmatID, imageID)
		if handleClearImageError(w, r, err, log.DeskmatID, deskmatID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
