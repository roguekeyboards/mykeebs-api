package mcp

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/builddelete"
	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/repomcp"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

var errBuildAlreadyExists = errors.New("build already exists")

var errBuildNotFound = errors.New("build not found")

var createBuildTool = &mcp.Tool{
	Name:        "create_build",
	Description: "Adds a build to your own collection. keyboard, switches, ec_parts, keycap_kits and artisans must name items you own, and plate and pcb ones that keyboard has (see get_keyboard). Lookup-valued fields must be approved lookup values - call list_lookups and get_lookup to see them. Add images afterward with add_build_image.",
}

var getBuildTool = &mcp.Tool{
	Name:        "get_build",
	Description: "Returns one build. Omit user_id to read from your own collection. list_build_images returns its image ids.",
}

var listBuildsTool = &mcp.Tool{
	Name:        "list_builds",
	Description: "Lists builds in a user's collection. Returns an abbreviated shape, including the referenced keyboard's brand/name; call get_build for a single build's full details. Omit user_id to list your own builds. Set keyboard_id to only return builds built on that keyboard.",
}

var updateBuildTool = &mcp.Tool{
	Name:        "update_build",
	Description: "Replaces one of your own builds: omitted fields are cleared, so send the whole build, including build_type for an EC build. keyboard, switches, ec_parts, keycap_kits and artisans must name items you own, and plate and pcb ones that keyboard has (see get_keyboard). Lookup-valued fields must be approved lookup values - call list_lookups and get_lookup to see them. Images are unaffected.",
}

var deleteBuildTool = &mcp.Tool{
	Name:        "delete_build",
	Description: "Removes a build from your own collection, along with any images. Idempotent: deleting a build that isn't there succeeds.",
}

var addBuildImageTool = &mcp.Tool{
	Name:        "add_build_image",
	Description: "Mints a presigned URL to upload a new image to one of your own builds. Doesn't upload the image itself - PUT the image bytes to the returned single-use upload_url with content_type as the Content-Type header, an If-None-Match: * header, and a body of exactly size_bytes. The image must be a WebP, at most 2560px on its longest side and at most 1.5 MB: convert or resize it first, or tell the user it can't be uploaded. If uploads are unavailable, this fails without a URL; try again later. A new image is visible only to you until it's approved. A rejected image is shown only to you, with the reason, and still counts toward the image limit until you delete it. A build may have at most 10 images; this always adds a new one rather than replacing an existing image.",
}

var reorderBuildImagesTool = &mcp.Tool{
	Name:        "reorder_build_images",
	Description: "Changes the order of the images on one of your own builds. The first approved image is its cover. Send every image's id, pending and rejected ones included, in the new order; if they don't match the build's current images, nothing changes.",
}

var deleteBuildImageTool = &mcp.Tool{
	Name:        "delete_build_image",
	Description: "Removes an image from one of your own builds. Idempotent: deleting an image that isn't there succeeds.",
}

var listBuildImagesTool = &mcp.Tool{
	Name:        "list_build_images",
	Description: "Lists a build's images in display order: each one's id, e.g. for delete_build_image, and once approved a URL to download it. The owner gets every image with its moderation status; anyone else only approved images.",
}

func handleListBuilds(
	buildRepo repository.BuildRepository,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.ListBuildsInput, schema.ListBuildsOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ListBuildsInput) (*mcp.CallToolResult, schema.ListBuildsOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.ListBuildsOutput{}, err
		}

		visibilities := authz.ReadableVisibilities(ctx, ownerID)

		builds, nextCursor, err := buildRepo.List(ctx, ownerID, visibilities, in.KeyboardID, listLimit(in.Limit), in.Cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			return nil, schema.ListBuildsOutput{}, errors.New("invalid cursor; restart from the first page")
		}
		if err != nil {
			log.FromContext(ctx).Error("listing builds", log.Error, err)
			return nil, schema.ListBuildsOutput{}, errors.New("failed to list builds")
		}

		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err)
			return nil, schema.ListBuildsOutput{}, errors.New("failed to list builds")
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		mapper := repomcp.Build{
			KeyboardRepo:  keyboardRepo,
			SwitchRepo:    switchRepo,
			ECPartRepo:    ecPartRepo,
			KeycapSetRepo: keycapSetRepo,
			ArtisanRepo:   artisanRepo,
		}

		items := make([]schema.BuildSummary, len(builds))
		errs := make([]error, len(builds))

		var wg sync.WaitGroup
		for i, b := range builds {
			wg.Go(func() {
				summary, err := mapper.ToMCPSummary(ctx, b, isOwner, ownerPrefs)
				if err != nil {
					errs[i] = fmt.Errorf("mapping build %q to MCP summary: %w", b.ID, err)
					return
				}
				items[i] = summary
			})
		}
		wg.Wait()

		if err := errors.Join(errs...); err != nil {
			log.FromContext(ctx).Error("mapping builds to MCP summaries", log.Error, err)
			return nil, schema.ListBuildsOutput{}, errors.New("failed to list builds")
		}

		return nil, schema.ListBuildsOutput{Builds: items, NextCursor: nextCursor}, nil
	}
}

