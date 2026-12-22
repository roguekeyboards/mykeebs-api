package repository

import (
	"context"
	"fmt"
	"sort"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
)

// BuildSwitchEntry is one entry in Build.Switches.
type BuildSwitchEntry struct {
	Switch string `dynamodbav:"switch" json:"switch"`
	Count  int    `dynamodbav:"count" json:"count"`
}

// BuildECPartEntry is one entry in Build.ECParts.
type BuildECPartEntry struct {
	ECPart string `dynamodbav:"ec_part" json:"ec_part"`
	Count  int    `dynamodbav:"count" json:"count"`
}

// Build types with special handling: an EC build lists ECParts, any other
// lists Switches.
const (
	BuildTypeMX = "MX"
	BuildTypeEC = "EC"
)

// BuildKeycapKitEntry references one kit by [KeycapKit.KitID].
type BuildKeycapKitEntry struct {
	KeycapSet string `dynamodbav:"keycap_set" json:"keycap_set"`
	Kit       string `dynamodbav:"kit" json:"kit"`
}

// BuildStabs holds lookup values in Name and MountType, validated by
// [github.com/roguekeyboards/mykeebs-api/internal/lookup.ValidateBuild].
type BuildStabs struct {
	Name      *string  `dynamodbav:"name,omitempty" json:"name,omitempty"`
	MountType *string  `dynamodbav:"mount_type,omitempty" json:"mount_type,omitempty"`
	Price     *float64 `dynamodbav:"price,omitempty" json:"price,omitempty"`
}

// BuildCaseMountType holds lookup values in Type and Durometer, validated by
// [github.com/roguekeyboards/mykeebs-api/internal/lookup.ValidateBuild].
type BuildCaseMountType struct {
	Type      *string `dynamodbav:"type,omitempty" json:"type,omitempty"`
	Durometer *string `dynamodbav:"durometer,omitempty" json:"durometer,omitempty"`
}

// BuildImageEntry is one value in [Build.Images]. Seq sets its place in the
// display order.
type BuildImageEntry struct {
	Path BuildImageKey `dynamodbav:"path" json:"-"`
	Seq  int           `dynamodbav:"seq" json:"-"`

	// Status is empty on images stored before moderation; read it through
	// [ImageStatus.Effective].
	Status          ImageStatus `dynamodbav:"status,omitempty" json:"-"`
	RejectionReason *string     `dynamodbav:"rejection_reason,omitempty" json:"-"`
}

// BuildImage is an image id paired with its stored entry.
type BuildImage struct {
	ImageID string
	Path    BuildImageKey
	Seq     int

	// Status is never empty.
	Status          ImageStatus
	RejectionReason *string
}

