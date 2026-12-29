// Package images puts, checks and removes image objects directly, for specs
// that need an image object behind a seeded record or check where an
// upload ended up.
package images

import (
	"bytes"
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
	"github.com/roguekeyboards/mykeebs-api/test/functional/support/api"
)

// Put writes [api.TestImageBytes] at key.
func Put(ctx context.Context, key string) error {
	client, err := s3Client(ctx)
	if err != nil {
		return err
	}
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(support.ImagesBucketName()),
		Key:    aws.String(key),
		Body:   bytes.NewReader(api.TestImageBytes),
	})
	return err
}

// Exists reports whether an object is at key in the images bucket.
func Exists(ctx context.Context, key string) (bool, error) {
	return exists(ctx, support.ImagesBucketName(), key)
}

// UploadExists reports whether an object is at key in the uploads bucket.
func UploadExists(ctx context.Context, key string) (bool, error) {
	return exists(ctx, support.UploadsBucketName(), key)
}

func exists(ctx context.Context, bucket, key string) (bool, error) {
	client, err := s3Client(ctx)
	if err != nil {
		return false, err
	}
	_, err = client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if _, ok := errors.AsType[*s3types.NotFound](err); ok {
		return false, nil
	}
	return err == nil, err
}

// Delete removes the object at key. A missing object is not an error.
func Delete(ctx context.Context, key string) error {
	client, err := s3Client(ctx)
	if err != nil {
		return err
	}
	_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(support.ImagesBucketName()),
		Key:    aws.String(key),
	})
	return err
}

func s3Client(ctx context.Context) (*s3.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	endpoint := support.S3EndpointURL()
	if endpoint != "" {
		cfg.Credentials = credentials.NewStaticCredentialsProvider("test", "test", "")
	}
	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	}), nil
}
