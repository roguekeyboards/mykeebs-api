package s3

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/roguekeyboards/mykeebs-api/internal/repository/s3/mocks"
)

type UploadPresignerSuite struct {
	suite.Suite
	mockPresign *mocks.MockS3PresignAPI
	presigner   *UploadPresigner
}

func TestUploadPresignerSuite(t *testing.T) {
	suite.Run(t, new(UploadPresignerSuite))
}

func (s *UploadPresignerSuite) SetupTest() {
	s.mockPresign = mocks.NewMockS3PresignAPI(s.T())
	s.presigner = &UploadPresigner{presign: s.mockPresign, base: "https://uploads.example.com:4566"}
}

func (s *UploadPresignerSuite) TestPresignPutObject_RewritesOnlyTheHost() {
	in := &s3.PutObjectInput{Bucket: aws.String("uploads-bucket"), Key: aws.String("switches/a|b/s1/image/u1")}
	s.mockPresign.EXPECT().
		PresignPutObject(mock.Anything, in).
		Return(&v4.PresignedHTTPRequest{
			URL:    "https://uploads-bucket.s3.us-east-2.amazonaws.com/switches/a%7Cb/s1/image/u1?X-Amz-Signature=abc&x-id=PutObject",
			Method: "PUT",
		}, nil)

	req, err := s.presigner.PresignPutObject(s.T().Context(), in)

	s.Require().NoError(err)
	s.Equal("https://uploads.example.com:4566/switches/a%7Cb/s1/image/u1?X-Amz-Signature=abc&x-id=PutObject", req.URL)
	s.Equal("PUT", req.Method)
}

func (s *UploadPresignerSuite) TestPresignPutObject_SDKError_Propagates() {
	s.mockPresign.EXPECT().
		PresignPutObject(mock.Anything, mock.Anything).
		Return(nil, errors.New("s3: access denied"))

	req, err := s.presigner.PresignPutObject(s.T().Context(), &s3.PutObjectInput{})

	s.Require().ErrorContains(err, "s3: access denied")
	s.Nil(req)
}

func (s *UploadPresignerSuite) TestNewUploadPresigner_SignsForTheBucketsAWSHost() {
	cfg := aws.Config{
		Region:       "us-east-2",
		BaseEndpoint: aws.String("http://localhost.floci.io:4566"),
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
	}
	presigner, err := NewUploadPresigner(cfg, "https://uploads.example.com")
	s.Require().NoError(err)

	inner, err := presigner.presign.PresignPutObject(s.T().Context(), &s3.PutObjectInput{Bucket: aws.String("uploads-bucket"), Key: aws.String("k")})
	s.Require().NoError(err)
	s.Contains(inner.URL, "https://uploads-bucket.s3.us-east-2.amazonaws.com/k?")
	s.Equal("uploads-bucket.s3.us-east-2.amazonaws.com", inner.SignedHeader.Get("Host"))
}

func (s *UploadPresignerSuite) TestNewUploadPresigner_RefusesABaseURLWithAPath() {
	_, err := NewUploadPresigner(aws.Config{}, "https://uploads.example.com/upload")

	s.Require().ErrorContains(err, "scheme and host only")
}
