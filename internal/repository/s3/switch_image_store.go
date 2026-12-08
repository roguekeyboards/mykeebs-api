package s3

import (
	"context"
	"fmt"
	"net/url"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// SwitchImageStore is the S3-backed repository.SwitchImageStore.
type SwitchImageStore struct {
	client  s3API
	presign s3PresignAPI
	buckets Buckets
	get     getSigner
	cdn     invalidator
}

var _ repository.SwitchImageStore = (*SwitchImageStore)(nil)

// NewSwitchImageStore returns a SwitchImageStore backed by client.
func NewSwitchImageStore(client *s3.Client, presign *UploadPresigner, buckets Buckets, get *cloudfront.GetSigner, cdn *cloudfront.Invalidator) *SwitchImageStore {
	return &SwitchImageStore{
		client:  client,
		presign: presign,
		buckets: buckets,
		get:     get,
		cdn:     cdn,
	}
}

// SignGet implements repository.SwitchImageStore.
func (s *SwitchImageStore) SignGet(_ context.Context, key repository.SwitchImageKey) (url string, err error) {
	return s.get.Sign(string(key))
}

// PresignPut implements repository.SwitchImageStore.
func (s *SwitchImageStore) PresignPut(ctx context.Context, key repository.SwitchImageKey, contentType string, size int64) (string, error) {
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

// Delete implements repository.SwitchImageStore.
func (s *SwitchImageStore) Delete(ctx context.Context, key repository.SwitchImageKey) error {
	return deleteImage(ctx, s.client, s.cdn, s.buckets, string(key))
}

// Copy implements repository.SwitchImageStore.
func (s *SwitchImageStore) Copy(ctx context.Context, from, to repository.SwitchImageKey) error {
	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(s.buckets.Images),
		Key:        aws.String(string(to)),
		CopySource: aws.String((&url.URL{Path: s.buckets.Images + "/" + string(from)}).EscapedPath()),
	})
	if err != nil {
		return fmt.Errorf("copying s3://%s/%s to %s: %w", s.buckets.Images, from, to, err)
	}

	return nil
}
