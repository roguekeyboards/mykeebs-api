package schema

// ListDeskmatsInput is the list_deskmats tool input.
type ListDeskmatsInput struct {
	UserID string `json:"user_id,omitempty" jsonschema:"whose collection to list, by user_id from list_profiles; omit for your own"`
	Limit  *int   `json:"limit,omitempty" jsonschema:"maximum number of deskmats to return (1-100, default 20)"`
	Cursor string `json:"cursor,omitempty" jsonschema:"resume from a previous call's next_cursor"`
}

// ListDeskmatsOutput is the list_deskmats tool output.
type ListDeskmatsOutput struct {
	Deskmats   []DeskmatSummary `json:"deskmats" jsonschema:"the deskmats in this page"`
	NextCursor string           `json:"next_cursor,omitempty" jsonschema:"pass as cursor to fetch the next page; empty when there are no more"`
}

// DeskmatSummary is the reduced deskmat shape list_deskmats returns.
type DeskmatSummary struct {
	ID          string   `json:"id" jsonschema:"the deskmat's unique id"`
	Brand       string   `json:"brand" jsonschema:"the deskmat's brand"`
	Name        string   `json:"name" jsonschema:"the deskmat's name"`
	Material    *string  `json:"material,omitempty" jsonschema:"the deskmat's surface material, e.g. Cloth or Cork"`
	OrderStatus *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. Ordered or Delivered"`
	HasImages   bool     `json:"has_images" jsonschema:"whether this deskmat has any images you can see; call list_deskmat_images for their ids and URLs"`
	Price       *float64 `json:"price,omitempty" jsonschema:"price paid; present for the owner only if their show_price_to_me preference is set, and for any other caller only if the owner's show_price_to_others is"`
	Currency    *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	Visibility  *string  `json:"visibility,omitempty" jsonschema:"who can read this deskmat: public, authenticated or private; only present for the deskmat's owner"`
}

// GetDeskmatInput is the get_deskmat tool input.
type GetDeskmatInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the deskmat's unique id"`
	UserID    string `json:"user_id,omitempty" jsonschema:"the owner's user_id; omit for your own"`
}

// GetDeskmatOutput is the get_deskmat tool output.
type GetDeskmatOutput struct {
	Deskmat Deskmat `json:"deskmat" jsonschema:"the requested deskmat"`
}

// CreateDeskmatInput is the create_deskmat tool input.
type CreateDeskmatInput struct {
	DeskmatInput
}

// CreateDeskmatOutput is the create_deskmat tool output.
type CreateDeskmatOutput struct {
	Deskmat Deskmat `json:"deskmat" jsonschema:"the created deskmat"`
}

// UpdateDeskmatInput is the update_deskmat tool input. Every field is
// replaced, so omitting an optional field clears it.
type UpdateDeskmatInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the id of the deskmat to replace"`
	DeskmatInput
}

// UpdateDeskmatOutput is the update_deskmat tool output.
type UpdateDeskmatOutput struct {
	Deskmat Deskmat `json:"deskmat" jsonschema:"the updated deskmat"`
}

// DeleteDeskmatInput is the delete_deskmat tool input.
type DeleteDeskmatInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the id of the deskmat to delete"`
}

// DeleteDeskmatOutput is the delete_deskmat tool output.
type DeleteDeskmatOutput struct{}

// DeskmatInput is the writable half of a deskmat, shared by create_deskmat
// and update_deskmat.
type DeskmatInput struct {
	Brand         string                `json:"brand" jsonschema:"the deskmat's brand"`
	Name          string                `json:"name" jsonschema:"the deskmat's name"`
	WidthMM       *float64              `json:"width_mm,omitempty" jsonschema:"width in mm; greater than 0, at most 10000"`
	HeightMM      *float64              `json:"height_mm,omitempty" jsonschema:"height in mm; greater than 0, at most 10000"`
	ThicknessMM   *float64              `json:"thickness_mm,omitempty" jsonschema:"thickness in mm; greater than 0, at most 100"`
	Material      *string               `json:"material,omitempty" jsonschema:"the surface material; must be an approved deskmat_material lookup value"`
	StitchedEdges *bool                 `json:"stitched_edges,omitempty" jsonschema:"whether the edges are stitched"`
	KeycapSetID   *string               `json:"keycap_set_id,omitempty" jsonschema:"the id of one of your keycap sets this deskmat goes with, e.g. one from the same group buy; omit for none"`
	Purchase      *DeskmatPurchaseInput `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Notes         *string               `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility    string                `json:"visibility" jsonschema:"who can read this deskmat: public (anyone), authenticated (any signed-in user) or private (only you)"`
}

