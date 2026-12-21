package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"

	"github.com/roguekeyboards/mykeebs-api/internal/accountdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/profileread"
	"github.com/roguekeyboards/mykeebs-api/internal/profilevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

func validateProfileInput(w http.ResponseWriter, p *repository.Profile) (ok bool) {
	profilevalidate.Normalize(p)
	return writeProfileErrors(w, profilevalidate.Validate(*p))
}

// GetProfile returns a handler for GET /v1/profile/{identifier}.
func GetProfile(repo repository.ProfileRepository, pr repoapi.Profile) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identifier := r.PathValue("identifier")

		p, ok, err := profileread.Resolve(r.Context(), repo, identifier)
		if err != nil {
			log.FromContext(r.Context()).Error("getting profile", log.Error, err, log.ProfileID, identifier)
			problem.Internal(w, "failed to get profile")
			return
		}
		if !ok {
			problem.NotFound(w, "resource not found")
			return
		}

		out, err := pr.ToAPI(r.Context(), *p, authz.IsOwner(r.Context(), p.OwnerID))
		if err != nil {
			log.FromContext(r.Context()).Error("mapping profile to API", log.Error, err, log.ProfileID, identifier)
			problem.Internal(w, "failed to get profile")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// ListProfiles returns a handler for GET /v1/profiles.
func ListProfiles(repo repository.ProfileRepository, pr repoapi.Profile) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := parseListLimit(r)
		cursor := r.URL.Query().Get("cursor")
		usernamePrefix := r.URL.Query().Get("username")
		discordPrefix := r.URL.Query().Get("discord_username")

		if usernamePrefix != "" && discordPrefix != "" {
			problem.BadRequest(w, "username and discord_username are mutually exclusive")
			return
		}

		profiles, nextCursor, err := repo.ListPublic(r.Context(), usernamePrefix, discordPrefix, limit, cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			problem.BadRequest(w, "invalid pagination cursor; restart from the first page")
			return
		}
		if err != nil {
			log.FromContext(r.Context()).Error("listing profiles", log.Error, err)
			problem.Internal(w, "failed to list profiles")
			return
		}

		items := make([]api.Profile, len(profiles))
		errs := make([]error, len(profiles))

		ctx := r.Context()
		var wg sync.WaitGroup
		for i, p := range profiles {
			wg.Go(func() {
				item, err := pr.ToAPI(ctx, p, authz.IsOwner(ctx, p.OwnerID))
				if err != nil {
					errs[i] = fmt.Errorf("mapping profile %q to API: %w", p.Username, err)
					return
				}
				items[i] = item
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(r.Context()).Error("mapping profiles to API", log.Error, err)
			problem.Internal(w, "failed to list profiles")
			return
		}

		page := api.ProfileListPage{Items: &items}
		if nextCursor != "" {
			page.NextCursor = &nextCursor
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(page)
	}
}

// CreateProfile returns a handler for POST /v1/profile/{identifier}.
func CreateProfile(repo repository.ProfileRepository, pr repoapi.Profile) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("identifier")

		if !authz.IsOwner(r.Context(), userID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.ProfileInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		p := pr.ToRepo(in)

		if !validateProfileInput(w, &p) {
			return
		}

		created, err := repo.Create(r.Context(), p)
		switch {
		case errors.Is(err, repository.ErrAlreadyExists):
			problem.Conflict(w, "you already have a profile")
			return
		case errors.Is(err, repository.ErrUsernameTaken):
			problem.UsernameUnavailable(w, fmt.Sprintf("the username %q is already taken", p.Username))
			return
		case errors.Is(err, repository.ErrMutationConflict):
			log.FromContext(r.Context()).Warn("mutation conflict creating profile")
			problem.Conflict(w, "the resource is being modified concurrently, please retry")
			return
		case err != nil:
			log.FromContext(r.Context()).Error("creating profile", log.Error, err)
			problem.Internal(w, "failed to create profile")
			return
		}

		out, err := pr.ToAPI(r.Context(), *created, true)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping profile to API", log.Error, err)
			problem.Internal(w, "failed to create profile")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// UpdateProfile returns a handler for PUT /v1/profile/{identifier}. An omitted body field is
// cleared; the avatar is untouched.
func UpdateProfile(repo repository.ProfileRepository, publisher imagepublish.Syncer, pr repoapi.Profile) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("identifier")

		if !authz.IsOwner(r.Context(), userID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.ProfileInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		p := pr.ToRepo(in)

		if !validateProfileInput(w, &p) {
			return
		}

		updated, err := repo.Update(r.Context(), p)
		switch {
		case errors.Is(err, repository.ErrUsernameTaken):
			problem.UsernameUnavailable(w, fmt.Sprintf("the username %q is already taken", p.Username))
			return
		case handleTransactionError(w, r, err, log.ProfileID, userID):
			return
		}

		imagepublish.SyncOrLog(r.Context(), publisher, imagepublish.Item{Entity: imagekey.Profile, OwnerID: userID})

		out, err := pr.ToAPI(r.Context(), *updated, true)
		if err != nil {
			log.FromContext(r.Context()).Error("mapping profile to API", log.Error, err)
			problem.Internal(w, "failed to update profile")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

// DeleteProfile returns a handler for DELETE /v1/profile/{identifier}. It deletes the caller's
// whole account.
func DeleteProfile(account accountdelete.Account) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("identifier")

		if !authz.IsOwner(r.Context(), userID) {
			problem.NotFound(w, "resource not found")
			return
		}

		if handleTransactionError(w, r, account.Delete(r.Context()), log.ProfileID, userID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// SetProfileImage returns a handler for POST /v1/profile/{identifier}/image. It orders its writes
// as [SetSwitchImage] does.
func SetProfileImage(repo repository.ProfileRepository, images repository.ProfileImageStore, uploads *uploadlimit.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("identifier")

		if !authz.IsOwner(r.Context(), userID) {
			problem.NotFound(w, "resource not found")
			return
		}

		var in api.SetProfileImageJSONRequestBody
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			problem.BadRequest(w, "invalid request body")
			return
		}

		if !writeLookupErrors(w, lookup.ValidateImageContentType(r.Context(), in.ContentType)) {
			return
		}

		p, err := repo.Get(r.Context(), userID)
		if handleMutationError(w, r, err, log.ProfileID, userID) {
			return
		}

		if reserveUpload(w, r, uploads, log.ProfileID, userID) {
			return
		}

		key, err := repository.NewProfileImageKey(r.Context(), uuid.NewString())
		if err != nil {
			log.FromContext(r.Context()).Error("building profile image key", log.Error, err, log.ProfileID, userID)
			problem.Internal(w, "failed to set profile image")
			return
		}

		uploadURL, err := images.PresignPut(r.Context(), key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(r.Context()).Error("presigning profile image upload", log.Error, err, log.ProfileID, userID)
			problem.Internal(w, "failed to set profile image")
			return
		}

		if p.AvatarPath != nil {
			if err := images.Delete(r.Context(), *p.AvatarPath); err != nil {
				log.FromContext(r.Context()).Error("deleting previous profile avatar object", log.Error, err, log.ProfileID, userID)
				problem.Internal(w, "failed to set profile image")
				return
			}
		}

		if handleMutationError(w, r, repo.SetAvatarPath(r.Context(), key), log.ProfileID, userID) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(api.ImageUpload{UploadUrl: uploadURL})
	}
}

// DeleteProfileImage returns a handler for DELETE /v1/profile/{identifier}/image. It deletes the
// object before the record.
func DeleteProfileImage(repo repository.ProfileRepository, images repository.ProfileImageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("identifier")

		if !authz.IsOwner(r.Context(), userID) {
			problem.NotFound(w, "resource not found")
			return
		}

		p, err := repo.Get(r.Context(), userID)
		if handleMutationError(w, r, err, log.ProfileID, userID) {
			return
		}

		if p.AvatarPath == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := images.Delete(r.Context(), *p.AvatarPath); err != nil {
			log.FromContext(r.Context()).Error("deleting profile avatar object", log.Error, err, log.ProfileID, userID)
			problem.Internal(w, "failed to delete profile image")
			return
		}

		if _, err := repo.ClearAvatarPath(r.Context()); handleClearImageError(w, r, err, log.ProfileID, userID) {
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
