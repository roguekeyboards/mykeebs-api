package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/builddelete"
	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/ownerprefs"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

func validateBuildReferences(
	ctx context.Context, w http.ResponseWriter, ownerID string, b repository.Build,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
) (ok bool) {
	fieldErrs, err := buildrefs.ValidateReferences(ctx, ownerID, b, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo)
	if err != nil {
		log.FromContext(ctx).Error("validating build references", log.Error, err)
		problem.Internal(w, "failed to validate build")
		return false
	}

	return writeBuildRefErrors(w, fieldErrs)
}

// ListBuilds returns a handler for GET /v1/users/{userId}/builds.
func ListBuilds(
	repo repository.BuildRepository,
	br repoapi.Build,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		limit := parseListLimit(r)
		cursor := r.URL.Query().Get("cursor")
		keyboardID := r.URL.Query().Get("keyboard_id")

		visibilities := authz.ReadableVisibilities(r.Context(), ownerID)

		builds, nextCursor, err := repo.List(r.Context(), ownerID, visibilities, keyboardID, limit, cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			problem.BadRequest(w, "invalid pagination cursor; restart from the first page")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("listing builds", log.Error, err)
			problem.Internal(w, "failed to list builds")
			return
		}

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err)
			problem.Internal(w, "failed to list builds")
			return
		}

		items := make([]api.Build, len(builds))
		errs := make([]error, len(builds))

		ctx := r.Context()
		isOwner := authz.IsOwner(ctx, ownerID)
		showPrice := ownerPrefs.ShowPriceSummary(isOwner)
		var wg sync.WaitGroup
		for i, b := range builds {
			wg.Go(func() {
				item, err := br.ToAPI(ctx, b, isOwner, ownerPrefs)
				if err != nil {
					errs[i] = fmt.Errorf("mapping build %q to API: %w", b.ID, err)
					return
				}
				if !showPrice {
					br.StripPrices(&item)
				}
				items[i] = item
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(r.Context()).Error("mapping builds to API", log.Error, err)
			problem.Internal(w, "failed to list builds")
			return
		}

		page := api.BuildListPage{Items: &items}
		if nextCursor != "" {
			page.NextCursor = &nextCursor
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(page)
	}
}

// GetBuild returns a handler for GET /v1/users/{userId}/builds/{buildId}.
func GetBuild(
	repo repository.BuildRepository,
	br repoapi.Build,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("buildId")

		b, err := repo.Get(r.Context(), ownerID, id)
		if errors.Is(err, repository.ErrNotFound) {
			problem.NotFound(w, "resource not found")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("getting build", log.Error, err, log.BuildID, id)
			problem.Internal(w, "failed to get build")
			return
		}

		if !authz.CanReadVisibility(r.Context(), ownerID, b.Visibility) {
			log.DeniedRead(r.Context(), "build", ownerID, string(b.Visibility), log.BuildID, id)
			problem.NotFound(w, "resource not found")
			return
		}

		isOwner := authz.IsOwner(r.Context(), ownerID)
		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.BuildID, id)
			problem.Internal(w, "failed to get build")
			return
		}

		out, err := br.ToAPI(r.Context(), *b, isOwner, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping build to API", log.Error, err, log.BuildID, id)
			problem.Internal(w, "failed to get build")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// CreateBuild returns a handler for POST /v1/users/{userId}/builds.
func CreateBuild(
	buildRepo repository.BuildRepository,
	br repoapi.Build,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.BuildInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		b := br.ToRepo(in)

		if !writeLookupErrors(w, lookup.ValidateBuild(r.Context(), b)) {
			return
		}

		if !validateBuildReferences(r.Context(), w, ownerID, b, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo) {
			return
		}

		b.ID = uuid.NewString()

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.BuildID, b.ID)
			problem.Internal(w, "failed to create build")
			return
		}

		created, err := buildRepo.Create(r.Context(), b)
		if errors.Is(err, repository.ErrAlreadyExists) {
			problem.Conflict(w, "build already exists")
			return
		}
		if errors.Is(err, repository.ErrMutationConflict) {
			log.FromContext(r.Context()).Warn("mutation conflict creating build", log.BuildID, b.ID)
			problem.Conflict(w, "the resource is being modified concurrently, please retry")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("creating build", log.Error, err, log.BuildID, b.ID)
			problem.Internal(w, "failed to create build")
			return
		}

		out, err := br.ToAPI(r.Context(), *created, true, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping build to API", log.Error, err, log.BuildID, created.ID)
			problem.Internal(w, "failed to create build")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateBuild returns a handler for PUT /v1/users/{userId}/builds/{buildId}.
func UpdateBuild(
	buildRepo repository.BuildRepository,
	publisher imagepublish.Syncer,
	br repoapi.Build,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("buildId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.BuildInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		b := br.ToRepo(in)

		if !writeLookupErrors(w, lookup.ValidateBuild(r.Context(), b)) {
			return
		}

		if !validateBuildReferences(r.Context(), w, ownerID, b, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo) {
			return
		}

		b.ID = id

		ownerPrefs, err := ownerprefs.Get(r.Context())
		if err != nil {
			log.FromContext(r.Context()).Error("getting owner preferences", log.Error, err, log.BuildID, b.ID)
			problem.Internal(w, "failed to update build")
			return
		}

		updated, err := buildRepo.Update(r.Context(), b)
		if handleTransactionError(w, r, err, log.BuildID, id) {
			return
		}

		imagepublish.SyncOrLog(r.Context(), publisher, imagepublish.Item{Entity: imagekey.Build, OwnerID: ownerID, ID: id})

		out, err := br.ToAPI(r.Context(), *updated, true, ownerPrefs)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping build to API", log.Error, err, log.BuildID, updated.ID)
			problem.Internal(w, "failed to update build")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// AddBuildImage returns a handler for POST /v1/users/{userId}/builds/{buildId}/images. It presigns
// before recording the image.
func AddBuildImage(buildRepo repository.BuildRepository, images repository.BuildImageStore, uploads *uploadlimit.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		buildID := r.PathValue("buildId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.CreateBuildImageJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		if !writeLookupErrors(w, lookup.ValidateImageContentType(r.Context(), in.ContentType)) {
			return
		}

		b, err := buildRepo.Get(r.Context(), ownerID, buildID)
		if handleMutationError(w, r, err, log.BuildID, buildID) {
			return
		}

		if galleryFull(w, r, len(b.Images)) {
			return
		}

		if reserveUpload(w, r, uploads, log.BuildID, buildID) {
			return
		}

		imageID := uuid.NewString()

		key, err := repository.NewBuildImageKey(r.Context(), buildID, imageID)
		if err != nil {
			log.FromContext(r.Context()).Error("building build image key", log.Error, err, log.BuildID, buildID)
			problem.Internal(w, "failed to add build image")
			return
		}

		uploadURL, err := images.PresignPut(r.Context(), key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(r.Context()).Error("presigning build image upload", log.Error, err, log.BuildID, buildID)
			problem.Internal(w, "failed to add build image")
			return
		}

		err = buildRepo.AddImage(r.Context(), buildID, repository.BuildImage{ImageID: imageID, Path: key})
		if handleMutationError(w, r, err, log.BuildID, buildID) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(api.GalleryImageUpload{ImageId: imageID, UploadUrl: uploadURL})
	}
}

// ReorderBuildImages returns a handler for PUT /v1/users/{userId}/builds/{buildId}/images.
func ReorderBuildImages(buildRepo repository.BuildRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		buildID := r.PathValue("buildId")

		if !authz.IsOwner(r.Context(), r.PathValue("userId")) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.ReorderBuildImagesJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		err := buildRepo.ReorderImages(r.Context(), buildID, in.ImageIds)
		if handleReorderImagesError(w, r, err, log.BuildID, buildID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// DeleteBuildImage returns a handler for DELETE
// /v1/users/{userId}/builds/{buildId}/images/{imageId}. It deletes the object before the record.
func DeleteBuildImage(buildRepo repository.BuildRepository, images repository.BuildImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		buildID := r.PathValue("buildId")
		imageID := r.PathValue("imageId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		b, err := buildRepo.Get(r.Context(), ownerID, buildID)
		if handleMutationError(w, r, err, log.BuildID, buildID) {
			return
		}

		entry, ok := b.Images[imageID]
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := images.Delete(r.Context(), entry.Path); err != nil {
			log.FromContext(r.Context()).Error("deleting build image object", log.Error, err, log.BuildID, buildID)
			problem.Internal(w, "failed to delete build image")
			return
		}

		_, err = buildRepo.DeleteImage(r.Context(), buildID, imageID)
		if handleClearImageError(w, r, err, log.BuildID, buildID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// DeleteBuild returns a handler for DELETE /v1/users/{userId}/builds/{buildId}.
func DeleteBuild(buildRepo repository.BuildRepository, images repository.BuildImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ownerID := r.PathValue("userId")
		id := r.PathValue("buildId")

		if !authz.IsOwner(r.Context(), ownerID) {
			problem.NotFound(w, "resource not found")
			return
		}

		err := builddelete.Delete(r.Context(), buildRepo, images, ownerID, id)
		if errors.Is(err, repository.ErrMutationConflict) {
			handleTransactionError(w, r, err, log.BuildID, id)
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("deleting build", log.Error, err, log.BuildID, id)
			problem.Internal(w, "failed to delete build")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
