// Package moderation moderates uploaded images with Rekognition, and holds
// the operator's overrides, rejection log and dead-letter queue tooling.
package moderation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	rektypes "github.com/aws/aws-sdk-go-v2/service/rekognition/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// The rejection reasons for an image that can never be moderated, as
// opposed to one a label rejected.
const (
	reasonNotWebP       = "not_webp"
	reasonTooLarge      = "too_large"
	reasonUnprocessable = "unprocessable"
)

// s3API is the subset of the S3 client the moderator and Overrides use.
type s3API interface {
	HeadObject(ctx context.Context, in *s3.HeadObjectInput, opts ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	CopyObject(ctx context.Context, in *s3.CopyObjectInput, opts ...func(*s3.Options)) (*s3.CopyObjectOutput, error)
	DeleteObject(ctx context.Context, in *s3.DeleteObjectInput, opts ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
	PutObjectTagging(ctx context.Context, in *s3.PutObjectTaggingInput, opts ...func(*s3.Options)) (*s3.PutObjectTaggingOutput, error)
	GetObjectTagging(ctx context.Context, in *s3.GetObjectTaggingInput, opts ...func(*s3.Options)) (*s3.GetObjectTaggingOutput, error)
	DeleteObjectTagging(ctx context.Context, in *s3.DeleteObjectTaggingInput, opts ...func(*s3.Options)) (*s3.DeleteObjectTaggingOutput, error)
	ListObjectsV2(ctx context.Context, in *s3.ListObjectsV2Input, opts ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
}

type invalidator interface {
	Invalidate(ctx context.Context, paths ...string) error
}

// rekognitionAPI is the subset of the Rekognition client the moderator
// uses.
type rekognitionAPI interface {
	DetectModerationLabels(ctx context.Context, in *rekognition.DetectModerationLabelsInput, opts ...func(*rekognition.Options)) (*rekognition.DetectModerationLabelsOutput, error)
}

// Buckets names the images and uploads buckets.
type Buckets struct {
	Images  string
	Uploads string
}

// Moderator handles the images and uploads buckets' ObjectCreated events.
type Moderator struct {
	s3          s3API
	rekognition rekognitionAPI
	images      *Images
	buckets     Buckets
	calibration bool
}

// New returns a Moderator. calibration lowers the confidence Rekognition
// reports labels at to 0, so every label is logged; decisions still use
// the per-category thresholds.
func New(s3Client *s3.Client, rekognitionClient *rekognition.Client, images *Images, buckets Buckets, calibration bool) *Moderator {
	return &Moderator{s3: s3Client, rekognition: rekognitionClient, images: images, buckets: buckets, calibration: calibration}
}

// Handle moderates every object in event. An approved upload is copied to
// the images bucket under the same key and then deleted; a rejected one is
// left for the uploads bucket's lifecycle rule. An image uploaded straight
// to the images bucket is tagged if rejected. An error means a temporary
// failure, so Lambda retries the whole event; images already decided are
// skipped on the retry.
func (m *Moderator) Handle(ctx context.Context, event events.S3Event) error {
	for _, rec := range event.Records {
		if err := m.moderate(ctx, rec.S3.Bucket.Name, rec.S3.Object.URLDecodedKey); err != nil {
			return err
		}
	}
	return nil
}

// ingestedKey marks the images-bucket copy of an approved upload, whose own
// ObjectCreated event must not moderate it again. A presigned PUT can't set
// it: S3 refuses x-amz-meta headers the URL didn't sign.
const ingestedKey = "ingested"

func (m *Moderator) moderate(ctx context.Context, bucket, key string) error {
	log := slog.With("key", key, "bucket", bucket)
	upload := bucket == m.buckets.Uploads

	ref, err := imagekey.Parse(key)
	if err != nil {
		log.Warn("ignoring an object that isn't an image", "error", err)
		return nil
	}

	// Read first: a deleted, replaced, duplicate or already-decided image
	// isn't sent to Rekognition again.
	status, current, err := m.images.Status(ctx, ref, key)
	if err != nil {
		return fmt.Errorf("reading the status of %q: %w", key, err)
	}
	if !current || status != repository.ImageStatusPending {
		log.Info("skipping an image that isn't pending", "current", current, "status", status)
		return nil
	}

	data, meta, err := m.read(ctx, bucket, key)
	if err != nil {
		return err
	}
	if !upload && meta[ingestedKey] != "" {
		log.Info("skipping an approved upload's copy")
		return nil
	}

	to, reason := repository.ImageStatusApproved, (*string)(nil)
	out, err := m.detect(ctx, key, data)
	switch r := unmoderatableReason(err); {
	case r != "":
		to, reason = repository.ImageStatusRejected, aws.String(r)
		log.Info("moderated image", "decision", to, "reason", *reason, "error", err.Error())
	case err != nil:
		return err
	default:
		d := decide(out.ModerationLabels)
		if d.Rejected {
			to, reason = repository.ImageStatusRejected, aws.String(d.Label)
		}
		log.Info("moderated image",
			"decision", to,
			"reason", aws.ToString(reason),
			"labels", loggedLabels(out.ModerationLabels),
			"model_version", aws.ToString(out.ModerationModelVersion),
			"content_types", loggedContentTypes(out.ContentTypes))
	}

	if upload {
		return m.ingest(ctx, log, ref, key, to, reason)
	}

	// Tagged before the status write, so a failed write's retry finds the
	// image still pending and tags it again rather than leaving it
	// untagged.
	if to == repository.ImageStatusRejected {
		if err := m.tagRejected(ctx, bucket, key); err != nil {
			return err
		}
	}

	ok, err := m.images.SetStatus(ctx, ref, key, repository.ImageStatusPending, to, reason)
	if err != nil {
		return fmt.Errorf("writing the status of %q: %w", key, err)
	}
	if !ok {
		log.Info("dropping the decision: the image changed while it was moderated")
	}
	return nil
}

// ingest records the decision on an upload. An approved one is copied to
// the images bucket before its status is written, so it's never approved
// without a file to serve, and the upload is deleted after.
func (m *Moderator) ingest(ctx context.Context, log *slog.Logger, ref imagekey.Ref, key string, to repository.ImageStatus, reason *string) error {
	if to == repository.ImageStatusApproved {
		if err := copyUpload(ctx, m.s3, m.buckets, key); err != nil {
			return err
		}
	}

	ok, err := m.images.SetStatus(ctx, ref, key, repository.ImageStatusPending, to, reason)
	if err != nil {
		return fmt.Errorf("writing the status of %q: %w", key, err)
	}
	if to != repository.ImageStatusApproved {
		if !ok {
			log.Info("dropping the decision: the image changed while it was moderated")
		}
		return nil
	}
	if !ok {
		return m.dropCopy(ctx, log, ref, key)
	}
	return deleteObject(ctx, m.s3, m.buckets.Uploads, key)
}

// dropCopy deletes the images-bucket copy of an upload whose approval
// wasn't written, unless a duplicate delivery of the same event approved it
// meanwhile.
func (m *Moderator) dropCopy(ctx context.Context, log *slog.Logger, ref imagekey.Ref, key string) error {
	status, current, err := m.images.Status(ctx, ref, key)
	if err != nil {
		return fmt.Errorf("reading the status of %q: %w", key, err)
	}
	if current && status == repository.ImageStatusApproved {
		log.Info("the upload was already approved")
		return deleteObject(ctx, m.s3, m.buckets.Uploads, key)
	}
	log.Info("dropping the decision: the image changed while it was moderated")
	return deleteObject(ctx, m.s3, m.buckets.Images, key)
}

// copyUpload copies key's upload to the images bucket, marked so the
// images bucket's event doesn't moderate it again.
func copyUpload(ctx context.Context, client s3API, buckets Buckets, key string) error {
	_, err := client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:            &buckets.Images,
		Key:               &key,
		CopySource:        aws.String(buckets.Uploads + "/" + url.PathEscape(key)),
		ContentType:       aws.String("image/webp"),
		Metadata:          map[string]string{ingestedKey: "true"},
		MetadataDirective: s3types.MetadataDirectiveReplace,
	})
	if err != nil {
		return fmt.Errorf("copying %q to the images bucket: %w", key, err)
	}
	return nil
}

func deleteObject(ctx context.Context, client s3API, bucket, key string) error {
	if _, err := client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &bucket, Key: &key}); err != nil {
		return fmt.Errorf("deleting %q from %s: %w", key, bucket, err)
	}
	return nil
}

