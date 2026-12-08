package s3

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// ArtisanImageStore is the S3-backed repository.ArtisanImageStore.
type ArtisanImageStore struct {
	client  s3API
	presign s3PresignAPI
	buckets Buckets
	get     getSigner
	cdn     invalidator
}

var _ repository.ArtisanImageStore = (*ArtisanImageStore)(nil)

// NewArtisanImageStore returns an ArtisanImageStore backed by client.
func NewArtisanImageStore(client *s3.Client, presign *UploadPresigner, buckets Buckets, get *cloudfront.GetSigner, cdn *cloudfront.Invalidator) *ArtisanImageStore {
	return &ArtisanImageStore{
		client:  client,
		presign: presign,
		buckets: buckets,
		get:     get,
		cdn:     cdn,
	}
}

// SignGet implements repository.ArtisanImageStore.
func (s *ArtisanImageStore) SignGet(_ context.Context, key repository.ArtisanImageKey) (url string, err error) {
	return s.get.Sign(string(key))
}

// PresignPut implements repository.ArtisanImageStore.
func (s *ArtisanImageStore) PresignPut(ctx context.Context, key repository.ArtisanImageKey, contentType string, size int64) (string, error) {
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

// Delete implements repository.ArtisanImageStore.
func (s *ArtisanImageStore) Delete(ctx context.Context, key repository.ArtisanImageKey) error {
	return deleteImage(ctx, s.client, s.cdn, s.buckets, string(key))
}
