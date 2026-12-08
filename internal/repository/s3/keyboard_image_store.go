package s3

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// KeyboardImageStore is the S3-backed repository.KeyboardImageStore.
type KeyboardImageStore struct {
	client  s3API
	presign s3PresignAPI
	buckets Buckets
	get     getSigner
	cdn     invalidator
}

var _ repository.KeyboardImageStore = (*KeyboardImageStore)(nil)

// NewKeyboardImageStore returns a KeyboardImageStore backed by client.
func NewKeyboardImageStore(client *s3.Client, presign *UploadPresigner, buckets Buckets, get *cloudfront.GetSigner, cdn *cloudfront.Invalidator) *KeyboardImageStore {
	return &KeyboardImageStore{
		client:  client,
		presign: presign,
		buckets: buckets,
		get:     get,
		cdn:     cdn,
	}
}

// SignGet implements repository.KeyboardImageStore.
func (s *KeyboardImageStore) SignGet(_ context.Context, key repository.KeyboardImageKey) (url string, err error) {
	return s.get.Sign(string(key))
}

// PresignPut implements repository.KeyboardImageStore.
func (s *KeyboardImageStore) PresignPut(ctx context.Context, key repository.KeyboardImageKey, contentType string, size int64) (string, error) {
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

// Delete implements repository.KeyboardImageStore.
func (s *KeyboardImageStore) Delete(ctx context.Context, key repository.KeyboardImageKey) error {
	return deleteImage(ctx, s.client, s.cdn, s.buckets, string(key))
}
