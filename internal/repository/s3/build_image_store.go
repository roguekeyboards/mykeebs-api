package s3

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// BuildImageStore is the S3-backed repository.BuildImageStore.
type BuildImageStore struct {
	client  s3API
	presign s3PresignAPI
	buckets Buckets
	get     getSigner
}

var _ repository.BuildImageStore = (*BuildImageStore)(nil)

// NewBuildImageStore returns a BuildImageStore backed by client.
func NewBuildImageStore(client *s3.Client, presign *UploadPresigner, buckets Buckets, get *cloudfront.GetSigner) *BuildImageStore {
	return &BuildImageStore{
		client:  client,
		presign: presign,
		buckets: buckets,
		get:     get,
	}
}

// GetURL implements repository.BuildImageStore.
func (s *BuildImageStore) GetURL(_ context.Context, key repository.BuildImageKey, public bool) (url string, err error) {
	return s.get.URL(string(key), public)
}

// PresignPut implements repository.BuildImageStore.
func (s *BuildImageStore) PresignPut(ctx context.Context, key repository.BuildImageKey, contentType string, size int64) (string, error) {
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.buckets.Uploads),
		Key:           aws.String(string(key)),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
		IfNoneMatch:   aws.String("*"),
	})
	if err != nil {
		return "", fmt.Errorf("presigning PUT s3://%s/%s (content-type %q, %d bytes): %w", s.buckets.Uploads, key, contentType, size, err)
	}

	return req.URL, nil
}

// Delete implements repository.BuildImageStore.
func (s *BuildImageStore) Delete(ctx context.Context, key repository.BuildImageKey) error {
	return deleteImage(ctx, s.client, s.buckets, string(key))
}
