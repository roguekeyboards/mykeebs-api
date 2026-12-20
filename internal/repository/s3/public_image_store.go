package s3

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

var publicCacheControl = "public, max-age=" + strconv.Itoa(repository.PublicImageMaxAge)

// PublicImageStore is the S3-backed repository.PublicImageStore.
type PublicImageStore struct {
	client s3API
	bucket string
}

var _ repository.PublicImageStore = (*PublicImageStore)(nil)

// NewPublicImageStore returns a PublicImageStore for the images bucket.
func NewPublicImageStore(client *s3.Client, imagesBucket string) *PublicImageStore {
	return &PublicImageStore{client: client, bucket: imagesBucket}
}

// List implements repository.PublicImageStore.
func (s *PublicImageStore) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string
	err := s.each(ctx, repository.PublicImagePrefix+prefix, func(key string) error {
		keys = append(keys, strings.TrimPrefix(key, repository.PublicImagePrefix))
		return nil
	})
	return keys, err
}

// Publish implements repository.PublicImageStore.
func (s *PublicImageStore) Publish(ctx context.Context, key string) error {
	// Replacing the metadata drops Content-Type unless it's set again.
	head, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if _, ok := errors.AsType[*types.NotFound](err); ok {
		return fmt.Errorf("reading s3://%s/%s: %w", s.bucket, key, repository.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("reading s3://%s/%s: %w", s.bucket, key, err)
	}
	_, err = s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:            aws.String(s.bucket),
		Key:               aws.String(repository.PublicImagePrefix + key),
		CopySource:        aws.String((&url.URL{Path: s.bucket + "/" + key}).EscapedPath()),
		MetadataDirective: types.MetadataDirectiveReplace,
		ContentType:       head.ContentType,
		CacheControl:      aws.String(publicCacheControl),
	})
	if err != nil {
		return fmt.Errorf("publishing s3://%s/%s: %w", s.bucket, key, err)
	}
	return nil
}

// Unpublish implements repository.PublicImageStore.
func (s *PublicImageStore) Unpublish(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(repository.PublicImagePrefix + key),
	})
	if err != nil {
		return fmt.Errorf("unpublishing s3://%s/%s: %w", s.bucket, key, err)
	}
	return nil
}

// EachImage implements repository.PublicImageStore.
func (s *PublicImageStore) EachImage(ctx context.Context, fn func(key string) error) error {
	return s.each(ctx, "", func(key string) error {
		if strings.HasPrefix(key, repository.PublicImagePrefix) {
			return nil
		}
		return fn(key)
	})
}

func (s *PublicImageStore) each(ctx context.Context, prefix string, fn func(key string) error) error {
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("listing s3://%s/%s: %w", s.bucket, prefix, err)
		}
		for _, o := range page.Contents {
			if err := fn(aws.ToString(o.Key)); err != nil {
				return err
			}
		}
	}
	return nil
}
