package schema

// BuildSwitchEntry is one entry in BuildInput.Switches.
type BuildSwitchEntry struct {
	Switch string `json:"switch" jsonschema:"the id of one of the build owner's switches"`
	Count  int    `json:"count" jsonschema:"how many of this switch are installed"`
}

// BuildECPartEntry is one entry in BuildInput.ECParts.
type BuildECPartEntry struct {
	ECPart string `json:"ec_part" jsonschema:"the id of one of the build owner's EC parts"`
	Count  int    `json:"count" jsonschema:"how many of this part are installed"`
}

// BuildKeycapKitEntry is one entry in BuildInput.KeycapKits.
type BuildKeycapKitEntry struct {
	KeycapSet string `json:"keycap_set" jsonschema:"the id of one of the build owner's keycap sets"`
	Kit       string `json:"kit" jsonschema:"the kit_id of one of that keycap set's kits"`
}

// BuildStabs is Build.Stabs.
type BuildStabs struct {
	Name      *string  `json:"name,omitempty" jsonschema:"the stabilizer's name; must be an approved build_stabilizer lookup value"`
	MountType *string  `json:"mount_type,omitempty" jsonschema:"how the stabilizer is mounted; must be an approved build_stabilizer_mount_type lookup value"`
	Price     *float64 `json:"price,omitempty" jsonschema:"price paid"`
	Currency  *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
}

// BuildStabsInput is the writable form of BuildStabs.
type BuildStabsInput struct {
	Name      *string  `json:"name,omitempty" jsonschema:"the stabilizer's name; must be an approved build_stabilizer lookup value"`
	MountType *string  `json:"mount_type,omitempty" jsonschema:"how the stabilizer is mounted; must be an approved build_stabilizer_mount_type lookup value"`
	Price     *float64 `json:"price,omitempty" jsonschema:"price paid"`
}

// BuildCaseMountType is BuildInput.CaseMountType.
type BuildCaseMountType struct {
	Type      *string `json:"type,omitempty" jsonschema:"the mount style; must be an approved build_case_mount_type lookup value"`
	Durometer *string `json:"durometer,omitempty" jsonschema:"gasket/o-ring hardness; must be an approved build_durometer lookup value, and is only allowed with a type whose build_case_mount_type lookup value has supports_durometer set"`
}

