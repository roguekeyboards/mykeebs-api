package moderation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/cloudfront"
)

// ErrNotCurrent is returned for a key no item's image slot holds any more.
var ErrNotCurrent = errors.New("no item holds this image")

// ErrImageGone is returned when approving an image whose file has
// expired, whether S3 has deleted it yet or not.
var ErrImageGone = errors.New("the image's file has expired")

// Overrides changes moderation decisions by hand, for the operator CLI.
// Each one is recorded as a review, which takes its rejection off the
// list Rejections returns. An uphold or approve that succeeded but whose
// review failed to record is recorded by running it again.
type Overrides struct {
	s3      s3API
	images  *Images
	reviews *ReviewLog
	buckets Buckets
	cdn     invalidator
	now     func() time.Time
}

// NewOverrides returns Overrides for the images in buckets, served through
// the distribution cdn invalidates.
func NewOverrides(s3Client *s3.Client, images *Images, reviews *ReviewLog, buckets Buckets, cdn *cloudfront.Invalidator) *Overrides {
	return &Overrides{s3: s3Client, images: images, reviews: reviews, buckets: buckets, cdn: cdn, now: time.Now}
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

// Approve marks a rejected image approved and puts its file back where
// it's served. A file in the uploads bucket is copied to the images bucket
// and then deleted; one still in the images bucket has the tag that would
// expire it removed. already reports an image that was already approved,
// and restored whether its file was put back.
//
// The status is read first, so a key no item holds is reported as such
// rather than as an expired file, and a file that isn't a current rejected
// or approved image is left alone. The file is put back before the status
// write, the moderation function's order: if the write fails, the image is
// left rejected but no longer expiring, rather than approved with no file
// to serve.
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
	if uploaded {
		restored, err = o.restoreUpload(ctx, key, upload, already)
	} else {
		restored, err = o.restoreTagged(ctx, key)
	}
	if err != nil {
		return false, false, err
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
	return already, restored, o.reviews.Record(ctx, key, ActionApproved, "")
}

// restoreUpload copies key's upload to the images bucket, unless the image
// is already approved: its copy was made before its status was written.
func (o *Overrides) restoreUpload(ctx context.Context, key string, upload *s3.HeadObjectOutput, approved bool) (bool, error) {
	if err := o.checkNotExpired(key, upload); err != nil {
		return false, err
	}
	if approved {
		return false, nil
	}
	return true, copyUpload(ctx, o.s3, o.buckets, key)
}

// restoreTagged removes the rejected tag from key's file in the images
// bucket.
func (o *Overrides) restoreTagged(ctx context.Context, key string) (bool, error) {
	head, found, err := o.head(ctx, o.buckets.Images, key)
	if err != nil {
		return false, err
	}
	if !found {
		return false, fmt.Errorf("%w: %q", ErrImageGone, key)
	}
	if err := o.checkNotExpired(key, head); err != nil {
		return false, err
	}
	return o.untagRejected(ctx, key)
}

// head returns key's metadata in bucket. found is false if it isn't there.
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
// expired file can still exist for up to a day, and putting it back then
// doesn't save it.
func (o *Overrides) checkNotExpired(key string, head *s3.HeadObjectOutput) error {
	if expiry, ok := expiryDate(aws.ToString(head.Expiration)); ok && !expiry.After(o.now()) {
		return fmt.Errorf("%w on %s: %q", ErrImageGone, expiry.Format(time.DateOnly), key)
	}
	return nil
}

// expiryDate reads the expiry-date out of an x-amz-expiration header, e.g.
// expiry-date="Fri, 23 Dec 2012 00:00:00 GMT", rule-id="expire-rejected-images".
func expiryDate(header string) (time.Time, bool) {
	m := expiryDatePattern.FindStringSubmatch(header)
	if m == nil {
		return time.Time{}, false
	}
	t, err := http.ParseTime(m[1])
	return t, err == nil
}

var expiryDatePattern = regexp.MustCompile(`expiry-date="([^"]+)"`)

// Reject takes down an approved image: it marks it rejected with reason
// and tags it to expire like any other rejection, keeping any other tags.
// The lifecycle rule counts from upload, so an older image is deleted at
// its next run: a takedown is a decision already reviewed. gone reports a
// file already deleted, which needs no tag.
//
// The status is written before the tag, so a pending image is never
// tagged. An already rejected image that still lacks the tag can only be
// a takedown interrupted before tagging, since the moderation function
// tags before it writes, so the rerun tags it and records the takedown,
// completing it. already reports one that was rejected and tagged: a
// rejection awaiting review, or a finished takedown. Its reason is left as
// it was and nothing is recorded, so a queued rejection isn't cleared by
// mistake (Uphold is for that).
//
// Every run invalidates the key's cached copies last, after the tag that
// stops S3 serving the file and after the review is recorded, so a run
// whose invalidation failed is completed by running it again.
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
	added, gone, err := o.addRejectedTag(ctx, key)
	if err != nil {
		return false, false, err
	}
	already = already && !added
	if !already {
		if err := o.reviews.Record(ctx, key, ActionRejected, reason); err != nil {
			return false, false, err
		}
	}
	if err := o.cdn.Invalidate(ctx, "/"+key); err != nil {
		return false, false, err
	}
	return already, gone, nil
}

