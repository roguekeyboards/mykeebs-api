package schema

// ListKeycapSetsInput is the list_keycap_sets tool input.
type ListKeycapSetsInput struct {
	UserID string `json:"user_id,omitempty" jsonschema:"whose collection to list, by user_id from list_profiles; omit for your own"`
	Limit  *int   `json:"limit,omitempty" jsonschema:"maximum number of keycap sets to return (1-100, default 20)"`
	Cursor string `json:"cursor,omitempty" jsonschema:"resume from a previous call's next_cursor"`

	AvailableOnly bool `json:"available_only,omitempty" jsonschema:"only return sets that are available for a new build; filters each page, so a page can be short or even empty while next_cursor is set"`
}

// ListKeycapSetsOutput is the list_keycap_sets tool output.
type ListKeycapSetsOutput struct {
	KeycapSets []KeycapSetSummary `json:"keycap_sets" jsonschema:"the keycap sets in this page"`
	NextCursor string             `json:"next_cursor,omitempty" jsonschema:"pass as cursor to fetch the next page; empty when there are no more"`
}

// KeycapSetSummary is the reduced keycap set shape list_keycap_sets returns.
type KeycapSetSummary struct {
	ID                 string   `json:"id" jsonschema:"the keycap set's unique id"`
	Brand              string   `json:"brand" jsonschema:"the set's designer or brand; where it was bought is each kit's purchase.vendor"`
	Name               string   `json:"name" jsonschema:"the keycap set's name"`
	Profile            *string  `json:"profile,omitempty" jsonschema:"the keycap set's profile, e.g. Cherry/CYL or OEM"`
	PrimaryKitID       *string  `json:"primary_kit_id,omitempty" jsonschema:"the kit_id of the kit whose image represents this set, if one is designated and still exists"`
	PrimaryKitHasImage bool     `json:"primary_kit_has_image" jsonschema:"whether the primary kit has an image you can see"`
	OrderStatus        *string  `json:"order_status,omitempty" jsonschema:"the least-progressed purchase.order_status across kits (Planned < Ordered < Shipped < Delivered); a Cancelled kit is ignored unless every kit is Cancelled"`
	Available          bool     `json:"available" jsonschema:"whether the set is free for a new build: one of its base kits is Delivered and not on any keyboard's current build (its newest by build_date). The base kits are the primary kit if set, else the only kit, else every kit whose name contains base, case-insensitively"`
	TotalCost          *float64 `json:"total_cost,omitempty" jsonschema:"sum of the kits' known prices, so it undercounts when any is unpriced; present for the owner only if their show_price_to_me preference is set, and for any other caller only if the owner's show_price_to_others is"`
	Currency           *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for total_cost; present exactly when total_cost is"`
	Visibility         *string  `json:"visibility,omitempty" jsonschema:"who can read this keycap set: public, authenticated or private; only present for the set's owner"`
}

// GetKeycapSetInput is the get_keycap_set tool input.
type GetKeycapSetInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the keycap set's unique id"`
	UserID      string `json:"user_id,omitempty" jsonschema:"the owner's user_id; omit for your own"`
}

// GetKeycapSetOutput is the get_keycap_set tool output.
type GetKeycapSetOutput struct {
	KeycapSet KeycapSet `json:"keycap_set" jsonschema:"the requested keycap set"`
}

