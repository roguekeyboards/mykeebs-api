package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/roguekeyboards/mykeebs-api/internal/artisanrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/repomcp"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

var errArtisanNotFound = errors.New("artisan not found")

var errArtisanAlreadyExists = errors.New("artisan already exists")

var listArtisansTool = &mcp.Tool{
	Name:        "list_artisans",
	Description: "Lists artisan keycaps in a user's collection, most useful for browsing. Returns an abbreviated shape; call get_artisan for a single artisan's full details. Omit user_id to list your own artisans. Set keycap_set_id to only return artisans that go with that keycap set. To find artisans for a new build, set available_only and keep paging until next_cursor is empty.",
}

var getArtisanTool = &mcp.Tool{
	Name:        "get_artisan",
	Description: "Returns the full details of one artisan keycap, including its size, profile, material, the keycap set it goes with and its purchase. Omit user_id to read from your own collection.",
}

var createArtisanTool = &mcp.Tool{
	Name:        "create_artisan",
	Description: "Adds an artisan keycap to your own collection. A second copy of the same artisan is a second artisan. size, profile, row, material and the purchase vendor/status must be approved lookup values - call list_lookups and get_lookup to see them. keycap_set_id, if given, must be the id of one of your own keycap sets.",
}

var updateArtisanTool = &mcp.Tool{
	Name:        "update_artisan",
	Description: "Replaces an artisan keycap in your own collection. Every field is replaced, so omitting an optional field clears it; send the full artisan, not just the fields you want to change. The image is left untouched - manage it with its own tools.",
}

var deleteArtisanTool = &mcp.Tool{
	Name:        "delete_artisan",
	Description: "Removes an artisan keycap and its image from your own collection. Idempotent: deleting an artisan that isn't there succeeds. on_delete controls what happens if a build still uses this artisan: \"block\" (default) fails and lists the blocking build ids; \"cascade\" deletes the artisan and every build using it.",
}

var setArtisanImageTool = &mcp.Tool{
	Name:        "set_artisan_image",
	Description: "Mints a presigned URL to upload an artisan's image to. Doesn't upload the image itself - PUT the image bytes to the returned upload_url using the same content_type as the Content-Type header, an If-None-Match: * header, and a body of exactly size_bytes. The upload_url is for one upload: another PUT to it gets 412, or is accepted and ignored once the image is approved. The image must be a WebP, at most 2560px on its longest side and at most 1.5 MB: before calling this, check the image and convert it to WebP and resize it if it isn't, or tell the user it can't be uploaded. An upload that isn't really a WebP, or is over 2560px, is rejected. If image uploads aren't available at the moment, this fails without issuing a URL; try again later. A new image starts pending until it's checked, and only you can see it until it's approved. A rejected image is shown only to you, with the reason, until you replace or delete it.",
}

var deleteArtisanImageTool = &mcp.Tool{
	Name:        "delete_artisan_image",
	Description: "Removes an artisan's image. Idempotent: deleting an artisan's image when it doesn't have one succeeds.",
}

func handleListArtisans(
	repo repository.ArtisanRepository,
	buildRepo repository.BuildRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.ListArtisansInput, schema.ListArtisansOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ListArtisansInput) (*mcp.CallToolResult, schema.ListArtisansOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.ListArtisansOutput{}, err
		}

		visibilities := authz.ReadableVisibilities(ctx, ownerID)

		artisans, nextCursor, err := repo.List(ctx, ownerID, visibilities, in.KeycapSetID, listLimit(in.Limit), in.Cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			return nil, schema.ListArtisansOutput{}, errors.New("invalid cursor; restart from the first page")
		}
		if err != nil {
			log.FromContext(ctx).Error("listing artisans", log.Error, err)
			return nil, schema.ListArtisansOutput{}, errors.New("failed to list artisans")
		}

		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err)
			return nil, schema.ListArtisansOutput{}, errors.New("failed to list artisans")
		}

		usage, err := availability.Load(ctx, buildRepo, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("loading build usage", log.Error, err)
			return nil, schema.ListArtisansOutput{}, errors.New("failed to list artisans")
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		items := make([]schema.ArtisanSummary, 0, len(artisans))
		for _, a := range artisans {
			item := repomcp.Artisan{}.ToMCPSummary(a, isOwner, ownerPrefs, usage)
			if in.AvailableOnly && !item.Available {
				continue
			}
			items = append(items, item)
		}

		return nil, schema.ListArtisansOutput{Artisans: items, NextCursor: nextCursor}, nil
	}
}

