package s3

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// OwnerImageStore is the S3-backed repository.OwnerImageStore.
type OwnerImageStore struct {
	client  s3API
	buckets Buckets
	cdn     invalidator
}

var _ repository.OwnerImageStore = (*OwnerImageStore)(nil)

// NewOwnerImageStore returns an OwnerImageStore backed by client.
func NewOwnerImageStore(client *s3.Client, buckets Buckets, cdn *cloudfront.Invalidator) *OwnerImageStore {
	return &OwnerImageStore{client: client, buckets: buckets, cdn: cdn}
}

// DeleteAll implements repository.OwnerImageStore.
func (s *OwnerImageStore) DeleteAll(ctx context.Context) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("deleting all images: %w", repository.ErrNoUserID)
	}

	if _, err := s.deleteAll(ctx, s.buckets.Uploads, ownerID); err != nil {
		return err
	}
	deleted, err := s.deleteAll(ctx, s.buckets.Images, ownerID)
	if err != nil {
		return err
	}

	if len(deleted) == 0 {
		return nil
	}
	if err := s.cdn.Invalidate(ctx, deleted...); err != nil {
		log.FromContext(ctx).Error("invalidating deleted images", log.Error, err, log.OwnerID, ownerID)
	}

	return nil
}

// deleteAll returns the prefixes it deleted objects under, as invalidation
// paths.
func (s *OwnerImageStore) deleteAll(ctx context.Context, bucket, ownerID string) ([]string, error) {
	var deleted []string
	for _, prefix := range repository.OwnerImagePrefixes(ownerID) {
		pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
			Bucket: aws.String(bucket),
			Prefix: aws.String(prefix),
		})
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				return nil, fmt.Errorf("listing s3://%s/%s: %w", bucket, prefix, err)
			}
			if len(page.Contents) == 0 {
				continue
			}
			if err := s.deleteObjects(ctx, bucket, page.Contents); err != nil {
				return nil, fmt.Errorf("deleting under s3://%s/%s: %w", bucket, prefix, err)
			}
			if !slices.Contains(deleted, "/"+prefix+"*") {
				deleted = append(deleted, "/"+prefix+"*")
			}
		}
	}
	return deleted, nil
}

func (s *OwnerImageStore) deleteObjects(ctx context.Context, bucket string, objects []types.Object) error {
	ids := make([]types.ObjectIdentifier, 0, len(objects))
	for _, o := range objects {
		ids = append(ids, types.ObjectIdentifier{Key: o.Key})
	}
	out, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
		Bucket: aws.String(bucket),
		Delete: &types.Delete{Objects: ids, Quiet: aws.Bool(true)},
	})
	if err != nil {
		return err
	}
	// DeleteObjects succeeds as a request even when some keys fail.
	errs := make([]error, 0, len(out.Errors))
	for _, e := range out.Errors {
		errs = append(errs, fmt.Errorf("%s: %s", aws.ToString(e.Key), aws.ToString(e.Message)))
	}
	return errors.Join(errs...)
}
