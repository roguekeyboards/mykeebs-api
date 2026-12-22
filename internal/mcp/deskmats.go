package mcp

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/deskmatdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/deskmatrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/repomcp"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

var errDeskmatNotFound = errors.New("deskmat not found")

var errDeskmatAlreadyExists = errors.New("deskmat already exists")

var listDeskmatsTool = &mcp.Tool{
	Name:        "list_deskmats",
	Description: "Lists deskmats in a user's collection. Returns an abbreviated shape; call get_deskmat for a single deskmat's full details. Omit user_id to list your own deskmats.",
}

var getDeskmatTool = &mcp.Tool{
	Name:        "get_deskmat",
	Description: "Returns the full details of one deskmat. Omit user_id to read from your own collection.",
}

var createDeskmatTool = &mcp.Tool{
	Name:        "create_deskmat",
	Description: "Adds a deskmat to your own collection. material and the purchase vendor/status must be approved lookup values - call list_lookups and get_lookup to see them. keycap_set_id, if given, must be the id of one of your own keycap sets.",
}

var updateDeskmatTool = &mcp.Tool{
	Name:        "update_deskmat",
	Description: "Replaces a deskmat in your own collection. Every field is replaced, so omitting an optional field clears it; send the full deskmat, not just the fields you want to change. Images are left untouched - manage them with their own tools.",
}

var deleteDeskmatTool = &mcp.Tool{
	Name:        "delete_deskmat",
	Description: "Removes a deskmat and its images from your own collection. Idempotent: deleting a deskmat that isn't there succeeds.",
}

var listDeskmatImagesTool = &mcp.Tool{
	Name:        "list_deskmat_images",
	Description: "Lists a deskmat's images in display order: each one's id, e.g. for delete_deskmat_image, and once approved a URL to download it. Its owner gets every image with its moderation status; anyone else gets approved images only.",
}

var addDeskmatImageTool = &mcp.Tool{
	Name:        "add_deskmat_image",
	Description: "Adds an image to a deskmat in your own collection. Doesn't upload the image itself - PUT the image bytes to the returned single-use upload_url with content_type as the Content-Type header, an If-None-Match: * header, and a body of exactly size_bytes. The image must be a WebP, at most 2560px on its longest side and at most 1.5 MB: convert or resize it first, or tell the user it can't be uploaded. If uploads are unavailable, this fails without a URL; try again later. A new image is visible only to you until it's approved. A rejected image is shown only to you, with the reason, and still counts toward the image limit until you delete it. A deskmat may have at most 10 images.",
}

var reorderDeskmatImagesTool = &mcp.Tool{
	Name:        "reorder_deskmat_images",
	Description: "Changes the order of the images on one of your own deskmats. The first approved image is its cover. Send every image's id, pending and rejected ones included, in the new order; if they don't match the deskmat's current images, nothing changes.",
}

var deleteDeskmatImageTool = &mcp.Tool{
	Name:        "delete_deskmat_image",
	Description: "Removes an image from a deskmat. Idempotent: deleting an image that isn't there succeeds.",
}

func handleListDeskmats(
	repo repository.DeskmatRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.ListDeskmatsInput, schema.ListDeskmatsOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ListDeskmatsInput) (*mcp.CallToolResult, schema.ListDeskmatsOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.ListDeskmatsOutput{}, err
		}

		visibilities := authz.ReadableVisibilities(ctx, ownerID)

		deskmats, nextCursor, err := repo.List(ctx, ownerID, visibilities, listLimit(in.Limit), in.Cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			return nil, schema.ListDeskmatsOutput{}, errors.New("invalid cursor; restart from the first page")
		}
		if err != nil {
			log.FromContext(ctx).Error("listing deskmats", log.Error, err)
			return nil, schema.ListDeskmatsOutput{}, errors.New("failed to list deskmats")
		}

		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err)
			return nil, schema.ListDeskmatsOutput{}, errors.New("failed to list deskmats")
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		items := make([]schema.DeskmatSummary, len(deskmats))
		for i, dm := range deskmats {
			items[i] = repomcp.Deskmat{}.ToMCPSummary(dm, isOwner, ownerPrefs)
		}

		return nil, schema.ListDeskmatsOutput{Deskmats: items, NextCursor: nextCursor}, nil
	}
}

