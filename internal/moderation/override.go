package moderation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// ErrNotCurrent is returned for a key no item's image slot holds any more.
var ErrNotCurrent = errors.New("no item holds this image")

// ErrImageGone is returned when approving an image whose file has
// expired, whether S3 has deleted it yet or not.
var ErrImageGone = errors.New("the image's file has expired")

// Overrides changes moderation decisions by hand. Each one is recorded as a
// review, which takes its rejection off the list [Rejections] returns. An
// uphold or approve whose review failed to record is recorded by running it
// again.
type Overrides struct {
	s3        s3API
	images    *Images
	reviews   *ReviewLog
	publisher imagepublish.Syncer
	buckets   Buckets
	cdn       invalidator
	now       func() time.Time
}

// NewOverrides returns Overrides for the images in buckets, served through
// the distribution cdn invalidates.
func NewOverrides(s3Client *s3.Client, images *Images, reviews *ReviewLog, publisher imagepublish.Syncer, buckets Buckets, cdn *cloudfront.Invalidator) *Overrides {
	return &Overrides{s3: s3Client, images: images, reviews: reviews, publisher: publisher, buckets: buckets, cdn: cdn, now: time.Now}
}

// Uphold records that a rejection was reviewed and stands. It changes
// nothing else: the image stays rejected and its file still expires.
func (o *Overrides) Uphold(ctx context.Context, key string) error {
	ref, err := imagekey.Parse(key)
	if err != nil {
		return err
	}
	rejected := repository.ImageStatusRejected
	if _, err := o.currentStatus(ctx, ref, key, rejected, rejected); err != nil {
		return err
	}
	return o.reviews.Record(ctx, key, ActionUpheld, "")
}

// Approve marks a rejected image approved and moves its file from the
// uploads bucket back to the images bucket. already reports an image that
// was already approved, and restored whether its file was put back. The
// file is put back before the status write, so the image is never approved
// with no file to serve. Its item's public copies are synced last.
func (o *Overrides) Approve(ctx context.Context, key string) (already, restored bool, err error) {
	ref, err := imagekey.Parse(key)
	if err != nil {
		return false, false, err
	}
	from, to := repository.ImageStatusRejected, repository.ImageStatusApproved
	status, err := o.currentStatus(ctx, ref, key, from, to)
	if err != nil {
		return false, false, err
	}
	already = status == to
	upload, uploaded, err := o.head(ctx, o.buckets.Uploads, key)
	if err != nil {
		return false, false, err
	}
	switch {
	case uploaded:
		if restored, err = o.restoreUpload(ctx, key, upload, already); err != nil {
			return false, false, err
		}
	case !already:
		return false, false, fmt.Errorf("%w: %q", ErrImageGone, key)
	}
	if !already {
		if already, err = o.override(ctx, ref, key, from, to, nil); err != nil {
			return false, false, err
		}
	}
	if uploaded {
		if err := deleteObject(ctx, o.s3, o.buckets.Uploads, key); err != nil {
			return false, false, err
		}
	}
	if err := o.reviews.Record(ctx, key, ActionApproved, ""); err != nil {
		return already, restored, err
	}
	if err := o.publisher.Sync(ctx, imagepublish.ItemOf(ref)); err != nil {
		return already, restored, fmt.Errorf("syncing public copies: %w", err)
	}
	return already, restored, nil
}

// restoreUpload skips the copy for an approved image, whose copy was made
// before its status was written.
func (o *Overrides) restoreUpload(ctx context.Context, key string, upload *s3.HeadObjectOutput, approved bool) (bool, error) {
	if err := o.checkNotExpired(key, upload); err != nil {
		return false, err
	}
	if approved {
		return false, nil
	}
	return true, copyUpload(ctx, o.s3, o.buckets, key)
}

func (o *Overrides) head(ctx context.Context, bucket, key string) (out *s3.HeadObjectOutput, found bool, err error) {
	out, err = o.s3.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &bucket, Key: &key})
	if _, ok := errors.AsType[*s3types.NotFound](err); ok {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("reading %q's metadata in %s: %w", key, bucket, err)
	}
	return out, true, nil
}

// checkNotExpired fails when head's file is past the expiry date S3
// reports for it: the lifecycle rule deletes in the background, so an
// expired file can still exist for up to a day.
func (o *Overrides) checkNotExpired(key string, head *s3.HeadObjectOutput) error {
	if expiry, ok := expiryDate(aws.ToString(head.Expiration)); ok && !expiry.After(o.now()) {
		return fmt.Errorf("%w on %s: %q", ErrImageGone, expiry.Format(time.DateOnly), key)
	}
	return nil
}

// expiryDate reads the expiry-date out of an x-amz-expiration header, e.g.
// expiry-date="Fri, 23 Dec 2012 00:00:00 GMT", rule-id="expire-uploads".
func expiryDate(header string) (time.Time, bool) {
	m := expiryDatePattern.FindStringSubmatch(header)
	if m == nil {
		return time.Time{}, false
	}
	t, err := http.ParseTime(m[1])
	return t, err == nil
}

var expiryDatePattern = regexp.MustCompile(`expiry-date="([^"]+)"`)