func handleGetBuild(
	repo repository.BuildRepository,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.GetBuildInput, schema.GetBuildOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.GetBuildInput) (*mcp.CallToolResult, schema.GetBuildOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.GetBuildOutput{}, err
		}

		b, err := ownedReadable(ctx, repo.Get, func(b repository.Build) repository.Visibility { return b.Visibility },
			"build", errBuildNotFound, log.BuildID, in.UserID, in.BuildID)
		if err != nil {
			return nil, schema.GetBuildOutput{}, err
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.BuildID, in.BuildID)
			return nil, schema.GetBuildOutput{}, errors.New("failed to get build")
		}

		out, err := repomcp.Build{
			KeyboardRepo:  keyboardRepo,
			SwitchRepo:    switchRepo,
			ECPartRepo:    ecPartRepo,
			KeycapSetRepo: keycapSetRepo,
			ArtisanRepo:   artisanRepo,
		}.ToMCP(ctx, *b, isOwner, ownerPrefs)
		if err != nil {
			log.FromContext(ctx).Error("mapping build to MCP", log.Error, err, log.BuildID, in.BuildID)
			return nil, schema.GetBuildOutput{}, errors.New("failed to get build")
		}

		return nil, schema.GetBuildOutput{Build: out}, nil
	}
}

func handleCreateBuild(
	buildRepo repository.BuildRepository,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.CreateBuildInput, schema.CreateBuildOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.CreateBuildInput) (*mcp.CallToolResult, schema.CreateBuildOutput, error) {
		b, err := validatedBuild(ctx, in.BuildInput)
		if err != nil {
			return nil, schema.CreateBuildOutput{}, err
		}

		ownerID, err := callerSubject(ctx)
		if err != nil {
			return nil, schema.CreateBuildOutput{}, err
		}

		fieldErrs, err := buildrefs.ValidateReferences(ctx, ownerID, b, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo)
		if err != nil {
			log.FromContext(ctx).Error("validating build references", log.Error, err)
			return nil, schema.CreateBuildOutput{}, errors.New("failed to validate build")
		}
		if len(fieldErrs) > 0 {
			return nil, schema.CreateBuildOutput{}, buildRefErrors(fieldErrs)
		}

		b.ID = uuid.NewString()

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.BuildID, b.ID)
			return nil, schema.CreateBuildOutput{}, errors.New("failed to create build")
		}

		created, err := buildRepo.Create(ctx, b)
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, schema.CreateBuildOutput{}, errBuildAlreadyExists
		}
		if errors.Is(err, repository.ErrMutationConflict) {
			return nil, schema.CreateBuildOutput{}, handleTransactionError(ctx, err, log.BuildID, b.ID)
		}
		if err != nil {
			log.FromContext(ctx).Error("creating build", log.BuildID, b.ID, log.Error, err)
			return nil, schema.CreateBuildOutput{}, errors.New("failed to create build")
		}

		out, err := repomcp.Build{
			KeyboardRepo:  keyboardRepo,
			SwitchRepo:    switchRepo,
			ECPartRepo:    ecPartRepo,
			KeycapSetRepo: keycapSetRepo,
			ArtisanRepo:   artisanRepo,
		}.ToMCP(ctx, *created, true, ownerPrefs)
		if err != nil {
			log.FromContext(ctx).Error("mapping build to MCP", log.Error, err, log.BuildID, b.ID)
			return nil, schema.CreateBuildOutput{}, errors.New("failed to create build")
		}

		return nil, schema.CreateBuildOutput{Build: out}, nil
	}
}