// Deskmat is a deskmat as the MCP tools return it.
type Deskmat struct {
	ID            string           `json:"id" jsonschema:"the deskmat's unique id"`
	Brand         string           `json:"brand" jsonschema:"the deskmat's brand"`
	Name          string           `json:"name" jsonschema:"the deskmat's name"`
	WidthMM       *float64         `json:"width_mm,omitempty" jsonschema:"width in mm"`
	HeightMM      *float64         `json:"height_mm,omitempty" jsonschema:"height in mm"`
	ThicknessMM   *float64         `json:"thickness_mm,omitempty" jsonschema:"thickness in mm"`
	Material      *string          `json:"material,omitempty" jsonschema:"the surface material"`
	StitchedEdges *bool            `json:"stitched_edges,omitempty" jsonschema:"whether the edges are stitched"`
	KeycapSetID   *string          `json:"keycap_set_id,omitempty" jsonschema:"the id of the owner's keycap set this deskmat goes with; call get_keycap_set for its details. Absent if none was given or that set was deleted"`
	Purchase      *DeskmatPurchase `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Notes         *string          `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility    *string          `json:"visibility,omitempty" jsonschema:"who can read this deskmat: public, authenticated or private; only present for the deskmat's owner"`
	HasImages     bool             `json:"has_images" jsonschema:"whether this deskmat has any images you can see; call list_deskmat_images for their ids and URLs"`
}

// DeskmatPurchase is a deskmat's purchase and order lifecycle.
type DeskmatPurchase struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the deskmat was bought"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	Currency              *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD)"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD)"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. Ordered or Delivered"`
}

// DeskmatPurchaseInput is the writable form of DeskmatPurchase.
type DeskmatPurchaseInput struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the deskmat was bought; must be an approved vendor lookup value"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD); can't be before order_date"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD), e.g. the last day of the quarter a group buy lists; can't be before order_date"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands; must be an approved order_status lookup value"`
}

// ListDeskmatImagesInput is the list_deskmat_images tool's input.
type ListDeskmatImagesInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the id of the deskmat to list images for"`
	UserID    string `json:"user_id,omitempty" jsonschema:"the owner's user_id; omit for your own"`
}

// ListDeskmatImagesOutput is the list_deskmat_images tool's output.
type ListDeskmatImagesOutput struct {
	Images []DeskmatImage `json:"images" jsonschema:"the deskmat's images, in display order; the first approved one is its cover"`
}

// DeskmatImage is one image on file for a deskmat.
type DeskmatImage struct {
	ImageID         string  `json:"image_id" jsonschema:"the image's id"`
	URL             *string `json:"url,omitempty" jsonschema:"a URL to download the image from: permanent for a public item, otherwise signed and valid for 12 to 24 hours, so don't store it. Absent unless the image is approved"`
	Status          *string `json:"status,omitempty" jsonschema:"the image's moderation status: pending, approved or rejected; only present for the deskmat's owner"`
	RejectionReason *string `json:"rejection_reason,omitempty" jsonschema:"why the image was rejected: a moderation label, not_webp, too_large (longest side over 2560px) or unprocessable; only present for the deskmat's owner"`
}

// AddDeskmatImageInput is the add_deskmat_image tool's input. The bytes go
// to [AddDeskmatImageOutput.UploadURL], not here.
type AddDeskmatImageInput struct {
	DeskmatID   string `json:"deskmat_id" jsonschema:"the id of the deskmat to add an image to"`
	ContentType string `json:"content_type" jsonschema:"must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB); the upload must send exactly this many bytes"`
}

// AddDeskmatImageOutput is the add_deskmat_image tool's output.
type AddDeskmatImageOutput struct {
	ImageID   string `json:"image_id" jsonschema:"the newly-created image's id"`
	UploadURL string `json:"upload_url" jsonschema:"a presigned URL to PUT the image bytes to; single-use and short-lived, so don't store it"`
}

// ReorderDeskmatImagesInput is the reorder_deskmat_images tool's input.
type ReorderDeskmatImagesInput struct {
	DeskmatID string   `json:"deskmat_id" jsonschema:"the id of the deskmat whose images to reorder"`
	ImageIDs  []string `json:"image_ids" jsonschema:"the id of every image on the deskmat, in the new order, from list_deskmat_images"`
}

// ReorderDeskmatImagesOutput is the reorder_deskmat_images tool's output.
type ReorderDeskmatImagesOutput struct{}

// DeleteDeskmatImageInput is the delete_deskmat_image tool's input.
type DeleteDeskmatImageInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the id of the deskmat the image belongs to"`
	ImageID   string `json:"image_id" jsonschema:"the id of the image to remove, from list_deskmat_images or add_deskmat_image"`
}

// DeleteDeskmatImageOutput is the delete_deskmat_image tool's output.
type DeleteDeskmatImageOutput struct{}