// Reject takes down an approved image: it marks it rejected with reason,
// moves its file to the uploads bucket, whose lifecycle rule expires it, and
// deletes its public copy.
// gone reports a file already deleted.
//
// The status is written before the file moves, so a pending image's file is
// never moved. A rejected image whose file is still in the images bucket is
// an interrupted takedown, which a rerun completes. already reports one
// rejected with no file in the images bucket; its reason is left as it was
// and nothing is recorded, so a queued rejection isn't cleared
// ([Overrides.Uphold] is for that). The key's cached copies are invalidated
// last, so a run whose invalidation failed is completed by running it again.
func (o *Overrides) Reject(ctx context.Context, key, reason string) (already, gone bool, err error) {
	if strings.TrimSpace(reason) == "" {
		return false, false, errors.New("a rejection reason can't be blank")
	}
	ref, err := imagekey.Parse(key)
	if err != nil {
		return false, false, err
	}
	already, err = o.override(ctx, ref, key, repository.ImageStatusApproved, repository.ImageStatusRejected, &reason)
	if err != nil {
		return false, false, err
	}
	moved, gone, err := o.moveToUploads(ctx, key)
	if err != nil {
		return false, false, err
	}
	publicKey := repository.PublicImagePrefix + key
	if err := deleteObject(ctx, o.s3, o.buckets.Images, publicKey); err != nil {
		return false, false, err
	}
	already = already && !moved
	if !already {
		if err := o.reviews.Record(ctx, key, ActionRejected, reason); err != nil {
			return false, false, err
		}
	}
	if err := o.cdn.Invalidate(ctx, "/"+key, "/"+publicKey); err != nil {
		return false, false, err
	}
	return already, gone, nil
}

// moveToUploads returns moved false for a file not in the images bucket,
// and gone for one in neither bucket.
func (o *Overrides) moveToUploads(ctx context.Context, key string) (moved, gone bool, err error) {
	_, found, err := o.head(ctx, o.buckets.Images, key)
	if err != nil {
		return false, false, err
	}
	if !found {
		_, uploaded, err := o.head(ctx, o.buckets.Uploads, key)
		return false, !uploaded, err
	}
	_, err = o.s3.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     &o.buckets.Uploads,
		Key:        &key,
		CopySource: aws.String(o.buckets.Images + "/" + url.PathEscape(key)),
	})
	if err != nil {
		return false, false, fmt.Errorf("copying %q to the uploads bucket: %w", key, err)
	}
	return true, false, deleteObject(ctx, o.s3, o.buckets.Images, key)
}

// RejectCopies takes down, with reason, every approved image of the same
// owner's switches whose file has key's ETag, and returns their keys: a
// switch split copies its image. It does nothing for a key that isn't a
// switch image, or whose file is in neither the images nor the uploads
// bucket.
func (o *Overrides) RejectCopies(ctx context.Context, key, reason string) ([]string, error) {
	ref, err := imagekey.Parse(key)
	if err != nil {
		return nil, err
	}
	if ref.Entity != imagekey.Switch {
		return nil, nil
	}

	head, found, err := o.head(ctx, o.buckets.Images, key)
	if err == nil && !found {
		head, found, err = o.head(ctx, o.buckets.Uploads, key)
	}
	if err != nil || !found {
		return nil, err
	}

	var copies []string
	paginator := s3.NewListObjectsV2Paginator(o.s3, &s3.ListObjectsV2Input{
		Bucket: &o.buckets.Images,
		Prefix: aws.String(fmt.Sprintf("switches/%s/", ref.OwnerID)),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return copies, fmt.Errorf("listing %s's switch images: %w", ref.OwnerID, err)
		}
		for _, obj := range page.Contents {
			copyKey := aws.ToString(obj.Key)
			if copyKey == key || aws.ToString(obj.ETag) != aws.ToString(head.ETag) {
				continue
			}
			rejected, err := o.rejectIfApproved(ctx, copyKey, reason)
			if err != nil {
				return copies, err
			}
			if rejected {
				copies = append(copies, copyKey)
			}
		}
	}
	return copies, nil
}

func (o *Overrides) rejectIfApproved(ctx context.Context, key, reason string) (bool, error) {
	ref, err := imagekey.Parse(key)
	if err != nil {
		return false, nil //nolint:nilerr // an object that isn't an image isn't a copy
	}
	status, current, err := o.images.Status(ctx, ref, key)
	if err != nil {
		return false, fmt.Errorf("reading the status of %q: %w", key, err)
	}
	if !current || status != repository.ImageStatusApproved {
		return false, nil
	}
	if _, _, err := o.Reject(ctx, key, reason); err != nil {
		return false, fmt.Errorf("taking down copy %q: %w", key, err)
	}
	return true, nil
}

// override reports already for an image already at to, so a rerun after a
// partial failure succeeds.
func (o *Overrides) override(ctx context.Context, ref imagekey.Ref, key string, from, to repository.ImageStatus, reason *string) (already bool, err error) {
	ok, err := o.images.SetStatus(ctx, ref, key, from, to, reason)
	if err != nil {
		return false, fmt.Errorf("writing the status of %q: %w", key, err)
	}
	if ok {
		return false, nil
	}

	status, err := o.currentStatus(ctx, ref, key, from, to)
	if err != nil {
		return false, err
	}
	if status != to {
		return false, fmt.Errorf("%q changed while it was being updated; run this again", key)
	}
	return true, nil
}

func (o *Overrides) currentStatus(ctx context.Context, ref imagekey.Ref, key string, from, to repository.ImageStatus) (repository.ImageStatus, error) {
	status, current, err := o.images.Status(ctx, ref, key)
	switch {
	case err != nil:
		return "", fmt.Errorf("reading the status of %q: %w", key, err)
	case !current:
		return "", fmt.Errorf("%w: %q", ErrNotCurrent, key)
	case status != from && status != to:
		return "", fmt.Errorf("%q is %s, not %s", key, status, from)
	}
	return status, nil
}