func handleGetArtisan(
	repo repository.ArtisanRepository,
	keycapSetRepo repository.KeycapSetRepository,
	buildRepo repository.BuildRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.GetArtisanInput, schema.GetArtisanOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.GetArtisanInput) (*mcp.CallToolResult, schema.GetArtisanOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.GetArtisanOutput{}, err
		}

		a, err := ownedReadable(ctx, repo.Get, func(art repository.Artisan) repository.Visibility { return art.Visibility },
			"artisan", errArtisanNotFound, log.ArtisanID, in.UserID, in.ArtisanID)
		if err != nil {
			return nil, schema.GetArtisanOutput{}, err
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.ArtisanID, in.ArtisanID)
			return nil, schema.GetArtisanOutput{}, errors.New("failed to get artisan")
		}

		usage, err := availability.Load(ctx, buildRepo, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("loading build usage", log.Error, err, log.ArtisanID, in.ArtisanID)
			return nil, schema.GetArtisanOutput{}, errors.New("failed to get artisan")
		}

		out, err := repomcp.Artisan{KeycapSetRepo: keycapSetRepo}.ToMCP(ctx, *a, isOwner, ownerPrefs, usage)
		if err != nil {
			log.FromContext(ctx).Error("mapping artisan to MCP", log.Error, err, log.ArtisanID, in.ArtisanID)
			return nil, schema.GetArtisanOutput{}, errors.New("failed to get artisan")
		}

		return nil, schema.GetArtisanOutput{Artisan: out}, nil
	}
}

func handleCreateArtisan(
	repo repository.ArtisanRepository,
	keycapSetRepo repository.KeycapSetRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.CreateArtisanInput, schema.CreateArtisanOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.CreateArtisanInput) (*mcp.CallToolResult, schema.CreateArtisanOutput, error) {
		a, err := validatedArtisan(ctx, in.ArtisanInput, keycapSetRepo)
		if err != nil {
			return nil, schema.CreateArtisanOutput{}, err
		}

		a.ID = uuid.NewString()

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.ArtisanID, a.ID)
			return nil, schema.CreateArtisanOutput{}, errors.New("failed to create artisan")
		}

		created, err := repo.Create(ctx, a)
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, schema.CreateArtisanOutput{}, errArtisanAlreadyExists
		}
		if err != nil {
			log.FromContext(ctx).Error("creating artisan", log.ArtisanID, a.ID, log.Error, err)
			return nil, schema.CreateArtisanOutput{}, errors.New("failed to create artisan")
		}

		out, err := repomcp.Artisan{KeycapSetRepo: keycapSetRepo}.ToMCP(ctx, *created, true, ownerPrefs, availability.Usage{})
		if err != nil {
			log.FromContext(ctx).Error("mapping artisan to MCP", log.Error, err, log.ArtisanID, a.ID)
			return nil, schema.CreateArtisanOutput{}, errors.New("failed to create artisan")
		}

		return nil, schema.CreateArtisanOutput{Artisan: out}, nil
	}
}