// BuildInput is the writable half of a build. Its images have their own tools.
type BuildInput struct {
	Keyboard      string                `json:"keyboard" jsonschema:"the id of one of your keyboards"`
	BuildType     string                `json:"build_type,omitempty" jsonschema:"the switch platform: an approved build_type lookup value, MX when omitted; an EC build lists ec_parts and no switches, any other lists switches and no ec_parts"`
	Plate         *string               `json:"plate,omitempty" jsonschema:"the installed plate: the id of one of the keyboard's plates"`
	PCB           *string               `json:"pcb,omitempty" jsonschema:"the installed PCB: the id of one of the keyboard's pcbs"`
	CaseMountType *BuildCaseMountType   `json:"case_mount_type,omitempty" jsonschema:"the case's mounting style"`
	Stabs         *BuildStabsInput      `json:"stabs,omitempty" jsonschema:"the stabilizers used"`
	Foam          *bool                 `json:"foam,omitempty" jsonschema:"whether the build has case foam"`
	Switches      []BuildSwitchEntry    `json:"switches,omitempty" jsonschema:"the switches used and how many of each"`
	ECParts       []BuildECPartEntry    `json:"ec_parts,omitempty" jsonschema:"the EC parts used and how many of each"`
	KeycapKits    []BuildKeycapKitEntry `json:"keycap_kits,omitempty" jsonschema:"the keycap kits used"`
	Artisans      []string              `json:"artisans,omitempty" jsonschema:"the ids of your artisans on this build, each listed at most once"`
	BuildDate     *string               `json:"build_date,omitempty" jsonschema:"when the build was assembled (YYYY-MM-DD)"`
	Notes         *string               `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility    string                `json:"visibility" jsonschema:"who can read this build: public (anyone), authenticated (any signed-in user) or private (only you)"`
}

// Build is a build as the MCP tools return it.
type Build struct {
	ID            string                `json:"id" jsonschema:"the build's unique id"`
	Keyboard      string                `json:"keyboard" jsonschema:"the id of the keyboard this build is based on"`
	BuildType     string                `json:"build_type" jsonschema:"the switch platform, e.g. MX or EC"`
	Plate         *string               `json:"plate,omitempty" jsonschema:"the id of the keyboard's plate that's installed"`
	PCB           *string               `json:"pcb,omitempty" jsonschema:"the id of the keyboard's PCB that's installed"`
	CaseMountType *BuildCaseMountType   `json:"case_mount_type,omitempty" jsonschema:"the case's mounting style"`
	Stabs         *BuildStabs           `json:"stabs,omitempty" jsonschema:"the stabilizers used"`
	Foam          *bool                 `json:"foam,omitempty" jsonschema:"whether the build has case foam"`
	Switches      []BuildSwitchEntry    `json:"switches,omitempty" jsonschema:"the switches used and how many of each"`
	ECParts       []BuildECPartEntry    `json:"ec_parts,omitempty" jsonschema:"the EC parts used and how many of each"`
	KeycapKits    []BuildKeycapKitEntry `json:"keycap_kits,omitempty" jsonschema:"the keycap kits used"`
	Artisans      []string              `json:"artisans,omitempty" jsonschema:"the ids of the artisans on this build; call get_artisan for their details"`
	BuildDate     *string               `json:"build_date,omitempty" jsonschema:"when the build was assembled (YYYY-MM-DD)"`
	Notes         *string               `json:"notes,omitempty" jsonschema:"free-form notes"`
	TotalCost     *float64              `json:"total_cost,omitempty" jsonschema:"sum of the known prices of the keyboard, plate, PCB, switches or EC parts, keycap kits, artisans and stabs, so it undercounts when any are unpriced; absent when none is priced, and for anyone but the owner unless the owner's show_price_to_others is set"`
	Currency      *string               `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for total_cost; present exactly when total_cost is"`
	Visibility    *string               `json:"visibility,omitempty" jsonschema:"who can read this build: public, authenticated or private; only present for the build's owner"`
	HasImages     bool                  `json:"has_images" jsonschema:"whether this build has any images you can see; call list_build_images for their ids and URLs"`
}

// CreateBuildInput is the create_build tool's input.
type CreateBuildInput struct {
	BuildInput
}

// CreateBuildOutput is the create_build tool's output.
type CreateBuildOutput struct {
	Build Build `json:"build" jsonschema:"the created build"`
}

// UpdateBuildInput is the update_build tool's input.
type UpdateBuildInput struct {
	BuildInput
	BuildID string `json:"build_id" jsonschema:"the id of the build to replace"`
}

// UpdateBuildOutput is the update_build tool's output.
type UpdateBuildOutput struct {
	Build Build `json:"build" jsonschema:"the updated build"`
}

// DeleteBuildInput is the delete_build tool's input.
type DeleteBuildInput struct {
	BuildID string `json:"build_id" jsonschema:"the id of the build to delete"`
}

// DeleteBuildOutput is the delete_build tool's output.
type DeleteBuildOutput struct{}

// GetBuildInput is the get_build tool's input.
type GetBuildInput struct {
	BuildID string `json:"build_id" jsonschema:"the build's unique id"`
	UserID  string `json:"user_id,omitempty" jsonschema:"the owner's user_id; omit for your own"`
}

// GetBuildOutput is the get_build tool's output.
type GetBuildOutput struct {
	Build Build `json:"build" jsonschema:"the requested build"`
}

// ListBuildsInput is the list_builds tool's input.
type ListBuildsInput struct {
	UserID     string `json:"user_id,omitempty" jsonschema:"whose collection to list, by user_id from list_profiles; omit for your own"`
	KeyboardID string `json:"keyboard_id,omitempty" jsonschema:"if set, only return builds of this keyboard"`
	Limit      *int   `json:"limit,omitempty" jsonschema:"maximum number of builds to return (1-100, default 20)"`
	Cursor     string `json:"cursor,omitempty" jsonschema:"resume from a previous call's next_cursor"`
}

// ListBuildsOutput is the list_builds tool's output.
type ListBuildsOutput struct {
	Builds     []BuildSummary `json:"builds" jsonschema:"the builds in this page"`
	NextCursor string         `json:"next_cursor,omitempty" jsonschema:"pass as cursor to fetch the next page; empty when there are no more"`
}

