package schema

// ListECPartsInput is the list_ec_parts tool arguments.
type ListECPartsInput struct {
	UserID   string `json:"user_id,omitempty" jsonschema:"whose collection to list, by user_id from list_profiles; omit for your own"`
	PartType string `json:"part_type,omitempty" jsonschema:"if set, only return parts of this type: domes, sliders, housings, springs or rings"`
	Limit    *int   `json:"limit,omitempty" jsonschema:"maximum number of EC parts to return (1-100, default 20)"`
	Cursor   string `json:"cursor,omitempty" jsonschema:"resume from a previous call's next_cursor, with the same part_type"`
}

// ListECPartsOutput is the list_ec_parts tool result.
type ListECPartsOutput struct {
	ECParts    []ECPartSummary `json:"ec_parts" jsonschema:"the EC parts in this page"`
	NextCursor string          `json:"next_cursor,omitempty" jsonschema:"pass as cursor to fetch the next page; empty when there are no more"`
}

// ECPartSummary is the abbreviated EC part shape returned by list_ec_parts.
type ECPartSummary struct {
	ID          string   `json:"id" jsonschema:"the EC part's unique id"`
	Brand       string   `json:"brand" jsonschema:"the part's brand"`
	Name        string   `json:"name" jsonschema:"the part's name"`
	PartType    string   `json:"part_type" jsonschema:"which building block this is: domes, sliders, housings, springs or rings"`
	OrderStatus *string  `json:"order_status,omitempty" jsonschema:"the least-progressed order_status across purchases (Planned < Ordered < Shipped < Delivered); a Cancelled purchase is ignored unless every purchase is Cancelled"`
	Price       *float64 `json:"price,omitempty" jsonschema:"total paid across purchases not Cancelled with a known price; present for the owner only if their show_price_to_me preference is set, and for any other caller only if the owner's show_price_to_others is"`
	Currency    *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	Visibility  *string  `json:"visibility,omitempty" jsonschema:"who can read this part: public, authenticated or private; only present for the part's owner"`
	HasImage    bool     `json:"has_image" jsonschema:"whether this part has an image you can see"`
}

// GetECPartInput is the get_ec_part tool arguments.
type GetECPartInput struct {
	ECPartID string `json:"ec_part_id" jsonschema:"the EC part's unique id"`
	UserID   string `json:"user_id,omitempty" jsonschema:"the owner's user_id; omit for your own"`
}

// GetECPartOutput is the get_ec_part tool result.
type GetECPartOutput struct {
	ECPart ECPart `json:"ec_part" jsonschema:"the requested EC part"`
}

// CreateECPartInput is the create_ec_part tool arguments. It has no user_id: an
// EC part is created in the caller's own collection.
type CreateECPartInput struct {
	ECPartInput
}

// CreateECPartOutput is the create_ec_part tool result.
type CreateECPartOutput struct {
	ECPart ECPart `json:"ec_part" jsonschema:"the created EC part"`
}

// UpdateECPartInput is the update_ec_part tool arguments.
type UpdateECPartInput struct {
	ECPartID string `json:"ec_part_id" jsonschema:"the id of the EC part to replace"`
	ECPartInput
}

// UpdateECPartOutput is the update_ec_part tool result.
type UpdateECPartOutput struct {
	ECPart ECPart `json:"ec_part" jsonschema:"the updated EC part"`
}

