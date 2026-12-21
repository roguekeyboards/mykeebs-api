package moderation

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"os"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	rektypes "github.com/aws/aws-sdk-go-v2/service/rekognition/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	ipmocks "github.com/roguekeyboards/mykeebs-api/internal/imagepublish/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/moderation/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	repomocks "github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

const (
	testBucket  = "images"
	testUploads = "uploads"
	testKey     = "switches/alice/sw1/image/up1"
)

type ModeratorSuite struct {
	suite.Suite
	s3          *mocks.MockS3API
	rekognition *mocks.MockRekognitionAPI
	switches    *repomocks.MockSwitchRepository
	syncer      *ipmocks.MockSyncer
	moderator   *Moderator
}

func TestModeratorSuite(t *testing.T) {
	suite.Run(t, new(ModeratorSuite))
}

func (s *ModeratorSuite) SetupTest() {
	s.s3 = mocks.NewMockS3API(s.T())
	s.rekognition = mocks.NewMockRekognitionAPI(s.T())
	s.switches = repomocks.NewMockSwitchRepository(s.T())
	s.syncer = ipmocks.NewMockSyncer(s.T())
	s.moderator = &Moderator{
		s3:          s.s3,
		rekognition: s.rekognition,
		images:      &Images{Switches: s.switches},
		publisher:   s.syncer,
		buckets:     Buckets{Images: testBucket, Uploads: testUploads},
	}
}

func (s *ModeratorSuite) synced() {
	s.syncer.EXPECT().Sync(mock.Anything, imagepublish.Item{Entity: imagekey.Switch, OwnerID: "alice", ID: "sw1"}).Return(nil)
}

func (s *ModeratorSuite) handle(key string) error {
	return s.handleIn(testUploads, key)
}

func (s *ModeratorSuite) handleIn(bucket, key string) error {
	return s.moderator.Handle(s.T().Context(), events.S3Event{Records: []events.S3EventRecord{{
		S3: events.S3Entity{
			Bucket: events.S3Bucket{Name: bucket},
			Object: events.S3Object{Key: key, URLDecodedKey: key},
		},
	}}})
}

func (s *ModeratorSuite) stored(path string, status repository.ImageStatus) {
	p := repository.SwitchImageKey(path)
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").
		Return(&repository.Switch{ID: "sw1", ImagePath: &p, ImageStatus: status}, nil)
}

func (s *ModeratorSuite) object(data []byte) {
	s.s3.EXPECT().GetObject(mock.Anything, mock.Anything).
		Return(&s3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(data))}, nil)
}

func (s *ModeratorSuite) webp(path string) {
	data, err := os.ReadFile(path) //nolint:gosec // test fixture.
	s.Require().NoError(err)
	s.object(data)
}

func (s *ModeratorSuite) labels(labels ...rektypes.ModerationLabel) {
	s.rekognition.EXPECT().
		DetectModerationLabels(mock.Anything, mock.MatchedBy(func(in *rekognition.DetectModerationLabelsInput) bool {
			return in.Image.S3Object == nil &&
				bytes.HasPrefix(in.Image.Bytes, []byte{0xFF, 0xD8}) &&
				aws.ToFloat32(in.MinConfidence) == 80
		})).
		Return(&rekognition.DetectModerationLabelsOutput{ModerationLabels: labels}, nil)
}

func (s *ModeratorSuite) expectStatus(to repository.ImageStatus, reason *string) *mock.Call {
	return s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw1", repository.SwitchImageKey(testKey), repository.ImageStatusPending, to, reason).
		Return(true, nil).Call
}