// BuildSummary is the reduced build shape list_builds returns.
type BuildSummary struct {
	ID         string                `json:"id" jsonschema:"the build's unique id"`
	KeyboardID string                `json:"keyboard_id" jsonschema:"the id of the build's keyboard"`
	BuildType  string                `json:"build_type" jsonschema:"the switch platform, e.g. MX or EC"`
	BuildDate  *string               `json:"build_date,omitempty" jsonschema:"when the build was assembled (YYYY-MM-DD)"`
	HasImages  bool                  `json:"has_images" jsonschema:"whether this build has any images you can see"`
	Keyboard   *BuildSummaryKeyboard `json:"keyboard,omitempty" jsonschema:"the build's keyboard's brand and name"`
	TotalCost  *float64              `json:"total_cost,omitempty" jsonschema:"sum of the known prices of the keyboard, plate, PCB, switches or EC parts, keycap kits, artisans and stabs, so it undercounts when any are unpriced; absent when none is priced, for the owner unless their show_price_to_me is set, and for anyone else unless the owner's show_price_to_others is"`
	Currency   *string               `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for total_cost; present exactly when total_cost is"`
	Visibility *string               `json:"visibility,omitempty" jsonschema:"who can read this build: public, authenticated or private; only present for the build's owner"`
}

// BuildSummaryKeyboard is BuildSummary's denormalized keyboard reference.
type BuildSummaryKeyboard struct {
	Brand string `json:"brand" jsonschema:"the keyboard's brand"`
	Name  string `json:"name" jsonschema:"the keyboard's name"`
}

// AddBuildImageInput is the add_build_image tool's input.
type AddBuildImageInput struct {
	BuildID     string `json:"build_id" jsonschema:"the id of the build to add an image to"`
	ContentType string `json:"content_type" jsonschema:"must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB); the upload must send exactly this many bytes"`
}

// AddBuildImageOutput is the add_build_image tool's output.
type AddBuildImageOutput struct {
	ImageID   string `json:"image_id" jsonschema:"the newly-created image's id"`
	UploadURL string `json:"upload_url" jsonschema:"a presigned URL to PUT the image bytes to; single-use and short-lived, so don't store it"`
}

// ReorderBuildImagesInput is the reorder_build_images tool's input.
type ReorderBuildImagesInput struct {
	BuildID  string   `json:"build_id" jsonschema:"the id of the build whose images to reorder"`
	ImageIDs []string `json:"image_ids" jsonschema:"the id of every image on the build, in the new order, from list_build_images"`
}

// ReorderBuildImagesOutput is the reorder_build_images tool's output.
type ReorderBuildImagesOutput struct{}

// DeleteBuildImageInput is the delete_build_image tool's input.
type DeleteBuildImageInput struct {
	BuildID string `json:"build_id" jsonschema:"the id of the build the image belongs to"`
	ImageID string `json:"image_id" jsonschema:"the id of the image to remove, from list_build_images or add_build_image"`
}

// DeleteBuildImageOutput is the delete_build_image tool's output.
type DeleteBuildImageOutput struct{}

// ListBuildImagesInput is the list_build_images tool's input.
type ListBuildImagesInput struct {
	BuildID string `json:"build_id" jsonschema:"the id of the build to list images for"`
	UserID  string `json:"user_id,omitempty" jsonschema:"the owner's user_id; omit for your own"`
}

// ListBuildImagesOutput is the list_build_images tool's output.
type ListBuildImagesOutput struct {
	Images []BuildImage `json:"images" jsonschema:"the build's images, in display order; the first approved one is its cover"`
}

// BuildImage is one image on file for a build.
type BuildImage struct {
	ImageID         string  `json:"image_id" jsonschema:"the image's id"`
	URL             *string `json:"url,omitempty" jsonschema:"a URL to download the image from: permanent for a public item, otherwise signed and valid for 12 to 24 hours, so don't store it. Absent unless the image is approved"`
	Status          *string `json:"status,omitempty" jsonschema:"the image's moderation status: pending, approved or rejected; only present for the build's owner"`
	RejectionReason *string `json:"rejection_reason,omitempty" jsonschema:"why the image was rejected: a moderation label, not_webp, too_large (longest side over 2560px) or unprocessable; only present for the build's owner"`
}
