package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/roguekeyboards/mykeebs-api/internal/authz"
	"github.com/roguekeyboards/mykeebs-api/internal/availability"
	"github.com/roguekeyboards/mykeebs-api/internal/cascadedelete"
	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/schema"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/repomcp"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

var errSwitchNotFound = errors.New("switch not found")

var errSwitchAlreadyExists = errors.New("switch already exists")

var listSwitchesTool = &mcp.Tool{
	Name:        "list_switches",
	Description: "Lists switches in a user's collection. Returns an abbreviated shape; call get_switch for a single switch's full details. Omit user_id to list your own switches. To find switches for a new build, set min_available_quantity to the number it needs and keep paging until next_cursor is empty.",
}

var getSwitchTool = &mcp.Tool{
	Name:        "get_switch",
	Description: "Returns the full details of one switch. Omit user_id to read from your own collection.",
}

var createSwitchTool = &mcp.Tool{
	Name:        "create_switch",
	Description: "Adds a switch to your own collection. type, material, spring.material, purchase vendor/status, and mods film brand/material, stem material/lube and spring material/lube must be approved lookup values - call list_lookups and get_lookup to see them.",
}

var splitSwitchTool = &mcp.Tool{
	Name:        "split_switch",
	Description: "Splits modded switches off one of your switches into a new switch: a copy with the given mods and count switches from each listed Delivered purchase, taking that share of the purchase's price. The original keeps the rest of each purchase, or loses it if all of it was taken. Its approved image is copied. The mods' lookup fields must be approved lookup values, as in create_switch. If it fails because the switch changed, get_switch before retrying: the split may already have happened.",
}

var updateSwitchTool = &mcp.Tool{
	Name:        "update_switch",
	Description: "Replaces a switch in your own collection. Every field is replaced, so omitting an optional field clears it; send the full switch, not just the fields you want to change.",
}

var deleteSwitchTool = &mcp.Tool{
	Name:        "delete_switch",
	Description: "Removes a switch from your own collection. Idempotent: deleting a switch that isn't there succeeds. on_delete controls what happens if a build still references this switch: \"block\" (default) fails and lists the blocking build ids; \"cascade\" deletes the switch and every referencing build.",
}

var setSwitchImageTool = &mcp.Tool{
	Name:        "set_switch_image",
	Description: "Mints a presigned URL to upload a switch's image to. Doesn't upload the image itself - PUT the image bytes to the returned single-use upload_url with content_type as the Content-Type header, an If-None-Match: * header, and a body of exactly size_bytes. The image must be a WebP, at most 2560px on its longest side and at most 1.5 MB: convert or resize it first, or tell the user it can't be uploaded. If uploads are unavailable, this fails without a URL; try again later. A new image is visible only to you until it's approved. A rejected image is shown only to you, with the reason, until you replace or delete it.",
}

var deleteSwitchImageTool = &mcp.Tool{
	Name:        "delete_switch_image",
	Description: "Removes a switch's image. Idempotent: deleting a switch's image when it doesn't have one succeeds.",
}

func handleListSwitches(
	repo repository.SwitchRepository,
	buildRepo repository.BuildRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.ListSwitchesInput, schema.ListSwitchesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.ListSwitchesInput) (*mcp.CallToolResult, schema.ListSwitchesOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.ListSwitchesOutput{}, err
		}

		visibilities := authz.ReadableVisibilities(ctx, ownerID)

		switches, nextCursor, err := repo.List(ctx, ownerID, visibilities, listLimit(in.Limit), in.Cursor)
		if errors.Is(err, repository.ErrInvalidCursor) {
			return nil, schema.ListSwitchesOutput{}, errors.New("invalid cursor; restart from the first page")
		}
		if err != nil {
			log.FromContext(ctx).Error("listing switches", log.Error, err)
			return nil, schema.ListSwitchesOutput{}, errors.New("failed to list switches")
		}

		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err)
			return nil, schema.ListSwitchesOutput{}, errors.New("failed to list switches")
		}

		usage, err := availability.Load(ctx, buildRepo, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("loading build usage", log.Error, err)
			return nil, schema.ListSwitchesOutput{}, errors.New("failed to list switches")
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		items := make([]schema.SwitchSummary, 0, len(switches))
		for _, sw := range switches {
			item := repomcp.Switch{}.ToMCPSummary(sw, isOwner, ownerPrefs, usage)
			if in.MinAvailableQuantity != nil && item.AvailableQuantity < *in.MinAvailableQuantity {
				continue
			}
			items = append(items, item)
		}

		return nil, schema.ListSwitchesOutput{Switches: items, NextCursor: nextCursor}, nil
	}
}