func handleGetDeskmat(
	repo repository.DeskmatRepository,
	keycapSetRepo repository.KeycapSetRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.GetDeskmatInput, schema.GetDeskmatOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.GetDeskmatInput) (*mcp.CallToolResult, schema.GetDeskmatOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.GetDeskmatOutput{}, err
		}

		dm, err := ownedReadable(ctx, repo.Get, func(d repository.Deskmat) repository.Visibility { return d.Visibility },
			"deskmat", errDeskmatNotFound, log.DeskmatID, in.UserID, in.DeskmatID)
		if err != nil {
			return nil, schema.GetDeskmatOutput{}, err
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.DeskmatID, in.DeskmatID)
			return nil, schema.GetDeskmatOutput{}, errors.New("failed to get deskmat")
		}

		out, err := repomcp.Deskmat{KeycapSetRepo: keycapSetRepo}.ToMCP(ctx, *dm, isOwner, ownerPrefs)
		if err != nil {
			log.FromContext(ctx).Error("mapping deskmat to MCP", log.Error, err, log.DeskmatID, in.DeskmatID)
			return nil, schema.GetDeskmatOutput{}, errors.New("failed to get deskmat")
		}

		return nil, schema.GetDeskmatOutput{Deskmat: out}, nil
	}
}

func handleCreateDeskmat(
	repo repository.DeskmatRepository,
	keycapSetRepo repository.KeycapSetRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.CreateDeskmatInput, schema.CreateDeskmatOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.CreateDeskmatInput) (*mcp.CallToolResult, schema.CreateDeskmatOutput, error) {
		dm, err := validatedDeskmat(ctx, in.DeskmatInput, keycapSetRepo)
		if err != nil {
			return nil, schema.CreateDeskmatOutput{}, err
		}

		dm.ID = uuid.NewString()

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.DeskmatID, dm.ID)
			return nil, schema.CreateDeskmatOutput{}, errors.New("failed to create deskmat")
		}

		created, err := repo.Create(ctx, dm)
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, schema.CreateDeskmatOutput{}, errDeskmatAlreadyExists
		}
		if err != nil {
			log.FromContext(ctx).Error("creating deskmat", log.DeskmatID, dm.ID, log.Error, err)
			return nil, schema.CreateDeskmatOutput{}, errors.New("failed to create deskmat")
		}

		out, err := repomcp.Deskmat{KeycapSetRepo: keycapSetRepo}.ToMCP(ctx, *created, true, ownerPrefs)
		if err != nil {
			log.FromContext(ctx).Error("mapping deskmat to MCP", log.Error, err, log.DeskmatID, dm.ID)
			return nil, schema.CreateDeskmatOutput{}, errors.New("failed to create deskmat")
		}

		return nil, schema.CreateDeskmatOutput{Deskmat: out}, nil
	}
}

func handleUpdateDeskmat(
	repo repository.DeskmatRepository,
	keycapSetRepo repository.KeycapSetRepository,
	publisher imagepublish.Syncer,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.UpdateDeskmatInput, schema.UpdateDeskmatOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.UpdateDeskmatInput) (*mcp.CallToolResult, schema.UpdateDeskmatOutput, error) {
		dm, err := validatedDeskmat(ctx, in.DeskmatInput, keycapSetRepo)
		if err != nil {
			return nil, schema.UpdateDeskmatOutput{}, err
		}

		dm.ID = in.DeskmatID

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.DeskmatID, dm.ID)
			return nil, schema.UpdateDeskmatOutput{}, errors.New("failed to update deskmat")
		}

		updated, err := repo.Update(ctx, dm)
		if mutErr := handleMutationError(ctx, err, log.DeskmatID, dm.ID); mutErr != nil {
			return nil, schema.UpdateDeskmatOutput{}, mutErr
		}

		syncPublicImages(ctx, publisher, imagekey.Deskmat, dm.ID)

		out, err := repomcp.Deskmat{KeycapSetRepo: keycapSetRepo}.ToMCP(ctx, *updated, true, ownerPrefs)
		if err != nil {
			log.FromContext(ctx).Error("mapping deskmat to MCP", log.Error, err, log.DeskmatID, dm.ID)
			return nil, schema.UpdateDeskmatOutput{}, errors.New("failed to update deskmat")
		}

		return nil, schema.UpdateDeskmatOutput{Deskmat: out}, nil
	}
}