func (s *ModeratorSuite) TestLabelOverThreshold_RejectedWithTheLabelWithoutCopying() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.labels(label("Hate Symbols", "", 1, 95), label("Nazi Party", "Hate Symbols", 2, 95))
	s.expectStatus(repository.ImageStatusRejected, aws.String("Hate Symbols"))

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestCalibration_RequestsEveryLabel() {
	s.synced()
	s.moderator.calibration = true
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.rekognition.EXPECT().
		DetectModerationLabels(mock.Anything, mock.MatchedBy(func(in *rekognition.DetectModerationLabelsInput) bool {
			return aws.ToFloat32(in.MinConfidence) == 0
		})).
		Return(&rekognition.DetectModerationLabelsOutput{ModerationLabels: []rektypes.ModerationLabel{
			label("Violence", "", 1, 30),
		}}, nil)
	s.expectCopied()
	s.expectStatus(repository.ImageStatusApproved, nil)
	s.expectDeleted(testUploads)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestReplacedImage_SkipsRekognition() {
	s.stored("switches/alice/sw1/image/up2", repository.ImageStatusPending)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestAlreadyDecided_SkipsRekognition() {
	s.stored(testKey, repository.ImageStatusApproved)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestItemDeleted_SkipsRekognition() {
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(nil, repository.ErrNotFound)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestNotAnImageKey_Ignored() {
	s.Require().NoError(s.handle("something/else"))
}

func (s *ModeratorSuite) TestRekognitionRefusesImage_RejectedUnprocessable() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.rekognition.EXPECT().DetectModerationLabels(mock.Anything, mock.Anything).
		Return(nil, &rektypes.InvalidImageFormatException{Message: aws.String("bad")})
	s.expectStatus(repository.ImageStatusRejected, aws.String("unprocessable"))

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestUndecodableWebP_RejectedUnprocessable() {
	s.stored(testKey, repository.ImageStatusPending)
	s.object([]byte("RIFF\x10\x00\x00\x00WEBPVP8 not really"))
	s.expectStatus(repository.ImageStatusRejected, aws.String("unprocessable"))

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestRekognitionTemporaryError_ReturnedForRetry() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.rekognition.EXPECT().DetectModerationLabels(mock.Anything, mock.Anything).
		Return(nil, &rektypes.ThrottlingException{Message: aws.String("slow down")})

	s.Require().Error(s.handle(testKey))
}

func (s *ModeratorSuite) TestRejectionStatusChangedMeanwhile_NotAnError() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.labels(label("Explicit", "", 1, 99))
	s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw1", repository.SwitchImageKey(testKey), repository.ImageStatusPending, repository.ImageStatusRejected, aws.String("Explicit")).
		Return(false, nil)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestStatusWriteError_Returned() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.labels()
	s.expectCopied()
	s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw1", repository.SwitchImageKey(testKey), repository.ImageStatusPending, repository.ImageStatusApproved, (*string)(nil)).
		Return(false, errors.New("dynamodb down"))

	s.Require().Error(s.handle(testKey))
}

func (s *ModeratorSuite) expectCopied() *mock.Call {
	return s.s3.EXPECT().
		CopyObject(mock.Anything, mock.MatchedBy(func(in *s3.CopyObjectInput) bool {
			return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == testKey &&
				aws.ToString(in.CopySource) == testUploads+"/switches%2Falice%2Fsw1%2Fimage%2Fup1" &&
				aws.ToString(in.ContentType) == "image/webp"
		})).
		Return(&s3.CopyObjectOutput{}, nil).Call
}

func (s *ModeratorSuite) expectDeleted(bucket string) *mock.Call {
	return s.s3.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return aws.ToString(in.Bucket) == bucket && aws.ToString(in.Key) == testKey
		})).
		Return(&s3.DeleteObjectOutput{}, nil).Call
}

func (s *ModeratorSuite) expectStatusNotWritten() {
	s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw1", repository.SwitchImageKey(testKey), repository.ImageStatusPending, repository.ImageStatusApproved, (*string)(nil)).
		Return(false, nil)
}

func (s *ModeratorSuite) TestApproved_CopiedThenApprovedThenDeleted() {
	s.synced()
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.labels()
	copied := s.expectCopied()
	approved := s.expectStatus(repository.ImageStatusApproved, nil).NotBefore(copied)
	s.expectDeleted(testUploads).NotBefore(approved)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestNotWebP_RejectedNotWebP() {
	var buf bytes.Buffer
	s.Require().NoError(jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10)), nil))
	s.stored(testKey, repository.ImageStatusPending)
	s.object(buf.Bytes())
	s.expectStatus(repository.ImageStatusRejected, aws.String("not_webp"))

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestOverMaxEdge_RejectedTooLarge() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/oversized.webp")
	s.expectStatus(repository.ImageStatusRejected, aws.String("too_large"))

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestOverMaxBytes_RejectedTooLarge() {
	s.stored(testKey, repository.ImageStatusPending)
	s.object(make([]byte, repository.MaxImageSizeBytes+1))
	s.expectStatus(repository.ImageStatusRejected, aws.String("too_large"))

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestCopyError_ReturnedBeforeTheStatusWrite() {
	s.stored(testKey, repository.ImageStatusPending)
	s.webp("testdata/half-transparent.webp")
	s.labels()
	s.s3.EXPECT().CopyObject(mock.Anything, mock.Anything).Return(nil, errors.New("s3 down"))

	s.Require().Error(s.handle(testKey))
}

func (s *ModeratorSuite) TestImageChangedMeanwhile_CopyDeleted() {
	pending := repository.SwitchImageKey(testKey)
	replaced := repository.SwitchImageKey("switches/alice/sw1/image/up2")
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").
		Return(&repository.Switch{ID: "sw1", ImagePath: &pending, ImageStatus: repository.ImageStatusPending}, nil).Once()
	s.webp("testdata/half-transparent.webp")
	s.labels()
	s.expectCopied()
	s.expectStatusNotWritten()
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").
		Return(&repository.Switch{ID: "sw1", ImagePath: &replaced, ImageStatus: repository.ImageStatusPending}, nil).Once()
	s.expectDeleted(testBucket)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestApprovedByADuplicateDelivery_CopyKept() {
	key := repository.SwitchImageKey(testKey)
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").
		Return(&repository.Switch{ID: "sw1", ImagePath: &key, ImageStatus: repository.ImageStatusPending}, nil).Once()
	s.webp("testdata/half-transparent.webp")
	s.labels()
	s.expectCopied()
	s.expectStatusNotWritten()
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").
		Return(&repository.Switch{ID: "sw1", ImagePath: &key, ImageStatus: repository.ImageStatusApproved}, nil).Once()
	s.expectDeleted(testUploads)

	s.Require().NoError(s.handle(testKey))
}

func (s *ModeratorSuite) TestImagesBucketEvent_Ignored() {
	s.Require().NoError(s.handleIn(testBucket, testKey))
}
