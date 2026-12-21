package moderation

import (
	"encoding/json"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/imagekey"
	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	ipmocks "github.com/roguekeyboards/mykeebs-api/internal/imagepublish/mocks"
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
	syncer    *ipmocks.MockSyncer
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
	s.syncer = ipmocks.NewMockSyncer(s.T())
	reviews := &ReviewLog{logs: s.logs, logGroup: testLogGroup, now: time.Now}
	s.overrides = &Overrides{s3: s.s3, images: &Images{Switches: s.switches}, reviews: reviews, publisher: s.syncer, buckets: Buckets{Images: testBucket, Uploads: testUploads}, cdn: s.cdn, now: time.Now}
}

func (s *OverridesSuite) synced() {
	s.syncer.EXPECT().Sync(mock.Anything, imagepublish.Item{Entity: imagekey.Switch, OwnerID: "alice", ID: "sw1"}).Return(nil)
}

func (s *OverridesSuite) invalidated() {
	s.cdn.EXPECT().Invalidate(mock.Anything, []string{"/" + testKey, "/public/" + testKey}).Return(nil)
}

func (s *OverridesSuite) unpublished(key string) *mock.Call {
	return s.s3.EXPECT().DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == "public/"+key
	})).Return(&s3.DeleteObjectOutput{}, nil).Call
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
	s.headKey(bucket, testKey, out, err)
}

func (s *OverridesSuite) headKey(bucket, key string, out *s3.HeadObjectOutput, err error) {
	s.s3.EXPECT().HeadObject(mock.Anything, mock.MatchedBy(func(in *s3.HeadObjectInput) bool {
		return aws.ToString(in.Bucket) == bucket && aws.ToString(in.Key) == key
	})).Return(out, err)
}

func (s *OverridesSuite) movedToUploads(key string) *mock.Call {
	copied := s.s3.EXPECT().CopyObject(mock.Anything, mock.MatchedBy(func(in *s3.CopyObjectInput) bool {
		return aws.ToString(in.Bucket) == testUploads && aws.ToString(in.Key) == key &&
			aws.ToString(in.CopySource) == testBucket+"/"+url.PathEscape(key)
	})).Return(&s3.CopyObjectOutput{}, nil).Call
	return s.s3.EXPECT().DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == key
	})).Return(&s3.DeleteObjectOutput{}, nil).NotBefore(copied)
}

func (s *OverridesSuite) copiedUpload() *mock.Call {
	return s.s3.EXPECT().CopyObject(mock.Anything, mock.MatchedBy(func(in *s3.CopyObjectInput) bool {
		return aws.ToString(in.Bucket) == testBucket && aws.ToString(in.Key) == testKey &&
			aws.ToString(in.CopySource) == testUploads+"/switches%2Falice%2Fsw1%2Fimage%2Fup1"
	})).Return(&s3.CopyObjectOutput{}, nil).Call
}

func (s *OverridesSuite) deletedUpload() *mock.Call {
	return s.s3.EXPECT().DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
		return aws.ToString(in.Bucket) == testUploads && aws.ToString(in.Key) == testKey
	})).Return(&s3.DeleteObjectOutput{}, nil).Call
}

func (s *OverridesSuite) TestApprove_AlreadyApproved() {
	s.synced()
	s.stored(testKey, repository.ImageStatusApproved)
	s.head(testUploads, nil, &s3types.NotFound{})
	s.recorded(ActionApproved, "")

	already, restored, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
	s.True(already)
	s.False(restored)
}

func (s *OverridesSuite) TestApprove_SyncError_ReportedAfterRecording() {
	s.stored(testKey, repository.ImageStatusApproved)
	s.head(testUploads, nil, &s3types.NotFound{})
	s.recorded(ActionApproved, "")
	s.syncer.EXPECT().Sync(mock.Anything, mock.Anything).Return(errors.New("s3: access denied"))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "s3: access denied")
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
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, &s3.HeadObjectOutput{}, nil)
	s.copiedUpload()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, false)
	s.stored("switches/alice/sw1/image/up2", repository.ImageStatusPending)

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrNotCurrent)
}

func (s *OverridesSuite) TestApprove_FileDeleted() {
	s.stored(testKey, repository.ImageStatusRejected)
	s.s3.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(nil, &s3types.NotFound{})

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorIs(err, ErrImageGone)
}

func (s *OverridesSuite) TestApprove_Upload_CopiedThenApprovedThenDeleted() {
	s.synced()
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
	s.synced()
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

func (s *OverridesSuite) TestApprove_Upload_ExpiresLater() {
	s.synced()
	s.overrides.now = func() time.Time { return time.Date(2026, 10, 13, 12, 0, 0, 0, time.UTC) }
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, &s3.HeadObjectOutput{
		Expiration: aws.String(`expiry-date="Wed, 14 Oct 2026 00:00:00 GMT", rule-id="expire-uploads"`),
	}, nil)
	s.copiedUpload()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, true)
	s.deletedUpload()
	s.recorded(ActionApproved, "")

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().NoError(err)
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
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testUploads, &s3.HeadObjectOutput{}, nil)
	s.copiedUpload()
	s.setStatus(repository.ImageStatusRejected, repository.ImageStatusApproved, nil, true)
	s.deletedUpload()
	s.logs.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(&cloudwatchlogs.CreateLogStreamOutput{}, nil)
	s.logs.EXPECT().PutLogEvents(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	_, _, err := s.overrides.Approve(s.T().Context(), testKey)
	s.Require().ErrorContains(err, "recording the review")
}