// detect sends the image to Rekognition, re-encoded from WebP, which
// Rekognition can't read, to JPEG.
func (m *Moderator) detect(ctx context.Context, key string, data []byte) (*rekognition.DetectModerationLabelsOutput, error) {
	if len(data) > repository.MaxImageSizeBytes {
		return nil, fmt.Errorf("%w: %d bytes is over %d", errTooLarge, len(data), repository.MaxImageSizeBytes)
	}
	jpeg, err := webpToJPEG(data)
	if err != nil {
		return nil, err
	}

	out, err := m.rekognition.DetectModerationLabels(ctx, &rekognition.DetectModerationLabelsInput{
		Image:         &rektypes.Image{Bytes: jpeg},
		MinConfidence: aws.Float32(minConfidence(m.calibration)),
	})
	if err != nil {
		if permanent(err) {
			return nil, fmt.Errorf("%w: %w", errUnprocessable, err)
		}
		return nil, fmt.Errorf("detecting moderation labels for %q: %w", key, err)
	}
	return out, nil
}

// unmoderatableReason is the rejection reason for err if it marks an image
// that can never be moderated, or "" if it doesn't.
func unmoderatableReason(err error) string {
	switch {
	case errors.Is(err, errNotWebP):
		return reasonNotWebP
	case errors.Is(err, errTooLarge):
		return reasonTooLarge
	case errors.Is(err, errUnprocessable):
		return reasonUnprocessable
	default:
		return ""
	}
}

