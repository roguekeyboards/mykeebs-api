package schema

// ListArtisansInput is the list_artisans tool input.
type ListArtisansInput struct {
	UserID        string `json:"user_id,omitempty" jsonschema:"whose collection to list; omit for your own"`
	KeycapSetID   string `json:"keycap_set_id,omitempty" jsonschema:"if set, only return artisans that go with this keycap set"`
	AvailableOnly bool   `json:"available_only,omitempty" jsonschema:"only return artisans that are available for a new build. Applied to each page after it's read, so a page can hold fewer than limit, even none, while next_cursor is still set"`
	Limit         *int   `json:"limit,omitempty" jsonschema:"maximum number of artisans to return (1-100, default 20)"`
	Cursor        string `json:"cursor,omitempty" jsonschema:"resume from a previous call's next_cursor"`
}

// ListArtisansOutput is the list_artisans tool output.
type ListArtisansOutput struct {
	Artisans   []ArtisanSummary `json:"artisans" jsonschema:"the artisans in this page"`
	NextCursor string           `json:"next_cursor,omitempty" jsonschema:"pass as cursor to fetch the next page; empty when there are no more"`
}

// ArtisanSummary is the reduced artisan shape list_artisans returns.
type ArtisanSummary struct {
	ID          string   `json:"id" jsonschema:"the artisan's unique id"`
	Maker       string   `json:"maker" jsonschema:"who made the artisan, e.g. Rama Works"`
	Name        string   `json:"name" jsonschema:"the sculpt's name"`
	Colorway    *string  `json:"colorway,omitempty" jsonschema:"the artisan's colorway"`
	OrderStatus *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. Ordered or Delivered"`
	Available   bool     `json:"available" jsonschema:"whether the artisan is free for a new build: its purchase is Delivered and it isn't on any keyboard's current build (its newest by build_date, one without a build_date counting as oldest)"`
	HasImage    bool     `json:"has_image" jsonschema:"whether this artisan has an image you can see (its owner sees it whatever its moderation status, anyone else only once approved)"`
	Price       *float64 `json:"price,omitempty" jsonschema:"price paid; present for the owner only if their show_price_to_me preference is set, and for any other caller only if the owner's show_price_to_others is"`
	Currency    *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	Visibility  *string  `json:"visibility,omitempty" jsonschema:"who can read this artisan; one of \"public\", \"authenticated\", \"private\"; only ever present for the artisan's owner"`
}

// GetArtisanInput is the get_artisan tool input.
type GetArtisanInput struct {
	ArtisanID string `json:"artisan_id" jsonschema:"the artisan's unique id"`
	UserID    string `json:"user_id,omitempty" jsonschema:"whose collection to read from; omit for your own"`
}

// GetArtisanOutput is the get_artisan tool output.
type GetArtisanOutput struct {
	Artisan Artisan `json:"artisan" jsonschema:"the requested artisan"`
}

// CreateArtisanInput is the create_artisan tool input.
type CreateArtisanInput struct {
	ArtisanInput
}

// CreateArtisanOutput is the create_artisan tool output.
type CreateArtisanOutput struct {
	Artisan Artisan `json:"artisan" jsonschema:"the created artisan, including its server-generated id"`
}

// UpdateArtisanInput is the update_artisan tool input. Every field is
// replaced, so omitting an optional field clears it.
type UpdateArtisanInput struct {
	ArtisanID string `json:"artisan_id" jsonschema:"the id of the artisan to replace"`
	ArtisanInput
}

// UpdateArtisanOutput is the update_artisan tool output.
type UpdateArtisanOutput struct {
	Artisan Artisan `json:"artisan" jsonschema:"the updated artisan"`
}

// DeleteArtisanInput is the delete_artisan tool input.
type DeleteArtisanInput struct {
	ArtisanID string `json:"artisan_id" jsonschema:"the id of the artisan to delete"`
	OnDelete  string `json:"on_delete,omitempty" jsonschema:"how to handle an artisan still used by a build: block (default) or cascade"`
}

// DeleteArtisanOutput is the delete_artisan tool's output.
type DeleteArtisanOutput struct {
	DeletedBuildIDs []string `json:"deleted_build_ids,omitempty" jsonschema:"ids of builds also deleted, when on_delete was cascade"`
}

// ArtisanInput is the writable half of an artisan, shared by create_artisan
// and update_artisan.
type ArtisanInput struct {
	Maker       string                `json:"maker" jsonschema:"who made the artisan, e.g. Rama Works or Jelly Key"`
	Name        string                `json:"name" jsonschema:"the sculpt's name"`
	Colorway    *string               `json:"colorway,omitempty" jsonschema:"the artisan's colorway"`
	Size        *string               `json:"size,omitempty" jsonschema:"the keycap size, e.g. 1U or 2.25U; must be an approved keycap_size lookup value"`
	Profile     *string               `json:"profile,omitempty" jsonschema:"the keycap profile; must be an approved keycap_profile lookup value"`
	Row         *string               `json:"row,omitempty" jsonschema:"the profile row, e.g. R1; must be an approved keycap_row lookup value. Leave it out for a uniform profile such as DSA"`
	Material    *string               `json:"material,omitempty" jsonschema:"what it's made of; must be an approved artisan_material lookup value"`
	KeycapSetID *string               `json:"keycap_set_id,omitempty" jsonschema:"the id of one of your keycap sets this artisan goes with, e.g. one sold alongside it"`
	Purchase    *ArtisanPurchaseInput `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Notes       *string               `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility  string                `json:"visibility" jsonschema:"who can read this artisan; one of \"public\", \"authenticated\", \"private\""`
}