func handleGetSwitch(
	repo repository.SwitchRepository,
	images repository.SwitchImageStore,
	buildRepo repository.BuildRepository,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.GetSwitchInput, schema.GetSwitchOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.GetSwitchInput) (*mcp.CallToolResult, schema.GetSwitchOutput, error) {
		ownerID, err := resolveOwnerID(ctx, in.UserID)
		if err != nil {
			return nil, schema.GetSwitchOutput{}, err
		}

		sw, err := ownedReadable(ctx, repo.Get, func(sw repository.Switch) repository.Visibility { return sw.Visibility },
			"switch", errSwitchNotFound, log.SwitchID, in.UserID, in.SwitchID)
		if err != nil {
			return nil, schema.GetSwitchOutput{}, err
		}

		isOwner := authz.IsOwner(ctx, ownerID)
		ownerPrefs, err := prefs.GetPreferences(ctx, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.SwitchID, in.SwitchID)
			return nil, schema.GetSwitchOutput{}, errors.New("failed to get switch")
		}

		usage, err := availability.Load(ctx, buildRepo, ownerID)
		if err != nil {
			log.FromContext(ctx).Error("loading build usage", log.Error, err, log.SwitchID, in.SwitchID)
			return nil, schema.GetSwitchOutput{}, errors.New("failed to get switch")
		}

		out, err := repomcp.Switch{Images: images}.ToMCP(ctx, *sw, isOwner, ownerPrefs, usage)
		if err != nil {
			log.FromContext(ctx).Error("mapping switch to MCP", log.Error, err, log.SwitchID, in.SwitchID)
			return nil, schema.GetSwitchOutput{}, errors.New("failed to get switch")
		}

		return nil, schema.GetSwitchOutput{Switch: out}, nil
	}
}

func handleCreateSwitch(
	switchRepo repository.SwitchRepository,
	images repository.SwitchImageStore,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.CreateSwitchInput, schema.CreateSwitchOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.CreateSwitchInput) (*mcp.CallToolResult, schema.CreateSwitchOutput, error) {
		sw, err := validatedSwitch(ctx, in.SwitchInput)
		if err != nil {
			return nil, schema.CreateSwitchOutput{}, err
		}

		sw.ID = uuid.NewString()

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.SwitchID, sw.ID)
			return nil, schema.CreateSwitchOutput{}, errors.New("failed to create switch")
		}

		created, err := switchRepo.Create(ctx, sw)
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, schema.CreateSwitchOutput{}, errSwitchAlreadyExists
		}
		if err != nil {
			log.FromContext(ctx).Error("creating switch", log.SwitchID, sw.ID, log.Error, err)
			return nil, schema.CreateSwitchOutput{}, errors.New("failed to create switch")
		}

		// No build can use a switch that didn't exist until now.
		out, err := repomcp.Switch{Images: images}.ToMCP(ctx, *created, true, ownerPrefs, availability.Usage{})
		if err != nil {
			log.FromContext(ctx).Error("mapping switch to MCP", log.Error, err, log.SwitchID, created.ID)
			return nil, schema.CreateSwitchOutput{}, errors.New("failed to create switch")
		}

		return nil, schema.CreateSwitchOutput{Switch: out}, nil
	}
}

func handleUpdateSwitch(
	switchRepo repository.SwitchRepository,
	images repository.SwitchImageStore,
	buildRepo repository.BuildRepository,
	publisher imagepublish.Syncer,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.UpdateSwitchInput, schema.UpdateSwitchOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.UpdateSwitchInput) (*mcp.CallToolResult, schema.UpdateSwitchOutput, error) {
		sw, err := validatedSwitch(ctx, in.SwitchInput)
		if err != nil {
			return nil, schema.UpdateSwitchOutput{}, err
		}

		sw.ID = in.SwitchID

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.SwitchID, sw.ID)
			return nil, schema.UpdateSwitchOutput{}, errors.New("failed to update switch")
		}

		subject, err := callerSubject(ctx)
		if err != nil {
			return nil, schema.UpdateSwitchOutput{}, err
		}
		usage, err := availability.Load(ctx, buildRepo, subject)
		if err != nil {
			log.FromContext(ctx).Error("loading build usage", log.Error, err, log.SwitchID, sw.ID)
			return nil, schema.UpdateSwitchOutput{}, errors.New("failed to update switch")
		}

		updated, err := switchRepo.Update(ctx, sw)
		if mutErr := handleMutationError(ctx, err, log.SwitchID, sw.ID); mutErr != nil {
			return nil, schema.UpdateSwitchOutput{}, mutErr
		}

		syncPublicImages(ctx, publisher, imagekey.Switch, sw.ID)

		out, err := repomcp.Switch{Images: images}.ToMCP(ctx, *updated, true, ownerPrefs, usage)
		if err != nil {
			log.FromContext(ctx).Error("mapping switch to MCP", log.Error, err, log.SwitchID, in.SwitchID)
			return nil, schema.UpdateSwitchOutput{}, errors.New("failed to update switch")
		}

		return nil, schema.UpdateSwitchOutput{Switch: out}, nil
	}
}