func (m *Moderator) read(ctx context.Context, bucket, key string) ([]byte, map[string]string, error) {
	obj, err := m.s3.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return nil, nil, fmt.Errorf("reading %q: %w", key, err)
	}
	defer func() { _ = obj.Body.Close() }()
	data, err := io.ReadAll(obj.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("reading %q: %w", key, err)
	}
	return data, obj.Metadata, nil
}

// permanent reports whether Rekognition refused the image itself, so a
// retry can't succeed.
func permanent(err error) bool {
	var format *rektypes.InvalidImageFormatException
	var tooLarge *rektypes.ImageTooLargeException
	var invalid *rektypes.InvalidParameterException
	return errors.As(err, &format) || errors.As(err, &tooLarge) || errors.As(err, &invalid)
}

// The tag the moderation function puts on a rejected image, which the
// bucket's expire-rejected-images lifecycle rule in template.yaml filters on.
const (
	rejectedTagKey   = "moderation"
	rejectedTagValue = "rejected"
)

// tagRejected marks the object for the bucket's lifecycle rule, which
// expires rejected images.
func (m *Moderator) tagRejected(ctx context.Context, bucket, key string) error {
	_, err := m.s3.PutObjectTagging(ctx, &s3.PutObjectTaggingInput{
		Bucket: &bucket,
		Key:    &key,
		Tagging: &s3types.Tagging{TagSet: []s3types.Tag{
			{Key: aws.String(rejectedTagKey), Value: aws.String(rejectedTagValue)},
		}},
	})
	if err != nil {
		return fmt.Errorf("tagging %q rejected: %w", key, err)
	}
	return nil
}

type loggedLabel struct {
	Name       string  `json:"name"`
	Parent     string  `json:"parent,omitempty"`
	Level      int32   `json:"level"`
	Confidence float32 `json:"confidence"`
}

func loggedLabels(labels []rektypes.ModerationLabel) []loggedLabel {
	out := make([]loggedLabel, len(labels))
	for i, l := range labels {
		out[i] = loggedLabel{
			Name:       aws.ToString(l.Name),
			Parent:     aws.ToString(l.ParentName),
			Level:      aws.ToInt32(l.TaxonomyLevel),
			Confidence: aws.ToFloat32(l.Confidence),
		}
	}
	return out
}

type loggedContentType struct {
	Name       string  `json:"name"`
	Confidence float32 `json:"confidence"`
}

func loggedContentTypes(types []rektypes.ContentType) []loggedContentType {
	out := make([]loggedContentType, len(types))
	for i, t := range types {
		out[i] = loggedContentType{Name: aws.ToString(t.Name), Confidence: aws.ToFloat32(t.Confidence)}
	}
	return out
}
