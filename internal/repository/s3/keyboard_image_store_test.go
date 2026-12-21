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

type KeyboardImageStoreSuite struct {
	suite.Suite

	mockClient  *mocks.MockS3API
	mockPresign *mocks.MockS3PresignAPI
	mockSigner  *mocks.MockGetSigner
	store       *KeyboardImageStore
}

func TestKeyboardImageStoreSuite(t *testing.T) {
	suite.Run(t, new(KeyboardImageStoreSuite))
}

func (s *KeyboardImageStoreSuite) SetupTest() {
	s.mockClient = mocks.NewMockS3API(s.T())
	s.mockPresign = mocks.NewMockS3PresignAPI(s.T())
	s.mockSigner = mocks.NewMockGetSigner(s.T())
	s.store = &KeyboardImageStore{
		client:  s.mockClient,
		presign: s.mockPresign,
		buckets: Buckets{Images: "images-bucket", Uploads: "uploads-bucket"},
		get:     s.mockSigner,
	}
}

func (s *KeyboardImageStoreSuite) TestGetURL_ReturnsSignerURL() {
	s.mockSigner.EXPECT().URL("keyboards/alice/kb1/images/img1", false).Return("https://images.example.com/signed", nil)

	url, err := s.store.GetURL(s.T().Context(), "keyboards/alice/kb1/images/img1", false)

	s.Require().NoError(err)
	s.Equal("https://images.example.com/signed", url)
}

func (s *KeyboardImageStoreSuite) TestGetURL_SignerError_Propagates() {
	s.mockSigner.EXPECT().URL(mock.Anything, false).Return("", errors.New("crypto/rsa: verification error"))

	url, err := s.store.GetURL(s.T().Context(), "keyboards/alice/kb1/images/img1", false)

	s.Require().ErrorContains(err, "crypto/rsa: verification error")
	s.Empty(url)
}

func (s *KeyboardImageStoreSuite) TestPresignPut_Succeeds() {
	s.mockPresign.EXPECT().
		PresignPutObject(mock.Anything, mock.MatchedBy(func(in *s3.PutObjectInput) bool {
			return *in.Bucket == "uploads-bucket" && *in.Key == "keyboards/alice/kb1/images/img1" && *in.ContentType == "image/png" &&
				*in.ContentLength == 1234 && *in.IfNoneMatch == "*"
		})).
		Return(&v4.PresignedHTTPRequest{URL: "https://example.com/presigned-put"}, nil)

	url, err := s.store.PresignPut(s.T().Context(), "keyboards/alice/kb1/images/img1", "image/png", 1234)

	s.Require().NoError(err)
	s.Equal("https://example.com/presigned-put", url)
}

func (s *KeyboardImageStoreSuite) TestPresignPut_SDKError_Propagates() {
	s.mockPresign.EXPECT().
		PresignPutObject(mock.Anything, mock.Anything).
		Return(nil, errors.New("s3: access denied"))

	url, err := s.store.PresignPut(s.T().Context(), "keyboards/alice/kb1/images/img1", "image/png", 1234)

	s.Require().ErrorContains(err, "s3: access denied")
	s.Empty(url)
}

func (s *KeyboardImageStoreSuite) TestDelete_Succeeds() {
	deletedUpload := s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "uploads-bucket" && *in.Key == "keyboards/alice/kb1/images/img1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil).Call
	deletedImage := s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "keyboards/alice/kb1/images/img1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil).NotBefore(deletedUpload)
	s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.MatchedBy(func(in *s3.DeleteObjectInput) bool {
			return *in.Bucket == "images-bucket" && *in.Key == "public/keyboards/alice/kb1/images/img1"
		})).
		Return(&s3.DeleteObjectOutput{}, nil).NotBefore(deletedImage)

	err := s.store.Delete(s.T().Context(), "keyboards/alice/kb1/images/img1")

	s.Require().NoError(err)
}

func (s *KeyboardImageStoreSuite) TestDelete_SDKError_Propagates() {
	s.mockClient.EXPECT().
		DeleteObject(mock.Anything, mock.Anything).
		Return(nil, errors.New("s3: access denied"))

	err := s.store.Delete(s.T().Context(), "keyboards/alice/kb1/images/img1")

	s.Require().ErrorContains(err, "s3: access denied")
}
