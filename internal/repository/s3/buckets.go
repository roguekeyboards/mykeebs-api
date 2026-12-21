package s3

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// Buckets names the bucket images are served from and the bucket uploads
// land in until moderation approves them.
type Buckets struct {
	Images  string
	Uploads string
}

// deleteImage deletes key and its public copy.
func deleteImage(ctx context.Context, client s3API, buckets Buckets, key string) error {
	publicKey := repository.PublicImagePrefix + key
	for _, obj := range []struct{ bucket, key string }{
		{buckets.Uploads, key},
		{buckets.Images, key},
		{buckets.Images, publicKey},
	} {
		_, err := client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(obj.bucket), Key: aws.String(obj.key)})
		if err != nil {
			return fmt.Errorf("deleting s3://%s/%s: %w", obj.bucket, obj.key, err)
		}
	}
	return nil
}
