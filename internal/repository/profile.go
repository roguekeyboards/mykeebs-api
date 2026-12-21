package repository

import (
	"context"
	"fmt"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// ProfileLink is one entry in a profile's links.
type ProfileLink struct {
	Name string `dynamodbav:"name" json:"name"`
	URL  string `dynamodbav:"url"  json:"url"`
}

// ProfilePreferences holds a user's display preferences. Currency is
// display-only; nothing converts prices. ShowPriceToMe applies to lists only,
// since editing an item needs its current price.
type ProfilePreferences struct {
	Currency          string `dynamodbav:"currency"             json:"currency"`
	ShowPriceToMe     bool   `dynamodbav:"show_price_to_me"     json:"show_price_to_me"`
	ShowPriceToOthers bool   `dynamodbav:"show_price_to_others" json:"show_price_to_others"`
}

// ShowPriceSingle reports whether a single-item response shows prices.
func (p ProfilePreferences) ShowPriceSingle(isOwner bool) bool {
	return isOwner || p.ShowPriceToOthers
}

// ShowPriceSummary reports whether a list response shows prices.
func (p ProfilePreferences) ShowPriceSummary(isOwner bool) bool {
	if isOwner {
		return p.ShowPriceToMe
	}
	return p.ShowPriceToOthers
}

// CurrencyFor returns p.Currency when price is set, or nil.
func (p ProfilePreferences) CurrencyFor(price *float64) *string {
	if price == nil {
		return nil
	}

	return &p.Currency
}

// DefaultProfilePreferences returns the default preferences, which differ
// from the zero value: ShowPriceToMe defaults true.
func DefaultProfilePreferences() ProfilePreferences {
	return ProfilePreferences{
		Currency:          "USD",
		ShowPriceToMe:     true,
		ShowPriceToOthers: false,
	}
}

// Profile is a user's public identity, one per user. OwnerID is the
// DynamoDB partition key; there is no sort key.
type Profile struct {
	OwnerID string `dynamodbav:"user_id" json:"-"`

	Username string `dynamodbav:"username" json:"username"`

	Discoverable bool `dynamodbav:"discoverable" json:"discoverable"`

	Preferences ProfilePreferences `dynamodbav:"preferences" json:"preferences"`

	DiscordUsername *string       `dynamodbav:"discord_username,omitempty" json:"discord_username,omitempty"`
	Bio             *string       `dynamodbav:"bio,omitempty" json:"bio,omitempty"`
	Links           []ProfileLink `dynamodbav:"links,omitempty" json:"links,omitempty"`

	AvatarPath *ProfileImageKey `dynamodbav:"avatar_path,omitempty" json:"-"`

	// AvatarStatus is empty on images stored before moderation; read it
	// through [ImageStatus.Effective].
	AvatarStatus          ImageStatus `dynamodbav:"avatar_status,omitempty" json:"-"`
	AvatarRejectionReason *string     `dynamodbav:"avatar_rejection_reason,omitempty" json:"-"`

	// DiscoverablePK and DiscordPK are the constant partition keys of the
	// sparse directory GSIs, set only when the profile belongs in each index
	// and nil otherwise.
	DiscoverablePK *string `dynamodbav:"discoverable_pk,omitempty" json:"-"`
	DiscordPK      *string `dynamodbav:"discord_pk,omitempty" json:"-"`
}

// PreferencesReader reads an owner's profile preferences.
type PreferencesReader interface {
	GetPreferences(ctx context.Context, ownerID string) (ProfilePreferences, error)
}

// ProfileRepository provides access to profiles.
type ProfileRepository interface {
	// Get ignores Discoverable. It returns ErrNotFound if ownerID has no
	// profile.
	Get(ctx context.Context, ownerID string) (*Profile, error)

	// GetPreferences returns [DefaultProfilePreferences], not ErrNotFound,
	// if ownerID has no profile.
	GetPreferences(ctx context.Context, ownerID string) (ProfilePreferences, error)

	// ResolveUsername returns the IdP subject that owns username, or
	// ErrNotFound.
	ResolveUsername(ctx context.Context, username string) (ownerID string, err error)

	// Create also claims p.Username, atomically. It returns ErrAlreadyExists
	// if the caller already has a profile, or ErrUsernameTaken if the
	// username belongs to someone else.
	Create(ctx context.Context, p Profile) (*Profile, error)

	// Update keeps the stored avatar and replaces every other field from p,
	// clearing nil ones. It returns ErrNotFound if the caller has no profile,
	// or ErrUsernameTaken if a changed username belongs to someone else.
	Update(ctx context.Context, p Profile) (*Profile, error)

	// Delete also releases the username claim, atomically. Idempotent.
	Delete(ctx context.Context) error

	// ListPublic returns a page of discoverable profiles. usernamePrefix and
	// discordPrefix filter by prefix; discordPrefix wins if both are set.
	ListPublic(ctx context.Context, usernamePrefix, discordPrefix string, limit int, cursor string) ([]Profile, string, error)

	// SetAvatarPath also sets AvatarStatus to pending. It returns
	// ErrNotFound if the caller has no profile.
	SetAvatarPath(ctx context.Context, key ProfileImageKey) error

	// ClearAvatarPath also clears the moderation status, and returns the
	// cleared key, or nil if none was set. It returns ErrNotFound if the
	// caller has no profile.
	ClearAvatarPath(ctx context.Context) (*ProfileImageKey, error)

	// SetAvatarStatus sets the avatar's status to `to` and its rejection
	// reason to reason (cleared when nil), only while AvatarPath is forPath
	// and the status is from (a missing status counts as approved). It
	// returns ok=false, not an error, if that condition fails or the item
	// doesn't exist.
	SetAvatarStatus(ctx context.Context, ownerID string, forPath ProfileImageKey, from, to ImageStatus, reason *string) (ok bool, err error)
}

// ProfileImageKey is the object key a profile's avatar is stored under.
type ProfileImageKey string

// NewProfileImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. Each upload gets its own key because upload URLs are
// single-use. It returns ErrNoUserID if ctx has no user.
func NewProfileImageKey(ctx context.Context, uploadID string) (ProfileImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return ProfileImageKey(fmt.Sprintf("profiles/%s/avatar/%s", ownerID, uploadID)), nil
}

// ProfileImageStore holds profile image objects.
type ProfileImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key ProfileImageKey, public bool) (url string, err error)

	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key ProfileImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key ProfileImageKey) error
}
