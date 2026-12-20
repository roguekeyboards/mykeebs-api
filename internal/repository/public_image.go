package repository

import "context"

// PublicImagePrefix prefixes an image's key to give its public copy's key.
const PublicImagePrefix = "public/"

// PublicImageMaxAge is the public copies' Cache-Control max-age, in seconds.
const PublicImageMaxAge = 4 * 60 * 60

// PublicImageStore holds the unsigned public copies of approved images. Its
// keys are the images' own keys, without PublicImagePrefix.
type PublicImageStore interface {
	// List returns the keys under prefix that have a public copy.
	List(ctx context.Context, prefix string) ([]string, error)
	// Publish copies the image at key to its public copy. It returns
	// ErrNotFound if the image has no file.
	Publish(ctx context.Context, key string) error
	// Unpublish deletes key's public copy. Idempotent.
	Unpublish(ctx context.Context, key string) error
	// EachImage calls fn with every approved image's key, stopping at fn's
	// first error.
	EachImage(ctx context.Context, fn func(key string) error) error
}
