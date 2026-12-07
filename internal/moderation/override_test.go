package moderation

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/moderation/mocks"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	repomocks "github.com/roguekeyboards/mykeebs-api/internal/repository/mocks"
)

type OverridesSuite struct {
	suite.Suite
	logs      *mocks.MockLogsAPI
	s3        *mocks.MockS3API
	switches  *repomocks.MockSwitchRepository
	cdn       *mocks.MockInvalidator
	overrides *Overrides
}

func TestOverridesSuite(t *testing.T) {
	suite.Run(t, new(OverridesSuite))
}

func (s *OverridesSuite) SetupTest() {
	s.s3 = mocks.NewMockS3API(s.T())
	s.switches = repomocks.NewMockSwitchRepository(s.T())
	s.logs = mocks.NewMockLogsAPI(s.T())
	s.cdn = mocks.NewMockInvalidator(s.T())
	reviews := &ReviewLog{logs: s.logs, logGroup: testLogGroup, now: time.Now}
	s.overrides = &Overrides{s3: s.s3, images: &Images{Switches: s.switches}, reviews: reviews, buckets: Buckets{Images: testBucket, Uploads: testUploads}, cdn: s.cdn, now: time.Now}
}

func (s *OverridesSuite) invalidated() {
	s.cdn.EXPECT().Invalidate(mock.Anything, []string{"/" + testKey}).Return(nil)
}

func (s *OverridesSuite) recorded(action, reason string) {
	s.logs.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(&cloudwatchlogs.CreateLogStreamOutput{}, nil)
	s.logs.EXPECT().PutLogEvents(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.PutLogEventsInput) bool {
		var r Review
		s.Require().NoError(json.Unmarshal([]byte(aws.ToString(in.LogEvents[0].Message)), &r))
		return r.Key == testKey && r.Action == action && r.Reason == reason && r.Msg == reviewMsg
	})).Return(&cloudwatchlogs.PutLogEventsOutput{}, nil)
}

func (s *OverridesSuite) setStatus(from, to repository.ImageStatus, reason *string, ok bool) {
	s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw1", repository.SwitchImageKey(testKey), from, to, reason).
		Return(ok, nil)
}

func (s *OverridesSuite) stored(path string, status repository.ImageStatus) {
	p := repository.SwitchImageKey(path)
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").
		Return(&repository.Switch{ID: "sw1", ImagePath: &p, ImageStatus: status}, nil).Once()
}

func (s *OverridesSuite) head(bucket string, out *s3.HeadObjectOutput, err error) {
	s.s3.EXPECT().HeadObject(mock.Anything, mock.MatchedBy(func(in *s3.HeadObjectInput) bool {
		return aws.ToString(in.Bucket) == bucket && aws.ToString(in.Key) == testKey
	})).Return(out, err)
}

func (s *OverridesSuite) inImagesBucket() {
	s.head(testUploads, nil, &s3types.NotFound{})
	s.head(testBucket, &s3.HeadObjectOutput{}, nil)
}

func (s *OverridesSuite) copiedUpload() *mock.Call {
	return s.s3.EXPECT().CopyObject(mock.Anything, mock.MatchedBy(func(in *s3.CopyObjectInput) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == testKey &&
			aws.ToString(in.CopySource) == testUploads+"/switches%2Falice%2Fsw1%2Fimage%2Fup1" &&
			in.Metadata[ingestedKey] == "true"
	})).Return(&s3.CopyObjectOutput{}, nil).Call
}

func (s *OverridesSuite) deletedUpload() *mock.Call {
	return s.s3.EXPECT().DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
		return aws.ToString(in.Bucket) == testUploads && aws.ToString(in.Key) == testKey
	})).Return(&s3.DeleteObjectOutput{}, nil).Call
}

func (s *OverridesSuite) tags(tags ...s3types.Tag) {
	s.s3.EXPECT().GetObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.GetObjectTaggingInput) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == testKey
	})).Return(&s3.GetObjectTaggingOutput{TagSet: tags}, nil)
}

func tag(k, v string) s3types.Tag {
	return s3types.Tag{Key: aws.String(k), Value: aws.String(v)}
}

func (s *OverridesSuite) tagged() {
	s.s3.EXPECT().PutObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectTaggingInput) bool {
		tags := in.Tagging.TagSet
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == testKey && len(tags) == 1 &&
			aws.ToString(tags[0].Key) == "moderation" && aws.ToString(tags[0].Value) == "rejected"
	})).Return(&s3.PutObjectTaggingOutput{}, nil)
}

func (s *OverridesSuite) untagged() {
	s.tags(tag("moderation", "rejected"))
	s.s3.EXPECT().DeleteObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectTaggingInput) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == testKey
	})).Return(&s3.DeleteObjectTaggingOutput{}, nil)
}