func handleUpdateBuild(
	buildRepo repository.BuildRepository,
	keyboardRepo repository.KeyboardRepository,
	switchRepo repository.SwitchRepository,
	ecPartRepo repository.ECPartRepository,
	keycapSetRepo repository.KeycapSetRepository,
	artisanRepo repository.ArtisanRepository,
	publisher imagepublish.Syncer,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.UpdateBuildInput, schema.UpdateBuildOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.UpdateBuildInput) (*mcp.CallToolResult, schema.UpdateBuildOutput, error) {
		b, err := validatedBuild(ctx, in.BuildInput)
		if err != nil {
			return nil, schema.UpdateBuildOutput{}, err
		}

		ownerID, err := callerSubject(ctx)
		if err != nil {
			return nil, schema.UpdateBuildOutput{}, err
		}

		fieldErrs, err := buildrefs.ValidateReferences(ctx, ownerID, b, keyboardRepo, switchRepo, ecPartRepo, keycapSetRepo, artisanRepo)
		if err != nil {
			log.FromContext(ctx).Error("validating build references", log.Error, err)
			return nil, schema.UpdateBuildOutput{}, errors.New("failed to validate build")
		}
		if len(fieldErrs) > 0 {
			return nil, schema.UpdateBuildOutput{}, buildRefErrors(fieldErrs)
		}

		b.ID = in.BuildID

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.BuildID, b.ID)
			return nil, schema.UpdateBuildOutput{}, errors.New("failed to update build")
		}

		updated, err := buildRepo.Update(ctx, b)
		if mutErr := handleTransactionError(ctx, err, log.BuildID, b.ID); mutErr != nil {
			return nil, schema.UpdateBuildOutput{}, mutErr
		}

		syncPublicImages(ctx, publisher, imagekey.Build, b.ID)

		out, err := repomcp.Build{
			KeyboardRepo:  keyboardRepo,
			SwitchRepo:    switchRepo,
			ECPartRepo:    ecPartRepo,
			KeycapSetRepo: keycapSetRepo,
			ArtisanRepo:   artisanRepo,
		}.ToMCP(ctx, *updated, true, ownerPrefs)
		if err != nil {
			log.FromContext(ctx).Error("mapping build to MCP", log.Error, err, log.BuildID, b.ID)
			return nil, schema.UpdateBuildOutput{}, errors.New("failed to update build")
		}

		return nil, schema.UpdateBuildOutput{Build: out}, nil
	}
}

func validatedBuild(ctx context.Context, in schema.BuildInput) (repository.Build, error) {
	b := repomcp.Build{}.FromMCP(in)

	if err := lookupErrors(lookup.ValidateBuild(ctx, b)); err != nil {
		return repository.Build{}, err
	}

	return b, nil
}

func handleDeleteBuild(
	buildRepo repository.BuildRepository,
	images repository.BuildImageStore,
) mcp.ToolHandlerFor[schema.DeleteBuildInput, schema.DeleteBuildOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteBuildInput) (*mcp.CallToolResult, schema.DeleteBuildOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteBuildOutput{}, err
		}

		err = builddelete.Delete(ctx, buildRepo, images, ownerID, in.BuildID)
		if errors.Is(err, repository.ErrMutationConflict) {
			return nil, schema.DeleteBuildOutput{}, handleTransactionError(ctx, err, log.BuildID, in.BuildID)
		}
		if err != nil {
			log.FromContext(ctx).Error("deleting build", log.BuildID, in.BuildID, log.Error, err)
			return nil, schema.DeleteBuildOutput{}, errors.New("failed to delete build")
		}

		return nil, schema.DeleteBuildOutput{}, nil
	}
}

