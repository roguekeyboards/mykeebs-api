package schema

// ProfileLink is one entry in a profile's links list.
type ProfileLink struct {
	Name string `json:"name" jsonschema:"display label for the link, e.g. Twitch; at most 32 characters"`
	URL  string `json:"url" jsonschema:"must be an https URL"`
}

// GetProfileInput is the get_profile tool arguments.
type GetProfileInput struct {
	Identifier string `json:"identifier" jsonschema:"a profile owner's user id or their username"`
}

// ProfilePreferences holds a user's display/visibility preferences.
type ProfilePreferences struct {
	Currency          string `json:"currency" jsonschema:"the ISO 4217 code prices are labeled with; display-only, so prices are never converted"`
	ShowPriceToMe     bool   `json:"show_price_to_me" jsonschema:"whether list_* results show the owner their own items' prices; get_* tools always do"`
	ShowPriceToOthers bool   `json:"show_price_to_others" jsonschema:"whether anyone else who can read the owner's items is shown their prices"`
}

// ProfileInput is the writable half of a profile, shared by create_profile
// and update_profile. A write is a full replace, so an omitted optional field
// clears it. It has no user_id: a write always targets the caller's profile.
type ProfileInput struct {
	Username        string              `json:"username" jsonschema:"3-32 lowercase letters, digits, hyphens, periods or underscores, starting and ending with a letter or digit, with no consecutive periods; unique across all profiles"`
	Discoverable    bool                `json:"discoverable" jsonschema:"whether the profile is listed in the public directory and readable by anyone; when false only you can read it"`
	DiscordUsername *string             `json:"discord_username,omitempty" jsonschema:"2-32 lowercase letters, digits, periods or underscores, starting and ending with a letter or digit, with no consecutive periods; not verified against Discord"`
	Bio             *string             `json:"bio,omitempty" jsonschema:"at most 500 characters"`
	Links           []ProfileLink       `json:"links,omitempty" jsonschema:"at most 5"`
	Preferences     *ProfilePreferences `json:"preferences,omitempty" jsonschema:"omit to reset to the defaults: currency USD, show_price_to_me true, show_price_to_others false"`
}

// CreateProfileInput is the create_profile tool arguments.
type CreateProfileInput struct {
	ProfileInput
}

// CreateProfileOutput is the create_profile tool result.
type CreateProfileOutput struct {
	Profile Profile `json:"profile" jsonschema:"the created profile"`
}

// UpdateProfileInput is the update_profile tool arguments.
type UpdateProfileInput struct {
	ProfileInput
}

// UpdateProfileOutput is the update_profile tool result.
type UpdateProfileOutput struct {
	Profile Profile `json:"profile" jsonschema:"the updated profile"`
}

// GetProfileOutput is the get_profile tool result.
type GetProfileOutput struct {
	Profile Profile `json:"profile" jsonschema:"the requested profile"`
}

// DeleteProfileInput is the delete_profile tool arguments. It takes none: a
// delete always targets the caller's own profile.
type DeleteProfileInput struct{}

// DeleteProfileOutput is the delete_profile tool result.
type DeleteProfileOutput struct{}

// ListProfilesInput is the list_profiles tool arguments. Username and
// DiscordUsername are mutually-exclusive begins-with filters.
type ListProfilesInput struct {
	Limit           *int   `json:"limit,omitempty" jsonschema:"maximum number of profiles to return (1-100, default 20)"`
	Cursor          string `json:"cursor,omitempty" jsonschema:"resume from a previous call's next_cursor"`
	Username        string `json:"username,omitempty" jsonschema:"case-insensitive begins-with filter on username; mutually exclusive with discord_username"`
	DiscordUsername string `json:"discord_username,omitempty" jsonschema:"case-insensitive begins-with filter on discord_username; mutually exclusive with username"`
}

// ListProfilesOutput is the list_profiles tool result.
type ListProfilesOutput struct {
	Profiles   []ProfileSummary `json:"profiles" jsonschema:"the discoverable profiles in this page"`
	NextCursor string           `json:"next_cursor,omitempty" jsonschema:"pass as cursor to fetch the next page; empty when there are no more"`
}

// ProfileSummary is a list_profiles row, without bio or links.
type ProfileSummary struct {
	Username        string  `json:"username" jsonschema:"the profile's unique username"`
	UserID          string  `json:"user_id" jsonschema:"the profile owner's user id; pass to get_profile or as the user_id argument to list_keyboards, list_builds, and the other collection tools"`
	DiscordUsername *string `json:"discord_username,omitempty" jsonschema:"the owner's Discord username, if given"`
	HasAvatar       bool    `json:"has_avatar" jsonschema:"whether this profile has an avatar you can see"`
}

// SetProfileImageInput is the set_profile_image tool's input.
type SetProfileImageInput struct {
	ContentType string `json:"content_type" jsonschema:"must be image/webp, the only approved image_content_type lookup value"`
	SizeBytes   int64  `json:"size_bytes" jsonschema:"the image's exact size in bytes, at most 1572864 (1.5 MB); the upload must send exactly this many bytes"`
}

// SetProfileImageOutput is the set_profile_image tool's output. UploadURL is
// a presigned PUT URL for the image bytes.
type SetProfileImageOutput struct {
	UploadURL string `json:"upload_url" jsonschema:"a presigned URL to PUT the avatar bytes to; single-use and short-lived, so don't store it"`
}

// DeleteProfileImageInput is the delete_profile_image tool's input. It
// takes none: a delete always targets the caller's own profile.
type DeleteProfileImageInput struct{}

// DeleteProfileImageOutput is the delete_profile_image tool's output.
type DeleteProfileImageOutput struct{}

// Profile is a user's public identity.
type Profile struct {
	Username        string              `json:"username" jsonschema:"the profile's unique username"`
	UserID          string              `json:"user_id" jsonschema:"the profile owner's user id; pass it as the user_id argument to list_keyboards, list_builds, and the other collection tools"`
	Discoverable    bool                `json:"discoverable" jsonschema:"whether the profile is listed in the public directory"`
	DiscordUsername *string             `json:"discord_username,omitempty" jsonschema:"the owner's Discord username, if given"`
	Bio             *string             `json:"bio,omitempty" jsonschema:"free-form bio, if given"`
	Links           []ProfileLink       `json:"links,omitempty" jsonschema:"the profile's links (name/url pairs)"`
	HasAvatar       bool                `json:"has_avatar" jsonschema:"whether this profile has an avatar you can see"`
	AvatarURL       *string             `json:"avatar_url,omitempty" jsonschema:"a URL to download the avatar from: permanent for a discoverable profile, otherwise signed and valid for 12 to 24 hours, so don't store it. Absent unless the avatar is approved"`
	Preferences     *ProfilePreferences `json:"preferences,omitempty" jsonschema:"display/visibility preferences; only present for the profile's owner"`

	AvatarStatus          *string `json:"avatar_status,omitempty" jsonschema:"the avatar's moderation status: pending, approved or rejected; only present for the profile's owner"`
	AvatarRejectionReason *string `json:"avatar_rejection_reason,omitempty" jsonschema:"why the avatar was rejected: a moderation label, not_webp, too_large (longest side over 2560px) or unprocessable; only present for the profile's owner"`
}