func handleDeleteSwitch(
	switchRepo repository.SwitchRepository,
	buildRepo repository.BuildRepository,
	buildImages repository.BuildImageStore,
	switchImages repository.SwitchImageStore,
) mcp.ToolHandlerFor[schema.DeleteSwitchInput, schema.DeleteSwitchOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteSwitchInput) (*mcp.CallToolResult, schema.DeleteSwitchOutput, error) {
		onDelete, _ := cascadedelete.ParseOnDelete(in.OnDelete)

		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteSwitchOutput{}, err
		}

		result, err := cascadedelete.DeleteSwitch(ctx, switchRepo, buildRepo, buildImages, switchImages, ownerID, in.SwitchID, onDelete)
		if blocked, ok := errors.AsType[*cascadedelete.BlockedError](err); ok {
			return nil, schema.DeleteSwitchOutput{}, fmt.Errorf("switch is still referenced by builds: %s", strings.Join(blocked.BuildIDs, ", "))
		}
		if err != nil {
			log.FromContext(ctx).Error("deleting switch", log.SwitchID, in.SwitchID, log.Error, err)
			return nil, schema.DeleteSwitchOutput{}, errors.New("failed to delete switch")
		}

		return nil, schema.DeleteSwitchOutput{DeletedBuildIDs: result.DeletedBuildIDs}, nil
	}
}

func handleSetSwitchImage(
	switchRepo repository.SwitchRepository,
	images repository.SwitchImageStore,
	uploads *uploadlimit.Limiter,
) mcp.ToolHandlerFor[schema.SetSwitchImageInput, schema.SetSwitchImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.SetSwitchImageInput) (*mcp.CallToolResult, schema.SetSwitchImageOutput, error) {
		if err := lookupErrors(lookup.ValidateImageContentType(ctx, in.ContentType)); err != nil {
			return nil, schema.SetSwitchImageOutput{}, err
		}

		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.SetSwitchImageOutput{}, err
		}

		sw, err := switchRepo.Get(ctx, ownerID, in.SwitchID)
		if mutErr := handleMutationError(ctx, err, log.SwitchID, in.SwitchID); mutErr != nil {
			return nil, schema.SetSwitchImageOutput{}, mutErr
		}

		if err := reserveUpload(ctx, uploads, log.SwitchID, in.SwitchID); err != nil {
			return nil, schema.SetSwitchImageOutput{}, err
		}

		key, err := repository.NewSwitchImageKey(ctx, in.SwitchID, uuid.NewString())
		if err != nil {
			log.FromContext(ctx).Error("building switch image key", log.SwitchID, in.SwitchID, log.Error, err)
			return nil, schema.SetSwitchImageOutput{}, errors.New("failed to set switch image")
		}

		uploadURL, err := images.PresignPut(ctx, key, in.ContentType, in.SizeBytes)
		if err != nil {
			log.FromContext(ctx).Error("presigning switch image upload", log.SwitchID, in.SwitchID, log.Error, err)
			return nil, schema.SetSwitchImageOutput{}, errors.New("failed to set switch image")
		}

		if sw.ImagePath != nil {
			if err := images.Delete(ctx, *sw.ImagePath); err != nil {
				log.FromContext(ctx).Error("deleting previous switch image object", log.SwitchID, in.SwitchID, log.Error, err)
				return nil, schema.SetSwitchImageOutput{}, errors.New("failed to set switch image")
			}
		}

		err = switchRepo.SetImagePath(ctx, in.SwitchID, key)
		if mutErr := handleMutationError(ctx, err, log.SwitchID, in.SwitchID); mutErr != nil {
			return nil, schema.SetSwitchImageOutput{}, mutErr
		}

		return nil, schema.SetSwitchImageOutput{UploadURL: uploadURL}, nil
	}
}