func (s *OverridesSuite) TestApprove_Rejected() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusRejected)
	s.untagged()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, true)
	s.recorded(ActionApproved, "")

	already, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.False(already)
	s.True(restored)
}

func (s *OverridesSuite) TestApprove_AlreadyApproved() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusApproved)
	s.tags()
	s.recorded(ActionApproved, "")

	already, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.True(already)
	s.False(restored)
}

func (s *OverridesSuite) TestApprove_AlreadyApprovedStillTagged() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusApproved)
	s.untagged()
	s.recorded(ActionApproved, "")

	already, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.True(already)
	s.True(restored)
}

func (s *OverridesSuite) TestApprove_Pending() {
	s.stored(testKey, repository.ImageStatusPending)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "is pending, not rejected")
}

func (s *OverridesSuite) TestApprove_Replaced() {
	s.stored("switches/alice/sw1/image/up2", repository.ImageStatusRejected)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrNotCurrent)
}

func (s *OverridesSuite) TestApprove_ChangedDuringUpdate() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusRejected)
	s.untagged()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, false)
	s.stored("switches/alice/sw1/image/up2", repository.ImageStatusPending)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrNotCurrent)
}

func (s *OverridesSuite) TestApprove_UntagFails() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusRejected)
	s.tags(tag("moderation", "rejected"))
	s.s3.EXPECT().DeleteObjectTagging(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "boom")
}

func (s *OverridesSuite) TestApprove_KeepsOtherTags() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusRejected)
	s.tags(tag("team", "mykeebs-api"), tag("moderation", "rejected"))
	s.s3.EXPECT().PutObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectTaggingInput) bool {
		tags := in.Tagging.TagSet
		return aws.ToString(in.Key) == testKey && len(tags) == 1 && aws.ToString(tags[0].Key) == "team"
	})).Return(&s3.PutObjectTaggingOutput{}, nil)
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, true)
	s.recorded(ActionApproved, "")

	_, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.True(restored)
}

func (s *OverridesSuite) TestApprove_FileDeleted() {
	s.stored(testKey, repository.ImageStatusRejected)
	s.s3.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(nil, &s3types.NotFound{})

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrImageGone)
}

func (s *OverridesSuite) TestApprove_TaggedFilePastExpiry() {
	s.overrides.now = func() time.Time { return time.Date(2026, 10, 13, 12, 0, 0, 0, time.UTC) }
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, nil, &s3types.NotFound{})
	s.head(testBucket, &s3.HeadObjectOutput{
		Expiration: aws.String(`expiry-date="Tue, 13 Oct 2026 00:00:00 GMT", rule-id="expire-rejected-images"`),
	}, nil)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrImageGone)
}

func (s *OverridesSuite) TestApprove_TaggedFileExpiresLater() {
	s.overrides.now = func() time.Time { return time.Date(2026, 10, 13, 12, 0, 0, 0, time.UTC) }
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, nil, &s3types.NotFound{})
	s.head(testBucket, &s3.HeadObjectOutput{
		Expiration: aws.String(`expiry-date="Wed, 14 Oct 2026 00:00:00 GMT", rule-id="expire-rejected-images"`),
	}, nil)
	s.untagged()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, true)
	s.recorded(ActionApproved, "")

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
}

func (s *OverridesSuite) TestApprove_Upload_CopiedThenApprovedThenDeleted() {
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, &s3.HeadObjectOutput{}, nil)
	copied := s.copiedUpload()
	approved := s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw1", repository.SwitchImageKey(testKey), repository.ImageStatusRejected, repository.ImageStatusApproved, (*string)(nil)).
		Return(true, nil).NotBefore(copied)
	s.deletedUpload().NotBefore(approved)
	s.recorded(ActionApproved, "")

	already, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.False(already)
	s.True(restored)
}

func (s *OverridesSuite) TestApprove_Upload_AlreadyApproved_DeletedWithoutCopying() {
	s.stored(testKey, repository.ImageStatusApproved)
	s.head(testUploads, &s3.HeadObjectOutput{}, nil)
	s.deletedUpload()
	s.recorded(ActionApproved, "")

	already, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.True(already)
	s.False(restored)
}

func (s *OverridesSuite) TestApprove_Upload_CopyFails_StatusNotWritten() {
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, &s3.HeadObjectOutput{}, nil)
	s.s3.EXPECT().CopyObject(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "boom")
}

func (s *OverridesSuite) TestApprove_Upload_PastExpiry() {
	s.overrides.now = func() time.Time { return time.Date(2026, 10, 13, 12, 0, 0, 0, time.UTC) }
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, &s3.HeadObjectOutput{
		Expiration: aws.String(`expiry-date="Tue, 13 Oct 2026 00:00:00 GMT", rule-id="expire-uploads"`),
	}, nil)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrImageGone)
}