func handleDeleteDeskmat(
	repo repository.DeskmatRepository,
	images repository.DeskmatImageStore,
) mcp.ToolHandlerFor[schema.DeleteDeskmatInput, schema.DeleteDeskmatOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteDeskmatInput) (*mcp.CallToolResult, schema.DeleteDeskmatOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteDeskmatOutput{}, err
		}

		if err := deskmatdelete.Delete(ctx, repo, images, ownerID, in.DeskmatID); err != nil {
			log.FromContext(ctx).Error("deleting deskmat", log.DeskmatID, in.DeskmatID, log.Error, err)
			return nil, schema.DeleteDeskmatOutput{}, errors.New("failed to delete deskmat")
		}

		return nil, schema.DeleteDeskmatOutput{}, nil
	}
}

func handleListDeskmatImages(
	repo repository.DeskmatRepository,
	images repository.DeskmatImageStore,
) mcp.ToolHandlerFor[schema.ListDeskmatImagesInput, schema.ListDeskmatImagesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ListDeskmatImagesInput) (*mcp.CallToolResult, schema.ListDeskmatImagesOutput, error) {
		dm, err := ownedReadable(ctx, repo.Get, func(d repository.Deskmat) repository.Visibility { return d.Visibility },
			"deskmat", errDeskmatNotFound, log.DeskmatID, in.UserID, in.DeskmatID)
		if err != nil {
			return nil, schema.ListDeskmatImagesOutput{}, err
		}

		out, err := repomcp.Deskmat{Images: images}.ImagesToMCP(ctx, *dm, authz.IsOwner(ctx, dm.UserID))
		if err != nil {
			log.FromContext(ctx).Error("mapping deskmat images to MCP", log.Error, err, log.DeskmatID, in.DeskmatID)
			return nil, schema.ListDeskmatImagesOutput{}, errors.New("failed to list deskmat images")
		}

		return nil, schema.ListDeskmatImagesOutput{Images: out}, nil
	}
}

func handleAddDeskmatImage(
	repo repository.DeskmatRepository,
	images repository.DeskmatImageStore,
	uploads *uploadlimit.Limiter,
) mcp.ToolHandlerFor[schema.AddDeskmatImageInput, schema.AddDeskmatImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.AddDeskmatImageInput) (*mcp.CallToolResult, schema.AddDeskmatImageOutput, error) {
		if err := lookupErrors(lookup.ValidateImageContentType(ctx, in.ContentType)); err != nil {
			return nil, schema.AddDeskmatImageOutput{}, err
		}

		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.AddDeskmatImageOutput{}, err
		}

		dm, err := repo.Get(ctx, ownerID, in.DeskmatID)
		if mutErr := handleMutationError(ctx, err, log.DeskmatID, in.DeskmatID); mutErr != nil {
			return nil, schema.AddDeskmatImageOutput{}, mutErr
		}

		if err := galleryFull(len(dm.Images)); err != nil {
			return nil, schema.AddDeskmatImageOutput{}, err
		}

		if err := reserveUpload(ctx, uploads, log.DeskmatID, in.DeskmatID); err != nil {
			return nil, schema.AddDeskmatImageOutput{}, err
		}

		imageID := uuid.NewString()

		key, err := repository.NewDeskmatImageKey(ctx, in.DeskmatID, imageID)
		if err != nil {
			log.FromContext(ctx).Error("building deskmat image key", log.DeskmatID, in.DeskmatID, log.Error, err)
			return nil, schema.AddDeskmatImageOutput{}, errors.New("failed to add deskmat image")
		}

		uploadURL, err := images.PresignPut(ctx, key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(ctx).Error("presigning deskmat image upload", log.DeskmatID, in.DeskmatID, log.Error, err)
			return nil, schema.AddDeskmatImageOutput{}, errors.New("failed to add deskmat image")
		}

		err = repo.AddImage(ctx, in.DeskmatID, repository.DeskmatImage{ImageID: imageID, Path: key})
		if mutErr := handleMutationError(ctx, err, log.DeskmatID, in.DeskmatID); mutErr != nil {
			return nil, schema.AddDeskmatImageOutput{}, mutErr
		}

		return nil, schema.AddDeskmatImageOutput{ImageID: imageID, UploadURL: uploadURL}, nil
	}
}