// SortedBuildImages flattens an Images map into a slice ordered by Seq.
func SortedBuildImages(images map[string]BuildImageEntry) []BuildImage {
	out := make([]BuildImage, 0, len(images))
	for id, entry := range images {
		out = append(out, BuildImage{
			ImageID:         id,
			Path:            entry.Path,
			Seq:             entry.Seq,
			Status:          entry.Status.Effective(),
			RejectionReason: entry.RejectionReason,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// BuildImagesMap builds an Images map from an ordered slice, assigning Seq
// by position: the inverse of [SortedBuildImages].
func BuildImagesMap(images []BuildImage) map[string]BuildImageEntry {
	if len(images) == 0 {
		return nil
	}
	out := make(map[string]BuildImageEntry, len(images))
	for i, img := range images {
		out[img.ImageID] = BuildImageEntry{Path: img.Path, Seq: i}
	}
	return out
}

// Build has UserID as the DynamoDB partition key and ID as the sort key.
// Plate and PCB are ids of Keyboard's plates and PCBs; reads treat one the
// keyboard no longer has as absent.
type Build struct {
	UserID   string `dynamodbav:"user_id" json:"-"`
	ID       string `dynamodbav:"id" json:"id"`
	Keyboard string `dynamodbav:"keyboard" json:"keyboard"`
	// BuildType is empty on builds stored before it existed; read it
	// through [Build.EffectiveBuildType].
	BuildType     string                `dynamodbav:"build_type,omitempty" json:"build_type,omitempty"`
	Plate         *string               `dynamodbav:"plate,omitempty" json:"plate,omitempty"`
	PCB           *string               `dynamodbav:"pcb,omitempty" json:"pcb,omitempty"`
	CaseMountType *BuildCaseMountType   `dynamodbav:"case_mount_type,omitempty" json:"case_mount_type,omitempty"`
	Stabs         *BuildStabs           `dynamodbav:"stabs,omitempty" json:"stabs,omitempty"`
	Foam          *bool                 `dynamodbav:"foam,omitempty" json:"foam,omitempty"`
	Switches      []BuildSwitchEntry    `dynamodbav:"switches,omitempty" json:"switches,omitempty"`
	ECParts       []BuildECPartEntry    `dynamodbav:"ec_parts,omitempty" json:"ec_parts,omitempty"`
	KeycapKits    []BuildKeycapKitEntry `dynamodbav:"keycap_kits,omitempty" json:"keycap_kits,omitempty"`
	Artisans      []string              `dynamodbav:"artisans,omitempty" json:"artisans,omitempty"`
	BuildDate     *string               `dynamodbav:"build_date,omitempty" json:"build_date,omitempty"`
	Notes         *string               `dynamodbav:"notes,omitempty" json:"notes,omitempty"`
	Visibility    Visibility            `dynamodbav:"visibility" json:"visibility"`
	// Images is keyed by image id; [SortedBuildImages] orders it.
	Images map[string]BuildImageEntry `dynamodbav:"images,omitempty" json:"-"`
}

// EffectiveBuildType is BuildType, or BuildTypeMX for a build stored
// before build types existed.
func (b Build) EffectiveBuildType() string {
	if b.BuildType == "" {
		return BuildTypeMX
	}
	return b.BuildType
}

// BuildRepository provides access to builds.
type BuildRepository interface {
	// List returns ownerID's builds whose Visibility is in visibilities,
	// filtered to keyboardID when non-empty. A cursor issued under a
	// different keyboardID is ErrInvalidCursor. Only the last page has fewer
	// than limit, and it can be empty.
	List(ctx context.Context, ownerID string, visibilities []Visibility, keyboardID string, limit int, cursor string) (builds []Build, nextCursor string, err error)

	// Get ignores visibility. It returns ErrNotFound if the build doesn't
	// exist.
	Get(ctx context.Context, ownerID, id string) (*Build, error)

	// Create returns ErrAlreadyExists on an ID collision.
	Create(ctx context.Context, b Build) (*Build, error)

	// Update rewrites the build's ref-markers in the same transaction. It
	// returns ErrNotFound if the caller has no build with b.ID, or
	// ErrMutationConflict if the transaction keeps losing to concurrent
	// writers.
	Update(ctx context.Context, b Build) (*Build, error)

	// Delete removes the build and its ref-markers atomically, and is
	// idempotent. Delete its image objects first: their keys are on the item.
	Delete(ctx context.Context, id string) error

	// DeleteAll removes every build the caller owns, ref-markers included.
	// Delete their image objects first. Idempotent.
	DeleteAll(ctx context.Context) error

	// AddImage adds image after every existing one, with Status pending;
	// image.ImageID must be set, and image.Seq and image.Status are ignored.
	// It returns ErrNotFound if the build doesn't exist, ErrImageLimitReached
	// if it already has [MaxImagesPerItem] images, or a wrapped error if
	// image.ImageID is already present.
	AddImage(ctx context.Context, buildID string, image BuildImage) error

	// DeleteImage returns the cleared key, or nil if imageID wasn't present.
	// It returns ErrNotFound if buildID doesn't exist.
	DeleteImage(ctx context.Context, buildID, imageID string) (*BuildImageKey, error)

	// ReorderImages puts the images in the order of imageIDs, which must
	// not be empty or hold duplicates. It returns ErrNotFound if buildID
	// doesn't exist, or ErrMutationConflict, changing nothing, if imageIDs
	// isn't exactly the build's images.
	ReorderImages(ctx context.Context, buildID string, imageIDs []string) error

	// SetImageStatus sets the image's status to `to` and its rejection
	// reason to reason (cleared when nil), only while Path is forPath and
	// the status is from (a missing status counts as approved). It returns
	// ok=false, not an error, if that condition fails or the item doesn't
	// exist.
	SetImageStatus(ctx context.Context, ownerID, buildID, imageID string, forPath BuildImageKey, from, to ImageStatus, reason *string) (ok bool, err error)

	// FindBuildsReferencingKeyboard returns the ids of every build owned by
	// ownerID whose keyboard field is keyboardID.
	FindBuildsReferencingKeyboard(ctx context.Context, ownerID, keyboardID string) ([]string, error)

	// FindBuildsReferencingSwitch returns the ids of every build owned by
	// ownerID with a switches[] entry referencing switchID.
	FindBuildsReferencingSwitch(ctx context.Context, ownerID, switchID string) ([]string, error)

	// FindBuildsReferencingECPart returns the ids of every build owned by
	// ownerID with an ec_parts[] entry referencing ecPartID.
	FindBuildsReferencingECPart(ctx context.Context, ownerID, ecPartID string) ([]string, error)

	// FindBuildsReferencingArtisan returns the ids of every build owned by
	// ownerID whose artisans[] lists artisanID.
	FindBuildsReferencingArtisan(ctx context.Context, ownerID, artisanID string) ([]string, error)

	// FindBuildsReferencingKeycapKit returns the ids of every build owned
	// by ownerID that uses kitID of keycapSetID.
	FindBuildsReferencingKeycapKit(ctx context.Context, ownerID, keycapSetID, kitID string) ([]string, error)

	// FindBuildsReferencingKeycapSet returns the ids of every build owned
	// by ownerID that uses any kit in keycapSetID, each once.
	FindBuildsReferencingKeycapSet(ctx context.Context, ownerID, keycapSetID string) ([]string, error)
}

// BuildImageKey is a build image's object key in a [BuildImageStore].
type BuildImageKey string

// NewBuildImageKey takes the owner from ctx so a caller can't address
// anyone else's prefix. It returns ErrNoUserID if ctx has no user.
func NewBuildImageKey(ctx context.Context, buildID, imageID string) (BuildImageKey, error) {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return "", ErrNoUserID
	}

	return BuildImageKey(fmt.Sprintf("builds/%s/%s/images/%s", ownerID, buildID, imageID)), nil
}

// BuildImageStore holds build image objects.
type BuildImageStore interface {
	// GetURL returns a GET URL for key on the images distribution: the
	// unsigned URL of its public copy if public, a signed URL otherwise.
	GetURL(ctx context.Context, key BuildImageKey, public bool) (url string, err error)

	// PresignPut returns a short-lived, single-use presigned PUT URL for
	// key, locked to contentType and size.
	PresignPut(ctx context.Context, key BuildImageKey, contentType string, size int64) (url string, err error)

	// Delete removes the object at key. Idempotent.
	Delete(ctx context.Context, key BuildImageKey) error
}