func handleDeleteSwitchImage(
	switchRepo repository.SwitchRepository,
	images repository.SwitchImageStore,
) mcp.ToolHandlerFor[schema.DeleteSwitchImageInput, schema.DeleteSwitchImageOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.DeleteSwitchImageInput) (*mcp.CallToolResult, schema.DeleteSwitchImageOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.DeleteSwitchImageOutput{}, err
		}

		sw, err := switchRepo.Get(ctx, ownerID, in.SwitchID)
		if mutErr := handleMutationError(ctx, err, log.SwitchID, in.SwitchID); mutErr != nil {
			return nil, schema.DeleteSwitchImageOutput{}, mutErr
		}

		if sw.ImagePath == nil {
			return nil, schema.DeleteSwitchImageOutput{}, nil
		}

		if err := images.Delete(ctx, *sw.ImagePath); err != nil {
			log.FromContext(ctx).Error("deleting switch image object", log.SwitchID, in.SwitchID, log.Error, err)
			return nil, schema.DeleteSwitchImageOutput{}, errors.New("failed to delete switch image")
		}

		_, err = switchRepo.ClearImagePath(ctx, in.SwitchID)
		if mutErr := handleClearImageError(ctx, err, log.SwitchID, in.SwitchID); mutErr != nil {
			return nil, schema.DeleteSwitchImageOutput{}, mutErr
		}

		return nil, schema.DeleteSwitchImageOutput{}, nil
	}
}

func validatedSwitch(
	ctx context.Context,
	in schema.SwitchInput,
) (repository.Switch, error) {
	sw := repomcp.Switch{}.FromMCP(in)

	if err := lookupErrors(lookup.ValidateSwitch(ctx, sw)); err != nil {
		return repository.Switch{}, err
	}
	if err := purchaseErrors(purchasevalidate.BulkPurchases(sw.Purchases)); err != nil {
		return repository.Switch{}, err
	}

	return sw, nil
}

func handleSplitSwitch(
	switchRepo repository.SwitchRepository,
	images repository.SwitchImageStore,
	publisher imagepublish.Syncer,
	prefs repository.PreferencesReader,
) mcp.ToolHandlerFor[schema.SplitSwitchInput, schema.SplitSwitchOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in schema.SplitSwitchInput) (*mcp.CallToolResult, schema.SplitSwitchOutput, error) {
		ownerID, err := resolveOwnerID(ctx, "")
		if err != nil {
			return nil, schema.SplitSwitchOutput{}, err
		}

		ownerPrefs, err := callerPreferences(ctx, prefs)
		if err != nil {
			log.FromContext(ctx).Error("getting owner preferences", log.Error, err, log.SwitchID, in.SwitchID)
			return nil, schema.SplitSwitchOutput{}, errors.New("failed to split switch")
		}

		created, fieldErrs, err := switchsplit.Split(ctx, switchRepo, images, publisher, ownerID, in.SwitchID, repomcp.Switch{}.SplitFromMCP(in))
		switch {
		case errors.Is(err, repository.ErrNotFound):
			return nil, schema.SplitSwitchOutput{}, errSwitchNotFound
		case errors.Is(err, repository.ErrMutationConflict):
			return nil, schema.SplitSwitchOutput{}, errors.New("the switch's purchases changed while it was being split; get_switch before trying again")
		case err != nil:
			log.FromContext(ctx).Error("splitting switch", log.Error, err, log.SwitchID, in.SwitchID)
			return nil, schema.SplitSwitchOutput{}, errors.New("failed to split switch")
		case len(fieldErrs) > 0:
			return nil, schema.SplitSwitchOutput{}, splitErrors(fieldErrs)
		}

		// No build can use a switch that didn't exist until now.
		out, err := repomcp.Switch{Images: images}.ToMCP(ctx, *created, true, ownerPrefs, availability.Usage{})
		if err != nil {
			log.FromContext(ctx).Error("mapping switch to MCP", log.Error, err, log.SwitchID, created.ID)
			return nil, schema.SplitSwitchOutput{}, errors.New("failed to split switch")
		}

		return nil, schema.SplitSwitchOutput{Switch: out}, nil
	}
}
