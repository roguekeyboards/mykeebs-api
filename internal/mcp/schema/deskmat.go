package schema

// ListDeskmatsInput is the list_deskmats tool input.
type ListDeskmatsInput struct {
	UserID string `json:"user_id,omitempty" jsonschema:"whose collection to list; omit for your own"`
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
	OrderStatus *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. ordered or delivered"`
	HasImages   bool     `json:"has_images" jsonschema:"whether this deskmat has any images you can see (its owner sees every image, anyone else only approved ones); call list_deskmat_images for their ids"`
	Price       *float64 `json:"price,omitempty" jsonschema:"price paid; present for the owner only if their show_price_to_me preference is set, and for any other caller only if the owner's show_price_to_others is"`
	Currency    *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	Visibility  *string  `json:"visibility,omitempty" jsonschema:"who can read this deskmat; one of \"public\", \"authenticated\", \"private\"; only ever present for the deskmat's owner"`
}

// GetDeskmatInput is the get_deskmat tool input.
type GetDeskmatInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the deskmat's unique id"`
	UserID    string `json:"user_id,omitempty" jsonschema:"whose collection to read from; omit for your own"`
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
	Deskmat Deskmat `json:"deskmat" jsonschema:"the created deskmat, including its server-generated id"`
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

// DeleteDeskmatOutput is the delete_deskmat tool output. Deleting is
// idempotent, so there is no payload.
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
	KeycapSetID   *string               `json:"keycap_set_id,omitempty" jsonschema:"the id of one of your keycap sets this deskmat goes with, e.g. one from the same group buy"`
	Purchase      *DeskmatPurchaseInput `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Notes         *string               `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility    string                `json:"visibility" jsonschema:"who can read this deskmat; one of \"public\", \"authenticated\", \"private\""`
}

// Deskmat reports HasImages rather than the image list; list_deskmat_images
// returns their ids.
type Deskmat struct {
	ID            string           `json:"id" jsonschema:"the deskmat's unique id"`
	Brand         string           `json:"brand" jsonschema:"the deskmat's brand"`
	Name          string           `json:"name" jsonschema:"the deskmat's name"`
	WidthMM       *float64         `json:"width_mm,omitempty" jsonschema:"width in mm"`
	HeightMM      *float64         `json:"height_mm,omitempty" jsonschema:"height in mm"`
	ThicknessMM   *float64         `json:"thickness_mm,omitempty" jsonschema:"thickness in mm"`
	Material      *string          `json:"material,omitempty" jsonschema:"the surface material"`
	StitchedEdges *bool            `json:"stitched_edges,omitempty" jsonschema:"whether the edges are stitched"`
	KeycapSetID   *string          `json:"keycap_set_id,omitempty" jsonschema:"the id of the owner's keycap set this deskmat goes with; call get_keycap_set for its details. Absent when none was given or that set has since been deleted"`
	Purchase      *DeskmatPurchase `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Notes         *string          `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility    *string          `json:"visibility,omitempty" jsonschema:"who can read this deskmat; one of \"public\", \"authenticated\", \"private\"; only ever present for the deskmat's owner"`
	HasImages     bool             `json:"has_images" jsonschema:"whether this deskmat has any images you can see (its owner sees every image, anyone else only approved ones); call list_deskmat_images for their ids"`
}

// DeskmatPurchase is a deskmat's purchase and order lifecycle.
type DeskmatPurchase struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the deskmat was bought"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	Currency              *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD)"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD)"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. ordered or delivered"`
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
	UserID    string `json:"user_id,omitempty" jsonschema:"whose collection to read from; omit for your own"`
}

// ListDeskmatImagesOutput is the list_deskmat_images tool's output.
type ListDeskmatImagesOutput struct {
	Images []DeskmatImage `json:"images" jsonschema:"the deskmat's images"`
}

// DeskmatImage is one image on file for a deskmat. It has no URL.
type DeskmatImage struct {
	ImageID         string  `json:"image_id" jsonschema:"the image's id"`
	Status          *string `json:"status,omitempty" jsonschema:"the image's moderation status: pending until it's checked, then approved or rejected; only ever present for the deskmat's owner, since anyone else is only shown approved images"`
	RejectionReason *string `json:"rejection_reason,omitempty" jsonschema:"why a rejected image was rejected: the moderation label; not_webp when the file isn't a WebP; too_large when its longest side is over 2560px; or unprocessable when the file couldn't be checked; only ever present for the deskmat's owner"`
}

// AddDeskmatImageInput is the add_deskmat_image tool's input. The bytes go
// to [AddDeskmatImageOutput.UploadURL], not here.
type AddDeskmatImageInput struct {
	DeskmatID   string `json:"deskmat_id" jsonschema:"the id of the deskmat to add an image to"`
	ContentType string `json:"content_type" jsonschema:"the image's MIME type; must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB). The upload must send exactly this many bytes"`
}

// AddDeskmatImageOutput is the add_deskmat_image tool's output.
type AddDeskmatImageOutput struct {
	ImageID   string `json:"image_id" jsonschema:"the newly-created image's id"`
	UploadURL string `json:"upload_url" jsonschema:"a freshly-minted, short-lived presigned URL to PUT the image bytes to directly, using the requested content_type as the Content-Type header, an If-None-Match: * header, and a body of exactly size_bytes; single-use, so do not cache or persist it, and it expires within minutes"`
}

// DeleteDeskmatImageInput is the delete_deskmat_image tool's input.
type DeleteDeskmatImageInput struct {
	DeskmatID string `json:"deskmat_id" jsonschema:"the id of the deskmat the image belongs to"`
	ImageID   string `json:"image_id" jsonschema:"the id of the image to remove, as returned by add_deskmat_image"`
}

// DeleteDeskmatImageOutput is the delete_deskmat_image tool's output.
// Deleting is idempotent, so there is no payload.
type DeleteDeskmatImageOutput struct{}
