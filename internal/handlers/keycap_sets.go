package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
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

// ListKeycapSets returns a handler for GET /v1/users/{userId}/keycap-sets.
func ListKeycapSets(repo repository.KeycapSetRepository, buildRepo repository.BuildRepository, kr repoapi.KeycapSet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		limit := parseListLimit(r)
		cursor := r.URL.Query().Get("cursor")

		visibilities := authz.ReadableVisibilities(r.Context(), ownerID)

		sets, nextCursor, err := repo.List(r.Context(), ownerID, visibilities, limit, cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			problem.BadRequest(w, "invalid pagination cursor; restart from the first page")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("listing keycap sets", log.Error, err)
			problem.Internal(w, "failed to list keycap sets")
			return
		}

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err)
			problem.Internal(w, "failed to list keycap sets")
			return
		}

		usage, err := availability.Load(r.Context(), buildRepo, ownerID)
		if err != nil {
			log.FromContext(r.Context()).Error("loading build usage", log.Error, err)
			problem.Internal(w, "failed to list keycap sets")
			return
		}

		items := make([]api.KeycapSet, len(sets))
		errs := make([]error, len(sets))

		ctx := r.Context()
		isOwner := authz.IsOwner(ctx, ownerID)
		showPrice := ownerPrefs.ShowPriceSummary(isOwner)
		var wg sync.WaitGroup
		for i, ks := range sets {
			wg.Go(func() {
				item, err := kr.ToAPI(ctx, ks, isOwner, ownerPrefs, usage)
				if err != nil {
					errs[i] = fmt.Errorf("mapping keycap set %q to API: %w", ks.ID, err)
					return
				}
				if !showPrice {
					kr.StripPrices(&item)
				}
				items[i] = item
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(r.Context()).Error("mapping keycap sets to API", log.Error, err)
			problem.Internal(w, "failed to list keycap sets")
			return
		}

		page := api.KeycapSetListPage{Items: &items}
		if nextCursor != "" {
			page.NextCursor = &nextCursor
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(page)
	}
}

// GetKeycapSet returns a handler for GET /v1/users/{userId}/keycap-sets/{keycapSetId}.
func GetKeycapSet(repo repository.KeycapSetRepository, buildRepo repository.BuildRepository, kr repoapi.KeycapSet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("keycapSetId")

		ks, err := repo.Get(r.Context(), ownerID, id)
		if errors.Is(err, repository.ErrNotFound) {
			problem.NotFound(w, "resource not found")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("getting keycap set", log.Error, err, log.KeycapSetID, id)
			problem.Internal(w, "failed to get keycap set")
			return
		}

		if !authz.CanReadVisibility(r.Context(), ownerID, ks.Visibility) {
			log.DeniedRead(r.Context(), "keycap set", ownerID, string(ks.Visibility), log.KeycapSetID, id)
			problem.NotFound(w, "resource not found")
			return
		}

		isOwner := authz.IsOwner(r.Context(), ownerID)
		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.KeycapSetID, id)
			problem.Internal(w, "failed to get keycap set")
			return
		}

		usage, err := availability.Load(r.Context(), buildRepo, ownerID)
		if err != nil {
			log.FromContext(r.Context()).Error("loading build usage", log.Error, err, log.KeycapSetID, id)
			problem.Internal(w, "failed to get keycap set")
			return
		}

		out, err := kr.ToAPI(r.Context(), *ks, isOwner, ownerPrefs, usage)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping keycap set to API", log.Error, err, log.KeycapSetID, id)
			problem.Internal(w, "failed to get keycap set")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

func decodeKeycapSetInput(w http.ResponseWriter, r *http.Request) (ks repository.KeycapSet, ok bool) {
	var in api.KeycapSetInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		problem.BadRequest(w, "invalid request body")
		return repository.KeycapSet{}, false
	}

	ks = repoapi.KeycapSet{}.ToRepo(in)

	if !writeLookupErrors(w, lookup.ValidateKeycapSet(r.Context(), ks)) {
		return repository.KeycapSet{}, false
	}

	return ks, true
}