func handleUpdateArtisan(
	repo repository.ArtisanRepository,
	keycapSetRepo repository.KeycapSetRepository,
	buildRepo repository.BuildRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.UpdateArtisanInput, schema.UpdateArtisanOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.UpdateArtisanInput) (*mcp.CallToolResult, schema.UpdateArtisanOutput, error) {
		a, err := validatedArtisan(ctx, in.ArtisanInput, keycapSetRepo)
		if err != nil {
			return nil, schema.UpdateArtisanOutput{}, err
		}

		a.ID = in.ArtisanID

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.ArtisanID, a.ID)
			return nil, schema.UpdateArtisanOutput{}, errors.New("failed to update artisan")
		}

		subject, err := callerSubject(ctx)
		if err != nil {
			return nil, schema.UpdateArtisanOutput{}, err
		}
		usage, err := availability.Load(ctx, buildRepo, subject)
		if err != nil {
			log.FromContext(ctx).Error("loading build usage", log.Error, err, log.ArtisanID, a.ID)
			return nil, schema.UpdateArtisanOutput{}, errors.New("failed to update artisan")
		}

		updated, err := repo.Update(ctx, a)
		if mutErr := handleMutationError(ctx, err, log.ArtisanID, a.ID); mutErr != nil {
			return nil, schema.UpdateArtisanOutput{}, mutErr
		}

		out, err := repomcp.Artisan{KeycapSetRepo: keycapSetRepo}.ToMCP(ctx, *updated, true, ownerPrefs, usage)
		if err != nil {
			log.FromContext(ctx).Error("mapping artisan to MCP", log.Error, err, log.ArtisanID, a.ID)
			return nil, schema.UpdateArtisanOutput{}, errors.New("failed to update artisan")
		}

		return nil, schema.UpdateArtisanOutput{Artisan: out}, nil
	}
}

func handleDeleteArtisan(
	artisanRepo repository.ArtisanRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	artisanImages repository.ArtisanImageStore,
) mcp.ToolHandlerFor[schema.DeleteArtisanInput, schema.DeleteArtisanOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteArtisanInput) (*mcp.CallToolResult, schema.DeleteArtisanOutput, error) {
		onDelete, _ := cascadedelete.ParseOnDelete(in.OnDelete)

		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteArtisanOutput{}, err
		}

		result, err := cascadedelete.DeleteArtisan(ctx, artisanRepo, buildRepo, buildImages, artisanImages, ownerID, in.ArtisanID, onDelete)
		if blocked, ok := errors.AsType[*cascadedelete.BlockedError](err); ok {
			return nil, schema.DeleteArtisanOutput{}, fmt.Errorf("artisan is still used by builds: %s", strings.Join(blocked.BuildIDs, ", "))
		}
		if err != nil {
			log.FromContext(ctx).Error("deleting artisan", log.ArtisanID, in.ArtisanID, log.Error, err)
			return nil, schema.DeleteArtisanOutput{}, errors.New("failed to delete artisan")
		}

		return nil, schema.DeleteArtisanOutput{DeletedBuildIDs: result.DeletedBuildIDs}, nil
	}
}