// Artisan reports HasImage rather than the image itself.
type Artisan struct {
	ID          string           `json:"id" jsonschema:"the artisan's unique id"`
	Maker       string           `json:"maker" jsonschema:"who made the artisan"`
	Name        string           `json:"name" jsonschema:"the sculpt's name"`
	Colorway    *string          `json:"colorway,omitempty" jsonschema:"the artisan's colorway"`
	Size        *string          `json:"size,omitempty" jsonschema:"the keycap size"`
	Profile     *string          `json:"profile,omitempty" jsonschema:"the keycap profile"`
	Row         *string          `json:"row,omitempty" jsonschema:"the profile row"`
	Material    *string          `json:"material,omitempty" jsonschema:"what it's made of"`
	KeycapSetID *string          `json:"keycap_set_id,omitempty" jsonschema:"the id of the owner's keycap set this artisan goes with; call get_keycap_set for its details. Absent when none was given or that set has since been deleted"`
	Purchase    *ArtisanPurchase `json:"purchase,omitempty" jsonschema:"where it was bought and the order's status"`
	Available   bool             `json:"available" jsonschema:"whether the artisan is free for a new build: its purchase is Delivered and it isn't on any keyboard's current build (its newest by build_date, one without a build_date counting as oldest)"`
	Notes       *string          `json:"notes,omitempty" jsonschema:"free-form notes"`
	Visibility  *string          `json:"visibility,omitempty" jsonschema:"who can read this artisan; one of \"public\", \"authenticated\", \"private\"; only ever present for the artisan's owner"`
	HasImage    bool             `json:"has_image" jsonschema:"whether this artisan has an image you can see (its owner sees it whatever its moderation status, anyone else only once approved)"`

	ImageStatus          *string `json:"image_status,omitempty" jsonschema:"the image's moderation status: pending until it's checked, then approved or rejected; only ever present for the artisan's owner"`
	ImageRejectionReason *string `json:"image_rejection_reason,omitempty" jsonschema:"why a rejected image was rejected: the moderation label; not_webp when the file isn't a WebP; too_large when its longest side is over 2560px; or unprocessable when the file couldn't be checked; only ever present for the artisan's owner"`
}

// ArtisanPurchase is an artisan's purchase and order lifecycle.
type ArtisanPurchase struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the artisan was bought"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	Currency              *string  `json:"currency,omitempty" jsonschema:"the owner's display currency (an ISO 4217 code) for price; present exactly when price is"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD)"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD)"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands, e.g. Ordered or Delivered"`
}

// ArtisanPurchaseInput is the writable form of ArtisanPurchase.
type ArtisanPurchaseInput struct {
	Vendor                *string  `json:"vendor,omitempty" jsonschema:"where the artisan was bought; must be an approved vendor lookup value"`
	Price                 *float64 `json:"price,omitempty" jsonschema:"price paid"`
	OrderDate             *string  `json:"order_date,omitempty" jsonschema:"when it was ordered (YYYY-MM-DD)"`
	DeliveryDate          *string  `json:"delivery_date,omitempty" jsonschema:"when it arrived (YYYY-MM-DD); can't be before order_date"`
	EstimatedDeliveryDate *string  `json:"estimated_delivery_date,omitempty" jsonschema:"when it's expected to arrive (YYYY-MM-DD), e.g. the last day of the quarter a group buy lists; can't be before order_date"`
	OrderStatus           *string  `json:"order_status,omitempty" jsonschema:"where the order stands; must be an approved order_status lookup value"`
}

// SetArtisanImageInput is the set_artisan_image tool's input. The bytes go
// to [SetArtisanImageOutput.UploadURL], not here.
type SetArtisanImageInput struct {
	ArtisanID   string `json:"artisan_id" jsonschema:"the id of the artisan to set the image on"`
	ContentType string `json:"content_type" jsonschema:"the image's MIME type; must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB). The upload must send exactly this many bytes"`
}

// SetArtisanImageOutput is the set_artisan_image tool's output.
type SetArtisanImageOutput struct {
	UploadURL string `json:"upload_url" jsonschema:"a freshly-minted, short-lived presigned URL to PUT the image bytes to directly, using the requested content_type as the Content-Type header, an If-None-Match: * header, and a body of exactly size_bytes; single-use, so do not cache or persist it, and it expires within minutes"`
}

// DeleteArtisanImageInput is the delete_artisan_image tool's input.
type DeleteArtisanImageInput struct {
	ArtisanID string `json:"artisan_id" jsonschema:"the id of the artisan to remove the image from"`
}

// DeleteArtisanImageOutput is the delete_artisan_image tool's output.
// Deleting is idempotent, so there is no payload.
type DeleteArtisanImageOutput struct{}