// KeycapSet is the full keycap set shape, including its kits.
// PrimaryKitID is nil if never set or if the kit it named no longer exists.
type KeycapSet struct {
	ID           string      `json:"id" jsonschema:"the keycap set's unique id"`
	Brand        string      `json:"brand" jsonschema:"the set's designer or brand; where it was bought is each kit's purchase.vendor"`
	Name         string      `json:"name" jsonschema:"the keycap set's name"`
	Profile      *string     `json:"profile,omitempty" jsonschema:"the keycap set's profile, e.g. Cherry/CYL or OEM"`
	Material     *string     `json:"material,omitempty" jsonschema:"what the keycaps are made of"`
	LegendMethod *string     `json:"legend_method,omitempty" jsonschema:"how the legends are applied, e.g. Doubleshot or Dye-Sublimation"`
	Notes        *string     `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility   *string     `json:"visibility,omitempty" jsonschema:"who can read this keycap set: public, authenticated or private; only present for the set's owner"`
	Kits         []KeycapKit `json:"kits,omitempty" jsonschema:"the kits purchased as part of this set"`
	PrimaryKitID *string     `json:"primary_kit_id,omitempty" jsonschema:"the kit_id of the kit whose image represents this set"`
	OrderStatus  *string     `json:"order_status,omitempty" jsonschema:"the least-progressed purchase.order_status across kits (Planned < Ordered < Shipped < Delivered); a Cancelled kit is ignored unless every kit is Cancelled"`
	Available    bool        `json:"available" jsonschema:"whether the set is free for a new build: one of its base kits is Delivered and not on any keyboard's current build (its newest by build_date). The base kits are the primary kit if set, else the only kit, else every kit whose name contains base, case-insensitively"`
	TotalCost    *float64    `json:"total_cost,omitempty" jsonschema:"sum of the kits' known prices, so it undercounts when any is unpriced"`
	Currency     *string     `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for total_cost; present exactly when total_cost is"`
}

// KeycapKit is one purchase within a keycap set.
type KeycapKit struct {
	KitID    string             `json:"kit_id" jsonschema:"the kit's id, unique within its keycap set"`
	Name     string             `json:"name" jsonschema:"the kit's name, e.g. Base or Novelties"`
	HasImage bool               `json:"has_image" jsonschema:"whether this kit has an image you can see"`
	ImageURL *string            `json:"image_url,omitempty" jsonschema:"a URL to download the image from: permanent for a public item, otherwise signed and valid for 12 to 24 hours, so don't store it. Absent unless the image is approved"`
	Purchase *KeycapKitPurchase `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`

	ImageStatus          *string `json:"image_status,omitempty" jsonschema:"the image's moderation status: pending, approved or rejected; only present for the set's owner"`
	ImageRejectionReason *string `json:"image_rejection_reason,omitempty" jsonschema:"why the image was rejected: a moderation label, not_webp, too_large (longest side over 2560px) or unprocessable; only present for the set's owner"`
}

// KeycapKitPurchase is a kit's purchase and order lifecycle.
type KeycapKitPurchase struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the kit was bought"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	Currency              *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD)"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD)"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. Ordered or Delivered"`
}

// KeycapKitPurchaseInput is the writable form of KeycapKitPurchase.
type KeycapKitPurchaseInput struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the kit was bought; must be an approved vendor lookup value"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD); can't be before order_date"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD), e.g. the last day of the quarter a group buy lists; can't be before order_date"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands; must be an approved order_status lookup value"`
}

// KeycapSetInput is the writable half of a keycap set, shared by
// create_keycap_set and update_keycap_set. Kits have their own tools.
type KeycapSetInput struct {
	Brand        string  `json:"brand" jsonschema:"the set's designer or brand; where it was bought is each kit's purchase.vendor"`
	Name         string  `json:"name" jsonschema:"the keycap set's name"`
	Profile      *string `json:"profile,omitempty" jsonschema:"the keycap set's profile; must be an approved keycap_profile lookup value"`
	Material     *string `json:"material,omitempty" jsonschema:"what the keycaps are made of; must be an approved keycap_material lookup value"`
	LegendMethod *string `json:"legend_method,omitempty" jsonschema:"how the legends are applied; must be an approved keycap_legend_method lookup value"`
	Notes        *string `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility   string  `json:"visibility" jsonschema:"who can read this keycap set: public (anyone), authenticated (any signed-in user) or private (only you)"`
}

// CreateKeycapSetInput is the create_keycap_set tool input.
type CreateKeycapSetInput struct {
	KeycapSetInput
}

// CreateKeycapSetOutput is the create_keycap_set tool output.
type CreateKeycapSetOutput struct {
	KeycapSet KeycapSet `json:"keycap_set" jsonschema:"the created keycap set"`
}

// UpdateKeycapSetInput is the update_keycap_set tool input. Every field is
// replaced, so omitting an optional field clears it. Kits are left untouched.
type UpdateKeycapSetInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set to replace"`
	KeycapSetInput
}