func handleSetArtisanImage(
	repo repository.ArtisanRepository,
	images repository.ArtisanImageStore,
	uploads *uploadlimit.Limiter,
) mcp.ToolHandlerFor[schema.SetArtisanImageInput, schema.SetArtisanImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.SetArtisanImageInput) (*mcp.CallToolResult, schema.SetArtisanImageOutput, error) {
		if err := lookupErrors(lookup.ValidateImageContentType(ctx, in.ContentType)); err != nil {
			return nil, schema.SetArtisanImageOutput{}, err
		}

		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.SetArtisanImageOutput{}, err
		}

		a, err := repo.Get(ctx, ownerID, in.ArtisanID)
		if mutErr := handleMutationError(ctx, err, log.ArtisanID, in.ArtisanID); mutErr != nil {
			return nil, schema.SetArtisanImageOutput{}, mutErr
		}

		if err := reserveUpload(ctx, uploads, log.ArtisanID, in.ArtisanID); err != nil {
			return nil, schema.SetArtisanImageOutput{}, err
		}

		key, err := repository.NewArtisanImageKey(ctx, in.ArtisanID, uuid.NewString())
		if err != nil {
			log.FromContext(ctx).Error("building artisan image key", log.ArtisanID, in.ArtisanID, log.Error, err)
			return nil, schema.SetArtisanImageOutput{}, errors.New("failed to set artisan image")
		}

		uploadURL, err := images.PresignPut(ctx, key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(ctx).Error("presigning artisan image upload", log.ArtisanID, in.ArtisanID, log.Error, err)
			return nil, schema.SetArtisanImageOutput{}, errors.New("failed to set artisan image")
		}

		if a.ImagePath != nil {
			if err := images.Delete(ctx, *a.ImagePath); err != nil {
				log.FromContext(ctx).Error("deleting previous artisan image object", log.ArtisanID, in.ArtisanID, log.Error, err)
				return nil, schema.SetArtisanImageOutput{}, errors.New("failed to set artisan image")
			}
		}

		err = repo.SetImagePath(ctx, in.ArtisanID, key)
		if mutErr := handleMutationError(ctx, err, log.ArtisanID, in.ArtisanID); mutErr != nil {
			return nil, schema.SetArtisanImageOutput{}, mutErr
		}

		return nil, schema.SetArtisanImageOutput{UploadURL: uploadURL}, nil
	}
}

func handleDeleteArtisanImage(
	repo repository.ArtisanRepository,
	images repository.ArtisanImageStore,
) mcp.ToolHandlerFor[schema.DeleteArtisanImageInput, schema.DeleteArtisanImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteArtisanImageInput) (*mcp.CallToolResult, schema.DeleteArtisanImageOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteArtisanImageOutput{}, err
		}

		a, err := repo.Get(ctx, ownerID, in.ArtisanID)
		if mutErr := handleMutationError(ctx, err, log.ArtisanID, in.ArtisanID); mutErr != nil {
			return nil, schema.DeleteArtisanImageOutput{}, mutErr
		}

		if a.ImagePath == nil {
			return nil, schema.DeleteArtisanImageOutput{}, nil
		}

		if err := images.Delete(ctx, *a.ImagePath); err != nil {
			log.FromContext(ctx).Error("deleting artisan image object", log.ArtisanID, in.ArtisanID, log.Error, err)
			return nil, schema.DeleteArtisanImageOutput{}, errors.New("failed to delete artisan image")
		}

		_, err = repo.ClearImagePath(ctx, in.ArtisanID)
		if mutErr := handleClearImageError(ctx, err, log.ArtisanID, in.ArtisanID); mutErr != nil {
			return nil, schema.DeleteArtisanImageOutput{}, mutErr
		}

		return nil, schema.DeleteArtisanImageOutput{}, nil
	}
}

func validatedArtisan(
	ctx context.Context,
	in schema.ArtisanInput,
	keycapSetRepo repository.KeycapSetRepository,
) (repository.Artisan, error) {
	a := repomcp.Artisan{}.FromMCP(in)

	if err := lookupErrors(lookup.ValidateArtisan(ctx, a)); err != nil {
		return repository.Artisan{}, err
	}
	if err := purchaseErrors(purchasevalidate.ArtisanPurchase(a.Purchase)); err != nil {
		return repository.Artisan{}, err
	}

	ownerID, err := resolveOwnerID(ctx, "")
	if err != nil {
		return repository.Artisan{}, err
	}
	fieldErrs, err := artisanrefs.ValidateReferences(ctx, ownerID, a, keycapSetRepo)
	if err != nil {
		log.FromContext(ctx).Error("validating artisan references", log.Error, err)
		return repository.Artisan{}, errors.New("failed to validate artisan")
	}
	if len(fieldErrs) > 0 {
		return repository.Artisan{}, artisanRefErrors(fieldErrs)
	}

	return a, nil
}
