package s3

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// OwnerImageStore is the S3-backed repository.OwnerImageStore.
type OwnerImageStore struct {
	client  s3API
	buckets Buckets
}

var _ repository.OwnerImageStore = (*OwnerImageStore)(nil)

// NewOwnerImageStore returns an OwnerImageStore backed by client.
func NewOwnerImageStore(client *s3.Client, buckets Buckets) *OwnerImageStore {
	return &OwnerImageStore{client: client, buckets: buckets}
}

// DeleteAll implements repository.OwnerImageStore.
func (s *OwnerImageStore) DeleteAll(ctx context.Context) error {
	ownerID, ok := apictx.UserID(ctx)
	if !ok {
		return fmt.Errorf("deleting all images: %w", repository.ErrNoUserID)
	}

	for _, prefix := range repository.OwnerImagePrefixes(ownerID) {
		for _, under := range []struct{ bucket, prefix string }{
			{s.buckets.Uploads, prefix},
			{s.buckets.Images, prefix},
			{s.buckets.Images, repository.PublicImagePrefix + prefix},
		} {
			if err := s.deleteUnder(ctx, under.bucket, under.prefix); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *OwnerImageStore) deleteUnder(ctx context.Context, bucket, prefix string) error {
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(prefix),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("listing s3://%s/%s: %w", bucket, prefix, err)
		}
		if len(page.Contents) == 0 {
			continue
		}
		if err := s.deleteObjects(ctx, bucket, page.Contents); err != nil {
			return fmt.Errorf("deleting under s3://%s/%s: %w", bucket, prefix, err)
		}
	}
	return nil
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