func (s *OverridesSuite) TestApprove_Upload_HeadFails() {
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, nil, errors.New("boom"))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "boom")
}

func (s *OverridesSuite) TestApprove_NoItemNoFile() {
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw1").Return(nil, repository.ErrNotFound)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrNotCurrent)
}

func (s *OverridesSuite) TestApprove_FileDeletedMidRun() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusRejected)
	s.s3.EXPECT().GetObjectTagging(mock.Anything, mock.Anything).
		Return(nil, fmt.Errorf("operation error S3: GetObjectTagging: %w", &smithy.GenericAPIError{Code: "NoSuchKey"}))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrImageGone)
}

func (s *OverridesSuite) TestApprove_UnknownKey() {
	_, _, err := s.overrides.Approve(s.T().Context(), "other/thing")
	s.Require().ErrorIs(err, imagekey.ErrUnknownKey)
}

func (s *OverridesSuite) TestUphold() {
	s.stored(testKey, repository.ImageStatusRejected)
	s.recorded(ActionUpheld, "")

	s.Require().NoError(s.overrides.Uphold(s.T().Context(), testKey))
}

func (s *OverridesSuite) TestUphold_NotRejected() {
	s.stored(testKey, repository.ImageStatusApproved)

	s.Require().ErrorContains(s.overrides.Uphold(s.T().Context(), testKey), "is approved, not rejected")
}

func (s *OverridesSuite) TestUphold_NotCurrent() {
	s.stored("switches/alice/sw1/image/up2", repository.ImageStatusRejected)

	s.Require().ErrorIs(s.overrides.Uphold(s.T().Context(), testKey), ErrNotCurrent)
}

func (s *OverridesSuite) TestApprove_RecordFails() {
	s.inImagesBucket()
	s.stored(testKey, repository.ImageStatusRejected)
	s.untagged()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, true)
	s.logs.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(&cloudwatchlogs.CreateLogStreamOutput{}, nil)
	s.logs.EXPECT().PutLogEvents(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "recording the review")
}

func (s *OverridesSuite) TestReject_Approved() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.tags()
	s.tagged()
	s.invalidated()
	s.recorded(ActionRejected, "manual")

	already, gone, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.False(already)
	s.False(gone)
}

func (s *OverridesSuite) TestReject_AlreadyRejected() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, false)
	s.stored(testKey, repository.ImageStatusRejected)
	s.tags(tag("moderation", "rejected"))
	s.invalidated()

	already, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.True(already)
}

func (s *OverridesSuite) TestReject_InterruptedTakedown() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, false)
	s.stored(testKey, repository.ImageStatusRejected)
	s.tags()
	s.tagged()
	s.invalidated()
	s.recorded(ActionRejected, "manual")

	already, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.False(already)
}

func (s *OverridesSuite) TestReject_KeepsOtherTags() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.tags(tag("team", "mykeebs-api"))
	s.s3.EXPECT().PutObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectTaggingInput) bool {
		tags := in.Tagging.TagSet
		return len(tags) == 2 && aws.ToString(tags[0].Key) == "team" &&
			aws.ToString(tags[1].Key) == "moderation" && aws.ToString(tags[1].Value) == "rejected"
	})).Return(&s3.PutObjectTaggingOutput{}, nil)
	s.invalidated()
	s.recorded(ActionRejected, "manual")

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
}

func (s *OverridesSuite) TestReject_Pending() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, false)
	s.stored(testKey, repository.ImageStatusPending)

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "is pending, not approved")
}

func (s *OverridesSuite) TestReject_TagFails() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.tags()
	s.s3.EXPECT().PutObjectTagging(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "boom")
}

func (s *OverridesSuite) TestReject_FileGone() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.s3.EXPECT().GetObjectTagging(mock.Anything, mock.Anything).
		Return(nil, fmt.Errorf("operation error S3: GetObjectTagging: %w", &smithy.GenericAPIError{Code: "NoSuchKey"}))
	s.recorded(ActionRejected, "manual")
	s.invalidated()

	_, gone, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.True(gone)
}

func (s *OverridesSuite) TestReject_InvalidationFails_RecordsThenErrors() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.tags()
	s.tagged()
	s.recorded(ActionRejected, "manual")
	s.cdn.EXPECT().Invalidate(mock.Anything, mock.Anything).Return(errors.New("cloudfront: throttled"))

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "cloudfront: throttled")
}

func (s *OverridesSuite) TestReject_BlankReason() {
	_, _, err := s.overrides.Reject(s.T().Context(), testKey, " ")
	s.Require().ErrorContains(err, "can't be blank")
}