// ECPartInput is the writable half of an EC part, shared by create_ec_part
// and update_ec_part.
type ECPartInput struct {
	Brand      string                `json:"brand" jsonschema:"the part's brand"`
	Name       string                `json:"name" jsonschema:"the part's name"`
	PartType   string                `json:"part_type" jsonschema:"domes, sliders, housings, springs or rings; set only the sub-object of the same name"`
	Domes      *ECDomes              `json:"domes,omitempty" jsonschema:"dome details; only with part_type domes"`
	Sliders    *ECSliders            `json:"sliders,omitempty" jsonschema:"slider details; only with part_type sliders"`
	Housings   *ECHousings           `json:"housings,omitempty" jsonschema:"housing details; only with part_type housings"`
	Springs    *ECSprings            `json:"springs,omitempty" jsonschema:"spring details; only with part_type springs"`
	Rings      *ECRings              `json:"rings,omitempty" jsonschema:"silencing ring details; only with part_type rings"`
	Purchases  []ECPartPurchaseInput `json:"purchases,omitempty" jsonschema:"every order of this part, each with where it was bought and the order's status"`
	Notes      *string               `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility string                `json:"visibility" jsonschema:"who can read this part: public (anyone), authenticated (any signed-in user) or private (only you)"`
}

// ECPart is one EC part.
type ECPart struct {
	ID            string           `json:"id" jsonschema:"the EC part's unique id"`
	Brand         string           `json:"brand" jsonschema:"the part's brand"`
	Name          string           `json:"name" jsonschema:"the part's name"`
	PartType      string           `json:"part_type" jsonschema:"which building block this is: domes, sliders, housings, springs or rings"`
	Domes         *ECDomes         `json:"domes,omitempty" jsonschema:"dome details"`
	Sliders       *ECSliders       `json:"sliders,omitempty" jsonschema:"slider details"`
	Housings      *ECHousings      `json:"housings,omitempty" jsonschema:"housing details"`
	Springs       *ECSprings       `json:"springs,omitempty" jsonschema:"spring details"`
	Rings         *ECRings         `json:"rings,omitempty" jsonschema:"silencing ring details"`
	Purchases     []ECPartPurchase `json:"purchases,omitempty" jsonschema:"every order of this part, each with where it was bought and the order's status"`
	TotalQuantity *int             `json:"total_quantity,omitempty" jsonschema:"the sum of the quantities of purchases not Cancelled; omitted if every purchase is Cancelled or there are none"`
	OrderStatus   *string          `json:"order_status,omitempty" jsonschema:"the least-progressed order_status across purchases (Planned < Ordered < Shipped < Delivered); a Cancelled purchase is ignored unless every purchase is Cancelled"`
	TotalCost     *float64         `json:"total_cost,omitempty" jsonschema:"the total price of purchases not Cancelled; shown under the same rules as purchase prices"`
	Currency      *string          `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for total_cost; present exactly when total_cost is"`
	Notes         *string          `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility    *string          `json:"visibility,omitempty" jsonschema:"who can read this part: public, authenticated or private; only present for the part's owner"`
	HasImage      bool             `json:"has_image" jsonschema:"whether this part has an image you can see"`
	ImageURL      *string          `json:"image_url,omitempty" jsonschema:"a URL to download the image from: permanent for a public item, otherwise signed and valid for 12 to 24 hours, so don't store it. Absent unless the image is approved"`

	ImageStatus          *string `json:"image_status,omitempty" jsonschema:"the image's moderation status: pending, approved or rejected; only present for the part's owner"`
	ImageRejectionReason *string `json:"image_rejection_reason,omitempty" jsonschema:"why the image was rejected: a moderation label, not_webp, too_large (longest side over 2560px) or unprocessable; only present for the part's owner"`
}

// ECDomes is the domes-specific detail of an EC part.
type ECDomes struct {
	Weight   *float64 `json:"weight,omitempty" jsonschema:"nominal dome weight in grams"`
	Material *string  `json:"material,omitempty" jsonschema:"dome material; must be an approved ec_dome_material lookup value"`
	Color    *string  `json:"color,omitempty" jsonschema:"dome color"`
}

// ECSliders is the sliders-specific detail of an EC part.
type ECSliders struct {
	Size     *string `json:"size,omitempty" jsonschema:"the key size it fits: 1U or 2U"`
	Stem     *string `json:"stem,omitempty" jsonschema:"the keycap mount: MX (cross stem) or OEM (round, Topre-style)"`
	Material *string `json:"material,omitempty" jsonschema:"slider material; must be an approved switch_material lookup value"`
}

// ECHousings is the housings-specific detail of an EC part.
type ECHousings struct {
	Size     *string `json:"size,omitempty" jsonschema:"the key size it fits: 1U or 2U"`
	Material *string `json:"material,omitempty" jsonschema:"housing material; must be an approved switch_material lookup value"`
}

// ECSprings is the springs-specific detail of an EC part.
type ECSprings struct {
	Material *string `json:"material,omitempty" jsonschema:"spring material; must be an approved switch_spring_material lookup value"`
}

// ECRings is the silencing-rings-specific detail of an EC part.
type ECRings struct {
	Material  *string  `json:"material,omitempty" jsonschema:"ring material; must be an approved ec_ring_material lookup value"`
	Thickness *float64 `json:"thickness,omitempty" jsonschema:"ring thickness in mm"`
}

// ECPartPurchase is an EC part's purchase and order lifecycle, plus how
// many were bought.
type ECPartPurchase struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the parts were bought"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"the total paid for quantity parts"`
	Currency              *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD)"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD)"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. Ordered or Delivered"`
	Quantity              int      `json:"quantity" jsonschema:"how many were bought"`
}

// ECPartPurchaseInput is the writable form of ECPartPurchase.
type ECPartPurchaseInput struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the parts were bought; must be an approved vendor lookup value"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"the total paid for quantity parts"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD); can't be before order_date"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD), e.g. the last day of the quarter a group buy lists; can't be before order_date"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands; must be an approved order_status lookup value"`
	Quantity              int      `json:"quantity" jsonschema:"how many were bought, at least 1"`
}

// DeleteECPartInput is the delete_ec_part tool's input.
type DeleteECPartInput struct {
	ECPartID string `json:"ec_part_id" jsonschema:"the id of the EC part to delete"`
	OnDelete string `json:"on_delete,omitempty" jsonschema:"how to handle an EC part still used by a build: block (default) or cascade"`
}

// DeleteECPartOutput is the delete_ec_part tool's output.
type DeleteECPartOutput struct {
	DeletedBuildIDs []string `json:"deleted_build_ids,omitempty" jsonschema:"ids of builds also deleted, when on_delete was cascade"`
}

// SetECPartImageInput is the set_ec_part_image tool's input.
type SetECPartImageInput struct {
	ECPartID    string `json:"ec_part_id" jsonschema:"the id of the EC part to set the image on"`
	ContentType string `json:"content_type" jsonschema:"must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB); the upload must send exactly this many bytes"`
}

// SetECPartImageOutput is the set_ec_part_image tool's output.
type SetECPartImageOutput struct {
	UploadURL string `json:"upload_url" jsonschema:"a presigned URL to PUT the image bytes to; single-use and short-lived, so don't store it"`
}

// DeleteECPartImageInput is the delete_ec_part_image tool's input.
type DeleteECPartImageInput struct {
	ECPartID string `json:"ec_part_id" jsonschema:"the id of the EC part to remove the image from"`
}

// DeleteECPartImageOutput is the delete_ec_part_image tool's output.
type DeleteECPartImageOutput struct{}