// CreateKeycapSet returns a handler for POST /v1/users/{userId}/keycap-sets.
func CreateKeycapSet(keycapSetRepo repository.KeycapSetRepository, kr repoapi.KeycapSet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		ks, ok := decodeKeycapSetInput(w, r)
		if !ok {
			return
		}

		ks.ID = uuid.NewString()

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.KeycapSetID, ks.ID)
			problem.Internal(w, "failed to create keycap set")
			return
		}

		created, err := keycapSetRepo.Create(r.Context(), ks)
		if errors.Is(err, repository.ErrAlreadyExists) {
			problem.Conflict(w, "keycap set already exists")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("creating keycap set", log.Error, err, log.KeycapSetID, ks.ID)
			problem.Internal(w, "failed to create keycap set")
			return
		}

		// No build can use a set that didn't exist until now.
		out, err := kr.ToAPI(r.Context(), *created, true, ownerPrefs, availability.Usage{})
		if err != nil {
			log.FromContext(r.Context()).Error("mapping keycap set to API", log.Error, err, log.KeycapSetID, created.ID)
			problem.Internal(w, "failed to create keycap set")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateKeycapSet returns a handler for PUT /v1/users/{userId}/keycap-sets/{keycapSetId}.
func UpdateKeycapSet(keycapSetRepo repository.KeycapSetRepository, buildRepo repository.BuildRepository, publisher imagepublish.Syncer, kr repoapi.KeycapSet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("keycapSetId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		ks, ok := decodeKeycapSetInput(w, r)
		if !ok {
			return
		}

		ks.ID = id

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.KeycapSetID, ks.ID)
			problem.Internal(w, "failed to update keycap set")
			return
		}

		usage, err := availability.Load(r.Context(), buildRepo, ownerID)
		if err != nil {
			log.FromContext(r.Context()).Error("loading build usage", log.Error, err, log.KeycapSetID, ks.ID)
			problem.Internal(w, "failed to update keycap set")
			return
		}

		updated, err := keycapSetRepo.Update(r.Context(), ks)
		if handleMutationError(w, r, err, log.KeycapSetID, id) {
			return
		}

		imagepublish.SyncOrLog(r.Context(), publisher, imagepublish.Item{Entity: imagekey.KeycapKit, OwnerID: ownerID, ID: id})

		out, err := kr.ToAPI(r.Context(), *updated, true, ownerPrefs, usage)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping keycap set to API", log.Error, err, log.KeycapSetID, updated.ID)
			problem.Internal(w, "failed to update keycap set")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// DeleteKeycapSet returns a handler for DELETE /v1/users/{userId}/keycap-sets/{keycapSetId}.
func DeleteKeycapSet(
	keycapSetRepo repository.KeycapSetRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	images repository.KeycapKitImageStore,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("keycapSetId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		onDelete, ok := cascadedelete.ParseOnDelete(r.URL.Query().Get("on_delete"))
		if !ok {
			problem.BadRequest(w, "on_delete must be block or cascade")
			return
		}

		result, err := cascadedelete.DeleteKeycapSet(r.Context(), keycapSetRepo, buildRepo, buildImages, images, ownerID, id, onDelete)
		if blocked, ok := errors.AsType[*cascadedelete.BlockedError](err); ok {
			problem.StillReferenced(w, "keycap set is still referenced by one or more builds", blocked.BuildIDs)
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("deleting keycap set", log.Error, err, log.KeycapSetID, id)
			problem.Internal(w, "failed to delete keycap set")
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

// CreateKeycapKit returns a handler for POST /v1/users/{userId}/keycap-sets/{keycapSetId}/kits.
func CreateKeycapKit(keycapSetRepo repository.KeycapSetRepository, kr repoapi.KeycapSet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		setID := r.PathValue("keycapSetId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.KeycapKitInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		kit := kr.KitToRepo(in)

		if !writeLookupErrors(w, lookup.ValidateKeycapKit(r.Context(), kit)) {
			return
		}
		if !writePurchaseErrors(w, purchasevalidate.KeycapKitPurchase(kit.Purchase)) {
			return
		}

		kit.KitID = uuid.NewString()

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, kit.KitID)
			problem.Internal(w, "failed to add kit")
			return
		}

		created, err := keycapSetRepo.AddKit(r.Context(), setID, kit, in.Primary)
		if handleMutationError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kit.KitID) {
			return
		}

		out, err := kr.KitToAPI(r.Context(), *created, true, ownerPrefs, false)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping keycap kit to API", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, created.KitID)
			problem.Internal(w, "failed to add kit")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateKeycapKit returns a handler for PUT
// /v1/users/{userId}/keycap-sets/{keycapSetId}/kits/{kitId}.
func UpdateKeycapKit(keycapSetRepo repository.KeycapSetRepository, kr repoapi.KeycapSet) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		setID := r.PathValue("keycapSetId")
		kitID := r.PathValue("kitId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.KeycapKitInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		kit := kr.KitToRepo(in)

		if !writeLookupErrors(w, lookup.ValidateKeycapKit(r.Context(), kit)) {
			return
		}
		if !writePurchaseErrors(w, purchasevalidate.KeycapKitPurchase(kit.Purchase)) {
			return
		}

		kit.KitID = kitID

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, kit.KitID)
			problem.Internal(w, "failed to update kit")
			return
		}

		updated, err := keycapSetRepo.UpdateKit(r.Context(), setID, kit, in.Primary)
		if handleMutationError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
			return
		}

		out, err := kr.KitToAPI(r.Context(), *updated, true, ownerPrefs, false)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping keycap kit to API", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, updated.KitID)
			problem.Internal(w, "failed to update kit")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// DeleteKeycapKit returns a handler for DELETE
// /v1/users/{userId}/keycap-sets/{keycapSetId}/kits/{kitId}.
func DeleteKeycapKit(
	keycapSetRepo repository.KeycapSetRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	images repository.KeycapKitImageStore,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		setID := r.PathValue("keycapSetId")
		kitID := r.PathValue("kitId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		onDelete, ok := cascadedelete.ParseOnDelete(r.URL.Query().Get("on_delete"))
		if !ok {
			problem.BadRequest(w, "on_delete must be block or cascade")
			return
		}

		result, err := cascadedelete.DeleteKeycapKit(r.Context(), keycapSetRepo, buildRepo, buildImages, images, ownerID, setID, kitID, onDelete)
		if blocked, ok := errors.AsType[*cascadedelete.BlockedError](err); ok {
			problem.StillReferenced(w, "keycap kit is still referenced by one or more builds", blocked.BuildIDs)
			return
		}
		if handleMutationError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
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

// SetKeycapKitImage returns a handler for POST
// /v1/users/{userId}/keycap-sets/{keycapSetId}/kits/{kitId}/image. It orders its writes as
// [SetSwitchImage] does.
func SetKeycapKitImage(keycapSetRepo repository.KeycapSetRepository, images repository.KeycapKitImageStore, uploads *uploadlimit.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		setID := r.PathValue("keycapSetId")
		kitID := r.PathValue("kitId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.SetKeycapKitImageJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		if !writeLookupErrors(w, lookup.ValidateImageContentType(r.Context(), in.ContentType)) {
			return
		}

		ks, err := keycapSetRepo.Get(r.Context(), ownerID, setID)
		if handleMutationError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
			return
		}

		kit, ok := ks.Kits[kitID]
		if !ok {
			problem.NotFound(w, "resource not found")
			return
		}

		if reserveUpload(w, r, uploads, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
			return
		}

		key, err := repository.NewKeycapKitImageKey(r.Context(), setID, kitID, uuid.NewString())
		if err != nil {
			log.FromContext(r.Context()).Error("building keycap kit image key", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, kitID)
			problem.Internal(w, "failed to set kit image")
			return
		}

		uploadURL, err := images.PresignPut(r.Context(), key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(r.Context()).Error("presigning keycap kit image upload", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, kitID)
			problem.Internal(w, "failed to set kit image")
			return
		}

		if kit.ImagePath != nil {
			if err := images.Delete(r.Context(), *kit.ImagePath); err != nil {
				log.FromContext(r.Context()).Error("deleting previous keycap kit image object", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, kitID)
				problem.Internal(w, "failed to set kit image")
				return
			}
		}

		err = keycapSetRepo.SetKitImagePath(r.Context(), setID, kitID, key)
		if handleMutationError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(api.ImageUpload{UploadUrl: uploadURL})
	}
}

// DeleteKeycapKitImage returns a handler for DELETE
// /v1/users/{userId}/keycap-sets/{keycapSetId}/kits/{kitId}/image. It deletes the object before the
// record.
func DeleteKeycapKitImage(keycapSetRepo repository.KeycapSetRepository, images repository.KeycapKitImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		setID := r.PathValue("keycapSetId")
		kitID := r.PathValue("kitId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		ks, err := keycapSetRepo.Get(r.Context(), ownerID, setID)
		if handleMutationError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
			return
		}

		kit, ok := ks.Kits[kitID]
		if !ok {
			problem.NotFound(w, "resource not found")
			return
		}

		if kit.ImagePath == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := images.Delete(r.Context(), *kit.ImagePath); err != nil {
			log.FromContext(r.Context()).Error("deleting keycap kit image object", log.Error, err, log.KeycapSetID, setID, log.KeycapKitID, kitID)
			problem.Internal(w, "failed to delete kit image")
			return
		}

		_, err = keycapSetRepo.ClearKitImagePath(r.Context(), setID, kitID)
		if handleClearImageError(w, r, err, log.KeycapSetID, setID, log.KeycapKitID, kitID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