func (s *OverridesSuite) TestReject_WriteFails() {
	reason := "manual"
	s.switches.EXPECT().SetImageStatus(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(false, errors.New("boom"))

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "boom")
}

const copyKey = "switches/alice/sw2/image/up9"

func (s *OverridesSuite) listed(objs ...s3types.Object) {
	s.s3.EXPECT().ListObjectsV2(mock.Anything, mock.MatchedBy(func(in *s3.ListObjectsV2Input) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Prefix) == "switches/alice/"
	}), mock.Anything).Return(&s3.ListObjectsV2Output{Contents: objs}, nil)
}

func object(key, etag string) s3types.Object {
	return s3types.Object{Key: aws.String(key), ETag: aws.String(etag)}
}

func (s *OverridesSuite) withETag(etag string) {
	s.s3.EXPECT().HeadObject(mock.Anything, mock.MatchedBy(func(in *s3.HeadObjectInput) bool {
		return aws.ToString(in.Key) == testKey
	})).Return(&s3.HeadObjectOutput{ETag: aws.String(etag)}, nil)
}

func (s *OverridesSuite) storedCopy(status repository.ImageStatus) {
	p := repository.SwitchImageKey(copyKey)
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw2").
		Return(&repository.Switch{ID: "sw2", ImagePath: &p, ImageStatus: status}, nil).Once()
}

func (s *OverridesSuite) copyTakenDown(reason string) {
	s.switches.EXPECT().
		SetImageStatus(mock.Anything, "alice", "sw2", repository.SwitchImageKey(copyKey), repository.ImageStatusApproved, repository.ImageStatusRejected, &reason).
		Return(true, nil)
	s.s3.EXPECT().GetObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.GetObjectTaggingInput) bool {
		return aws.ToString(in.Key) == copyKey
	})).Return(&s3.GetObjectTaggingOutput{}, nil)
	s.s3.EXPECT().PutObjectTagging(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectTaggingInput) bool {
		return aws.ToString(in.Key) == copyKey
	})).Return(&s3.PutObjectTaggingOutput{}, nil)
	s.logs.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(&cloudwatchlogs.CreateLogStreamOutput{}, nil)
	s.logs.EXPECT().PutLogEvents(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.PutLogEventsInput) bool {
		var r Review
		s.Require().NoError(json.Unmarshal([]byte(aws.ToString(in.LogEvents[0].Message)), &r))
		return r.Key == copyKey && r.Action == ActionRejected && r.Reason == reason
	})).Return(&cloudwatchlogs.PutLogEventsOutput{}, nil)
	s.cdn.EXPECT().Invalidate(mock.Anything, []string{"/" + copyKey}).Return(nil)
}

func (s *OverridesSuite) TestRejectCopies_TakesDownApprovedCopies() {
	s.withETag(`"abc"`)
	s.listed(object(testKey, `"abc"`), object(copyKey, `"abc"`), object("switches/alice/sw3/image/up3", `"other"`))
	s.storedCopy(repository.ImageStatusApproved)
	s.copyTakenDown("spam")

	copies, err := s.overrides.RejectCopies(s.T().Context(), testKey, "spam")

	s.Require().NoError(err)
	s.Equal([]string{copyKey}, copies)
}

func (s *OverridesSuite) TestRejectCopies_SkipsCopiesNotApproved() {
	for _, status := range []repository.ImageStatus{repository.ImageStatusRejected, repository.ImageStatusPending} {
		s.Run(string(status), func() {
			s.SetupTest()
			s.withETag(`"abc"`)
			s.listed(object(copyKey, `"abc"`))
			s.storedCopy(status)

			copies, err := s.overrides.RejectCopies(s.T().Context(), testKey, "spam")

			s.Require().NoError(err)
			s.Empty(copies)
		})
	}
}

func (s *OverridesSuite) TestRejectCopies_SkipsACopyNoSwitchHolds() {
	s.withETag(`"abc"`)
	s.listed(object(copyKey, `"abc"`))
	s.switches.EXPECT().Get(mock.Anything, "alice", "sw2").Return(nil, repository.ErrNotFound)

	copies, err := s.overrides.RejectCopies(s.T().Context(), testKey, "spam")

	s.Require().NoError(err)
	s.Empty(copies)
}

func (s *OverridesSuite) TestRejectCopies_FileGone_DoesNothing() {
	s.s3.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(nil, &s3types.NotFound{})

	copies, err := s.overrides.RejectCopies(s.T().Context(), testKey, "spam")

	s.Require().NoError(err)
	s.Empty(copies)
}

func (s *OverridesSuite) TestRejectCopies_NotASwitchImage_DoesNothing() {
	copies, err := s.overrides.RejectCopies(s.T().Context(), "keyboards/alice/kb1/images/img1", "spam")

	s.Require().NoError(err)
	s.Empty(copies)
}
