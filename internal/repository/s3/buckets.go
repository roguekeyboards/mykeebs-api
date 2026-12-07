package s3

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/log"
)

// Buckets names the bucket images are served from and the bucket uploads
// land in until moderation approves them.
type Buckets struct {
	Images  string
	Uploads string
}

// deleteImage deletes key from both buckets. A failed invalidation is
// logged, not returned.
func deleteImage(ctx context.Context, client s3API, cdn invalidator, buckets Buckets, key string) error {
	for _, bucket := range []string{buckets.Images, buckets.Uploads} {
		_, err := client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		if err != nil {
			return fmt.Errorf("deleting s3://%s/%s: %w", bucket, key, err)
		}
	}
	if err := cdn.Invalidate(ctx, "/"+key); err != nil {
		log.FromContext(ctx).Error("invalidating a deleted image", log.Error, err)
	}
	return nil
}