func handleReorderDeskmatImages(repo repository.DeskmatRepository) mcp.ToolHandlerFor[schema.ReorderDeskmatImagesInput, schema.ReorderDeskmatImagesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ReorderDeskmatImagesInput) (*mcp.CallToolResult, schema.ReorderDeskmatImagesOutput, error) {
		err := repo.ReorderImages(ctx, in.DeskmatID, in.ImageIDs)
		return nil, schema.ReorderDeskmatImagesOutput{}, handleReorderImagesError(ctx, err, log.DeskmatID, in.DeskmatID)
	}
}

func handleDeleteDeskmatImage(
	repo repository.DeskmatRepository,
	images repository.DeskmatImageStore,
) mcp.ToolHandlerFor[schema.DeleteDeskmatImageInput, schema.DeleteDeskmatImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteDeskmatImageInput) (*mcp.CallToolResult, schema.DeleteDeskmatImageOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteDeskmatImageOutput{}, err
		}

		dm, err := repo.Get(ctx, ownerID, in.DeskmatID)
		if mutErr := handleMutationError(ctx, err, log.DeskmatID, in.DeskmatID); mutErr != nil {
			return nil, schema.DeleteDeskmatImageOutput{}, mutErr
		}

		entry, ok := dm.Images[in.ImageID]
		if !ok {
			return nil, schema.DeleteDeskmatImageOutput{}, nil
		}

		if err := images.Delete(ctx, entry.Path); err != nil {
			log.FromContext(ctx).Error("deleting deskmat image object", log.DeskmatID, in.DeskmatID, log.Error, err)
			return nil, schema.DeleteDeskmatImageOutput{}, errors.New("failed to delete deskmat image")
		}

		_, err = repo.DeleteImage(ctx, in.DeskmatID, in.ImageID)
		if mutErr := handleClearImageError(ctx, err, log.DeskmatID, in.DeskmatID); mutErr != nil {
			return nil, schema.DeleteDeskmatImageOutput{}, mutErr
		}

		return nil, schema.DeleteDeskmatImageOutput{}, nil
	}
}

func validatedDeskmat(
	ctx context.Context,
	in schema.DeskmatInput,
	keycapSetRepo repository.KeycapSetRepository,
) (repository.Deskmat, error) {
	dm := repomcp.Deskmat{}.FromMCP(in)

	if err := lookupErrors(lookup.ValidateDeskmat(ctx, dm)); err != nil {
		return repository.Deskmat{}, err
	}
	if err := purchaseErrors(purchasevalidate.DeskmatPurchase(dm.Purchase)); err != nil {
		return repository.Deskmat{}, err
	}

	ownerID, err := resolveOwnerID(ctx, "")
	if err != nil {
		return repository.Deskmat{}, err
	}
	fieldErrs, err := deskmatrefs.ValidateReferences(ctx, ownerID, dm, keycapSetRepo)
	if err != nil {
		log.FromContext(ctx).Error("validating deskmat references", log.Error, err)
		return repository.Deskmat{}, errors.New("failed to validate deskmat")
	}
	if len(fieldErrs) > 0 {
		return repository.Deskmat{}, deskmatRefErrors(fieldErrs)
	}

	return dm, nil
}