// RejectCopies takes down, with reason, every approved image of the same
// owner's switches whose file is identical to key's, and returns their
// keys. A switch split copies its approved image to the new switch, and
// the copy keeps the file's ETag, so taking down one image would otherwise
// leave its copies served. It does nothing for a key that isn't a switch
// image, or whose file is already gone.
func (o *Overrides) RejectCopies(ctx context.Context, key, reason string) ([]string, error) {
	ref, err := imagekey.Parse(key)
	if err != nil {
		return nil, err
	}
	if ref.Entity != imagekey.Switch {
		return nil, nil
	}

	head, err := o.s3.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &o.buckets.Images, Key: &key})
	if _, ok := errors.AsType[*s3types.NotFound](err); ok {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %q's metadata: %w", key, err)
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

// addRejectedTag adds the rejected tag to key's tags. added reports that
// it wasn't there already, gone that the file no longer exists.
func (o *Overrides) addRejectedTag(ctx context.Context, key string) (added, gone bool, err error) {
	out, err := o.s3.GetObjectTagging(ctx, &s3.GetObjectTaggingInput{Bucket: &o.buckets.Images, Key: &key})
	if isNoSuchKey(err) {
		return false, true, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("reading %q's tags: %w", key, err)
	}
	tags := slices.DeleteFunc(slices.Clone(out.TagSet), func(t s3types.Tag) bool {
		return aws.ToString(t.Key) == rejectedTagKey && aws.ToString(t.Value) == rejectedTagValue
	})
	if len(tags) < len(out.TagSet) {
		return false, false, nil
	}
	tags = slices.DeleteFunc(tags, func(t s3types.Tag) bool { return aws.ToString(t.Key) == rejectedTagKey })
	tags = append(tags, s3types.Tag{Key: aws.String(rejectedTagKey), Value: aws.String(rejectedTagValue)})
	_, err = o.s3.PutObjectTagging(ctx, &s3.PutObjectTaggingInput{Bucket: &o.buckets.Images, Key: &key, Tagging: &s3types.Tagging{TagSet: tags}})
	if isNoSuchKey(err) {
		return false, true, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("tagging %q rejected: %w", key, err)
	}
	return true, false, nil
}

// isNoSuchKey reports S3's NoSuchKey, which the object tagging calls
// return as a plain API error rather than *s3types.NoSuchKey.
func isNoSuchKey(err error) bool {
	return isAPIError(err, "NoSuchKey")
}

// untagRejected removes the rejected tag from key, keeping any others.
// untagged is false when there was none. A file the lifecycle rule
// deleted since it was checked is ErrImageGone.
func (o *Overrides) untagRejected(ctx context.Context, key string) (untagged bool, err error) {
	out, err := o.s3.GetObjectTagging(ctx, &s3.GetObjectTaggingInput{Bucket: &o.buckets.Images, Key: &key})
	if isNoSuchKey(err) {
		return false, fmt.Errorf("%w: %q", ErrImageGone, key)
	}
	if err != nil {
		return false, fmt.Errorf("reading %q's tags: %w", key, err)
	}
	kept := slices.DeleteFunc(slices.Clone(out.TagSet), func(t s3types.Tag) bool { return aws.ToString(t.Key) == rejectedTagKey })
	if len(kept) == len(out.TagSet) {
		return false, nil
	}
	if len(kept) == 0 {
		_, err = o.s3.DeleteObjectTagging(ctx, &s3.DeleteObjectTaggingInput{Bucket: &o.buckets.Images, Key: &key})
	} else {
		_, err = o.s3.PutObjectTagging(ctx, &s3.PutObjectTaggingInput{Bucket: &o.buckets.Images, Key: &key, Tagging: &s3types.Tagging{TagSet: kept}})
	}
	if isNoSuchKey(err) {
		return false, fmt.Errorf("%w: %q", ErrImageGone, key)
	}
	if err != nil {
		return false, fmt.Errorf("removing the rejected tag from %q: %w", key, err)
	}
	return true, nil
}

// override moves the image at key from one status to the other. already
// reports an image already at to, so a rerun after a partial failure
// succeeds.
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

// currentStatus returns the status of the image at key, failing unless an
// item still holds it and it's at from or already at to.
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
