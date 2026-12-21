package s3

import (
	"errors"
	"testing"

	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/repository/s3/mocks"
)

type ProfileImageStoreSuite struct {
	suite.Suite

	mockClient  *mocks.MockS3API
	mockPresign *mocks.MockS3PresignAPI
	mockSigner  *mocks.MockGetSigner
	store       *ProfileImageStore
}

func TestProfileImageStoreSuite(t *testing.T) {
	suite.Run(t, new(ProfileImageStoreSuite))
}

func (s *ProfileImageStoreSuite) SetupTest() {
	s.mockClient = mocks.NewMockS3API(s.T())
	s.mockPresign = mocks.NewMockS3PresignAPI(s.T())
	s.mockSigner = mocks.NewMockGetSigner(s.T())
	s.store = &ProfileImageStore{
		client:  s.mockClient,
		presign: s.mockPresign,
		buckets: Buckets{Images: "images-bucket", Uploads: "uploads-bucket"},
		get:     s.mockSigner,
	}
}

func (s *ProfileImageStoreSuite) TestGetURL_ReturnsSignerURL() {
	s.mockSigner.EXPECT().URL("profiles/user-alice/avatar/up1", false).Return("https://images.example.com/signed", nil)

	url, err := s.store.GetURL(s.T().Context(), "profiles/user-alice/avatar/up1", false)

	s.Require().NoError(err)
	s.Equal("https://images.example.com/signed", url)
}

func (s *ProfileImageStoreSuite) TestGetURL_SignerError_Propagates() {
	s.mockSigner.EXPECT().URL(mock.Anything, false).Return("", errors.New("crypto/rsa: verification error"))

	url, err := s.store.GetURL(s.T().Context(), "profiles/user-alice/avatar/up1", false)

	s.Require().ErrorContains(err, "crypto/rsa: verification error")
	s.Empty(url)
}

func (s *ProfileImageStoreSuite) TestPresignPut_Succeeds() {
	s.mockPresign.EXPECT().
		PresignPutObject(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectInput) bool {
			return *in.Bucket == "uploads-bucket" &&
				*in.Key == "profiles/user-alice/avatar/up1" &&
				*in.ContentType == "image/png" &&
				*in.ContentLength == 1234 && *in.IfNoneMatch == "*"
		})).
		Return(&v4.PresignedHTTPRequest{URL: "https://example.com/presigned-put"}, nil)

	url, err := s.store.PresignPut(s.T().Context(), "profiles/user-alice/avatar/up1", "image/png", 1234)

	s.Require().NoError(err)
	s.Equal("https://example.com/presigned-put", url)
}

func (s *ProfileImageStoreSuite) TestDelete_Succeeds() {
	deletedUpload := s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "uploads-bucket" && *in.Key == "profiles/user-alice/avatar/up1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil).Call
	deletedImage := s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "profiles/user-alice/avatar/up1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil).NotBefore(deletedUpload)
	s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "public/profiles/user-alice/avatar/up1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil).NotBefore(deletedImage)

	s.Require().NoError(s.store.Delete(s.T().Context(), "profiles/user-alice/avatar/up1"))
}

func (s *ProfileImageStoreSuite) TestDelete_SDKError_Propagates() {
	s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.Anything).
		Return(nil, errors.New("s3: boom"))

	s.Require().ErrorContains(s.store.Delete(s.T().Context(), "profiles/user-alice/avatar/up1"), "s3: boom")
}