func handleAddBuildImage(
	buildRepo repository.BuildRepository,
	images repository.BuildImageStore,
	uploads *uploadlimit.Limiter,
) mcp.ToolHandlerFor[schema.AddBuildImageInput, schema.AddBuildImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.AddBuildImageInput) (*mcp.CallToolResult, schema.AddBuildImageOutput, error) {
		if err := lookupErrors(lookup.ValidateImageContentType(ctx, in.ContentType)); err != nil {
			return nil, schema.AddBuildImageOutput{}, err
		}

		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.AddBuildImageOutput{}, err
		}

		b, err := buildRepo.Get(ctx, ownerID, in.BuildID)
		if mutErr := handleMutationError(ctx, err, log.BuildID, in.BuildID); mutErr != nil {
			return nil, schema.AddBuildImageOutput{}, mutErr
		}

		if err := galleryFull(len(b.Images)); err != nil {
			return nil, schema.AddBuildImageOutput{}, err
		}

		if err := reserveUpload(ctx, uploads, log.BuildID, in.BuildID); err != nil {
			return nil, schema.AddBuildImageOutput{}, err
		}

		imageID := uuid.NewString()

		key, err := repository.NewBuildImageKey(ctx, in.BuildID, imageID)
		if err != nil {
			log.FromContext(ctx).Error("building build image key", log.BuildID, in.BuildID, log.Error, err)
			return nil, schema.AddBuildImageOutput{}, errors.New("failed to add build image")
		}

		uploadURL, err := images.PresignPut(ctx, key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(ctx).Error("presigning build image upload", log.BuildID, in.BuildID, log.Error, err)
			return nil, schema.AddBuildImageOutput{}, errors.New("failed to add build image")
		}

		err = buildRepo.AddImage(ctx, in.BuildID, repository.BuildImage{ImageID: imageID, Path: key})
		if mutErr := handleMutationError(ctx, err, log.BuildID, in.BuildID); mutErr != nil {
			return nil, schema.AddBuildImageOutput{}, mutErr
		}

		return nil, schema.AddBuildImageOutput{ImageID: imageID, UploadURL: uploadURL}, nil
	}
}

func handleListBuildImages(
	repo repository.BuildRepository,
	images repository.BuildImageStore,
) mcp.ToolHandlerFor[schema.ListBuildImagesInput, schema.ListBuildImagesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ListBuildImagesInput) (*mcp.CallToolResult, schema.ListBuildImagesOutput, error) {
		b, err := ownedReadable(ctx, repo.Get, func(b repository.Build) repository.Visibility { return b.Visibility },
			"build", errBuildNotFound, log.BuildID, in.UserID, in.BuildID)
		if err != nil {
			return nil, schema.ListBuildImagesOutput{}, err
		}

		out, err := repomcp.Build{Images: images}.ImagesToMCP(ctx, *b, authz.IsOwner(ctx, b.UserID))
		if err != nil {
			log.FromContext(ctx).Error("mapping build images to MCP", log.Error, err, log.BuildID, in.BuildID)
			return nil, schema.ListBuildImagesOutput{}, errors.New("failed to list build images")
		}

		return nil, schema.ListBuildImagesOutput{Images: out}, nil
	}
}

func handleReorderBuildImages(buildRepo repository.BuildRepository) mcp.ToolHandlerFor[schema.ReorderBuildImagesInput, schema.ReorderBuildImagesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ReorderBuildImagesInput) (*mcp.CallToolResult, schema.ReorderBuildImagesOutput, error) {
		err := buildRepo.ReorderImages(ctx, in.BuildID, in.ImageIDs)
		return nil, schema.ReorderBuildImagesOutput{}, handleReorderImagesError(ctx, err, log.BuildID, in.BuildID)
	}
}

func handleDeleteBuildImage(
	buildRepo repository.BuildRepository,
	images repository.BuildImageStore,
) mcp.ToolHandlerFor[schema.DeleteBuildImageInput, schema.DeleteBuildImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteBuildImageInput) (*mcp.CallToolResult, schema.DeleteBuildImageOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteBuildImageOutput{}, err
		}

		b, err := buildRepo.Get(ctx, ownerID, in.BuildID)
		if mutErr := handleMutationError(ctx, err, log.BuildID, in.BuildID); mutErr != nil {
			return nil, schema.DeleteBuildImageOutput{}, mutErr
		}

		entry, ok := b.Images[in.ImageID]
		if !ok {
			return nil, schema.DeleteBuildImageOutput{}, nil
		}

		if err := images.Delete(ctx, entry.Path); err != nil {
			log.FromContext(ctx).Error("deleting build image object", log.BuildID, in.BuildID, log.Error, err)
			return nil, schema.DeleteBuildImageOutput{}, errors.New("failed to delete build image")
		}

		_, err = buildRepo.DeleteImage(ctx, in.BuildID, in.ImageID)
		if mutErr := handleClearImageError(ctx, err, log.BuildID, in.BuildID); mutErr != nil {
			return nil, schema.DeleteBuildImageOutput{}, mutErr
		}

		return nil, schema.DeleteBuildImageOutput{}, nil
	}
}