func (s *OverridesSuite) TestReject_Approved_MovedThenUnpublishedThenRecordedThenInvalidated() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.head(testBucket, &s3.HeadObjectOutput{}, nil)
	moved := s.movedToUploads(testKey)
	unpublished := s.unpublished(testKey).NotBefore(moved)
	s.logs.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(&cloudwatchlogs.CreateLogStreamOutput{}, nil)
	recorded := s.logs.EXPECT().PutLogEvents(mock.Anything, mock.Anything).
		Return(&cloudwatchlogs.PutLogEventsOutput{}, nil).NotBefore(unpublished)
	s.cdn.EXPECT().Invalidate(mock.Anything, []string{"/" + testKey, "/public/" + testKey}).Return(nil).NotBefore(recorded)

	already, gone, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.False(already)
	s.False(gone)
}

func (s *OverridesSuite) TestReject_AlreadyRejected() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, false)
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testBucket, nil, &s3types.NotFound{})
	s.head(testUploads, &s3.HeadObjectOutput{}, nil)
	s.unpublished(testKey)
	s.invalidated()

	already, gone, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.True(already)
	s.False(gone)
}

func (s *OverridesSuite) TestReject_InterruptedTakedown() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, false)
	s.stored(testKey, repository.ImageStatusRejected)
	s.head(testBucket, &s3.HeadObjectOutput{}, nil)
	s.movedToUploads(testKey)
	s.unpublished(testKey)
	s.recorded(ActionRejected, "manual")
	s.invalidated()

	already, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.False(already)
}

func (s *OverridesSuite) TestReject_Pending() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, false)
	s.stored(testKey, repository.ImageStatusPending)

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "is pending, not approved")
}

func (s *OverridesSuite) TestReject_CopyFails_NotDeleted() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.head(testBucket, &s3.HeadObjectOutput{}, nil)
	s.s3.EXPECT().CopyObject(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "boom")
}

func (s *OverridesSuite) TestReject_FileGone() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.head(testBucket, nil, &s3types.NotFound{})
	s.head(testUploads, nil, &s3types.NotFound{})
	s.unpublished(testKey)
	s.recorded(ActionRejected, "manual")
	s.invalidated()

	_, gone, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().NoError(err)
	s.True(gone)
}

func (s *OverridesSuite) TestReject_InvalidationFails_RecordsThenErrors() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.head(testBucket, &s3.HeadObjectOutput{}, nil)
	s.movedToUploads(testKey)
	s.unpublished(testKey)
	s.recorded(ActionRejected, "manual")
	s.cdn.EXPECT().Invalidate(mock.Anything, mock.Anything).Return(errors.New("cloudfront: throttled"))

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "cloudfront: throttled")
}

func (s *OverridesSuite) TestReject_UnpublishFails_NotRecorded() {
	reason := "manual"
	s.setStatus(repository.ImageStatusApproved, repository.ImageStatusRejected, &reason, true)
	s.head(testBucket, &s3.HeadObjectOutput{}, nil)
	s.movedToUploads(testKey)
	s.s3.EXPECT().DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
		return aws.ToString(in.Key) == "public/"+testKey
	})).Return(nil, errors.New("s3 down"))

	_, _, err := s.overrides.Reject(s.T().Context(), testKey, reason)
	s.Require().ErrorContains(err, "s3 down")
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
	s.head(testBucket, &s3.HeadObjectOutput{ETag: aws.String(etag)}, nil)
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
	s.headKey(testBucket, copyKey, &s3.HeadObjectOutput{}, nil)
	s.movedToUploads(copyKey)
	s.unpublished(copyKey)
	s.logs.EXPECT().CreateLogStream(mock.Anything, mock.Anything).Return(&cloudwatchlogs.CreateLogStreamOutput{}, nil)
	s.logs.EXPECT().PutLogEvents(mock.Anything, mock.MatchedBy(func(in *cloudwatchlogs.PutLogEventsInput) bool {
		var r Review
		s.Require().NoError(json.Unmarshal([]byte(aws.ToString(in.LogEvents[0].Message)), &r))
		return r.Key == copyKey && r.Action == ActionRejected && r.Reason == reason
	})).Return(&cloudwatchlogs.PutLogEventsOutput{}, nil)
	s.cdn.EXPECT().Invalidate(mock.Anything, []string{"/" + copyKey, "/public/" + copyKey}).Return(nil)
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

func (s *OverridesSuite) TestRejectCopies_OriginalAlreadyTakenDown_ETagReadFromUploads() {
	s.head(testBucket, nil, &s3types.NotFound{})
	s.head(testUploads, &s3.HeadObjectOutput{ETag: aws.String(`"abc"`)}, nil)
	s.listed(object(copyKey, `"abc"`))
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