// UpdateKeycapSetOutput is the update_keycap_set tool output.
type UpdateKeycapSetOutput struct {
	KeycapSet KeycapSet `json:"keycap_set" jsonschema:"the updated keycap set"`
}

// DeleteKeycapSetInput is the delete_keycap_set tool input. OnDelete "block" (the default)
// fails if a build still uses a kit in the set; "cascade" also deletes those builds.
type DeleteKeycapSetInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set to delete"`
	OnDelete    string `json:"on_delete,omitempty" jsonschema:"how to handle a set still referenced by a build: block (default) or cascade"`
}

// DeleteKeycapSetOutput is the delete_keycap_set tool output. DeletedBuildIDs lists the
// builds a cascade deleted.
type DeleteKeycapSetOutput struct {
	DeletedBuildIDs []string `json:"deleted_build_ids,omitempty" jsonschema:"ids of builds also deleted, when on_delete was cascade"`
}

// KeycapKitInput is the writable half of a kit, shared by create_keycap_kit
// and update_keycap_kit. A kit's image has its own tools.
type KeycapKitInput struct {
	Name     string                  `json:"name" jsonschema:"the kit's name, e.g. Base or Novelties"`
	Purchase *KeycapKitPurchaseInput `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Primary  *bool                   `json:"primary,omitempty" jsonschema:"omit to leave the set's primary kit designation untouched; true makes this kit primary, replacing whichever kit held it before; false clears the designation, but only if this kit is the current primary"`
}

// CreateKeycapKitInput is the create_keycap_kit tool input.
type CreateKeycapKitInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set to add the kit to"`
	KeycapKitInput
}

// CreateKeycapKitOutput is the create_keycap_kit tool output.
type CreateKeycapKitOutput struct {
	KeycapKit KeycapKit `json:"keycap_kit" jsonschema:"the created kit"`
}

// UpdateKeycapKitInput is the update_keycap_kit tool input. Every field is
// replaced, so omitting an optional field clears it. The kit's image is left
// untouched.
type UpdateKeycapKitInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set the kit belongs to"`
	KitID       string `json:"kit_id" jsonschema:"the id of the kit to replace"`
	KeycapKitInput
}

// UpdateKeycapKitOutput is the update_keycap_kit tool output.
type UpdateKeycapKitOutput struct {
	KeycapKit KeycapKit `json:"keycap_kit" jsonschema:"the updated kit"`
}

// DeleteKeycapKitInput is the delete_keycap_kit tool input. OnDelete "block" (the default)
// fails if a build still uses the kit; "cascade" also deletes those builds.
type DeleteKeycapKitInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set the kit belongs to"`
	KitID       string `json:"kit_id" jsonschema:"the id of the kit to delete"`
	OnDelete    string `json:"on_delete,omitempty" jsonschema:"how to handle a kit still referenced by a build: block (default) or cascade"`
}

// DeleteKeycapKitOutput is the delete_keycap_kit tool output. DeletedBuildIDs lists the
// builds a cascade deleted.
type DeleteKeycapKitOutput struct {
	DeletedBuildIDs []string `json:"deleted_build_ids,omitempty" jsonschema:"ids of builds also deleted, when on_delete was cascade"`
}

// SetKeycapKitImageInput is the set_keycap_kit_image tool input.
type SetKeycapKitImageInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set the kit belongs to"`
	KitID       string `json:"kit_id" jsonschema:"the id of the kit to set the image on"`
	ContentType string `json:"content_type" jsonschema:"must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB); the upload must send exactly this many bytes"`
}

// SetKeycapKitImageOutput is the set_keycap_kit_image tool output.
type SetKeycapKitImageOutput struct {
	UploadURL string `json:"upload_url" jsonschema:"a presigned URL to PUT the image bytes to; single-use and short-lived, so don't store it"`
}

// DeleteKeycapKitImageInput is the delete_keycap_kit_image tool input.
type DeleteKeycapKitImageInput struct {
	KeycapSetID string `json:"keycap_set_id" jsonschema:"the id of the keycap set the kit belongs to"`
	KitID       string `json:"kit_id" jsonschema:"the id of the kit to remove the image from"`
}

// DeleteKeycapKitImageOutput is the delete_keycap_kit_image tool output.
type DeleteKeycapKitImageOutput struct{}
