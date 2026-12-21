package s3

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/s3/mocks"
)

type PublicImageStoreSuite struct {
	suite.Suite

	mockClient *mocks.MockS3API
	store      *PublicImageStore
}

func TestPublicImageStoreSuite(t *testing.T) {
	suite.Run(t, new(PublicImageStoreSuite))
}

func (s *PublicImageStoreSuite) SetupTest() {
	s.mockClient = mocks.NewMockS3API(s.T())
	s.store = &PublicImageStore{client: s.mockClient, bucket: "images-bucket"}
}

func (s *PublicImageStoreSuite) listReturns(byPrefix map[string][]string) {
	s.mockClient.EXPECT().ListObjectsV2(mock.Anything, mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, in *s3.ListObjectsV2Input, _ ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
			s.Equal("images-bucket", *in.Bucket)
			var objects []types.Object
			for _, key := range byPrefix[*in.Prefix] {
				objects = append(objects, types.Object{Key: aws.String(key)})
			}
			return &s3.ListObjectsV2Output{Contents: objects}, nil
		})
}

func (s *PublicImageStoreSuite) TestList_ReturnsImageKeysUnderThePublicPrefix() {
	s.listReturns(map[string][]string{"public/keyboards/alice/kb1/": {
		"public/keyboards/alice/kb1/images/i1",
		"public/keyboards/alice/kb1/images/i2",
	}})

	keys, err := s.store.List(s.T().Context(), "keyboards/alice/kb1/")

	s.Require().NoError(err)
	s.Equal([]string{"keyboards/alice/kb1/images/i1", "keyboards/alice/kb1/images/i2"}, keys)
}

func (s *PublicImageStoreSuite) TestList_SDKError_Propagates() {
	s.mockClient.EXPECT().ListObjectsV2(mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("s3: access denied"))

	_, err := s.store.List(s.T().Context(), "keyboards/alice/kb1/")

	s.Require().ErrorContains(err, "s3: access denied")
}

func (s *PublicImageStoreSuite) TestPublish_CopiesWithTheSourcesContentTypeAndPublicCacheControl() {
	s.mockClient.EXPECT().
		HeadObject(mock.Anything, mock.MatchedBy(func(in *s3.HeadObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "switches/alice/sw1/image/up1"
		})).
		Return(&s3.HeadObjectOutput{ContentType: aws.String("image/webp")}, nil)
	s.mockClient.EXPECT().
		CopyObject(mock.Anything, mock.MatchedBy(func(in *s3.CopyObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "public/switches/alice/sw1/image/up1" &&
				*in.CopySource == "images-bucket/switches/alice/sw1/image/up1" &&
				in.MetadataDirective == types.MetadataDirectiveReplace &&
				*in.ContentType == "image/webp" && *in.CacheControl == "public, max-age=14400"
		})).
		Return(&s3.CopyObjectOutput{}, nil)

	s.Require().NoError(s.store.Publish(s.T().Context(), "switches/alice/sw1/image/up1"))
}

func (s *PublicImageStoreSuite) TestPublish_HeadError_Propagates() {
	s.mockClient.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(nil, errors.New("s3: not found"))

	err := s.store.Publish(s.T().Context(), "switches/alice/sw1/image/up1")

	s.Require().ErrorContains(err, "s3: not found")
}

func (s *PublicImageStoreSuite) TestPublish_MissingFile_ReturnsErrNotFound() {
	s.mockClient.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(nil, &types.NotFound{})

	err := s.store.Publish(s.T().Context(), "switches/alice/sw1/image/up1")

	s.Require().ErrorIs(err, repository.ErrNotFound)
}

func (s *PublicImageStoreSuite) TestPublish_CopyError_Propagates() {
	s.mockClient.EXPECT().HeadObject(mock.Anything, mock.Anything).Return(&s3.HeadObjectOutput{ContentType: aws.String("image/webp")}, nil)
	s.mockClient.EXPECT().CopyObject(mock.Anything, mock.Anything).Return(nil, errors.New("s3: access denied"))

	err := s.store.Publish(s.T().Context(), "switches/alice/sw1/image/up1")

	s.Require().ErrorContains(err, "s3: access denied")
}

func (s *PublicImageStoreSuite) TestUnpublish_DeletesThePublicCopyOnly() {
	s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "public/switches/alice/sw1/image/up1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil)

	s.Require().NoError(s.store.Unpublish(s.T().Context(), "switches/alice/sw1/image/up1"))
}

func (s *PublicImageStoreSuite) TestUnpublish_SDKError_Propagates() {
	s.mockClient.EXPECT().DeleteObject(mock.Anything, mock.Anything).Return(nil, errors.New("s3: access denied"))

	err := s.store.Unpublish(s.T().Context(), "switches/alice/sw1/image/up1")

	s.Require().ErrorContains(err, "s3: access denied")
}

func (s *PublicImageStoreSuite) TestEachImage_SkipsPublicCopies() {
	s.listReturns(map[string][]string{"": {
		"keyboards/alice/kb1/images/i1",
		"public/keyboards/alice/kb1/images/i1",
		"switches/alice/sw1/image/up1",
	}})

	var keys []string
	err := s.store.EachImage(s.T().Context(), func(key string) error {
		keys = append(keys, key)
		return nil
	})

	s.Require().NoError(err)
	s.Equal([]string{"keyboards/alice/kb1/images/i1", "switches/alice/sw1/image/up1"}, keys)
}

func (s *PublicImageStoreSuite) TestEachImage_StopsAtTheFirstCallbackError() {
	s.listReturns(map[string][]string{"": {"keyboards/alice/kb1/images/i1", "switches/alice/sw1/image/up1"}})

	calls := 0
	err := s.store.EachImage(s.T().Context(), func(string) error {
		calls++
		return errors.New("stop")
	})

	s.Require().ErrorContains(err, "stop")
	s.Equal(1, calls)
}
