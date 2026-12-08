package s3

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// UploadPresigner presigns image upload PUTs and hands them out on the
// uploads distribution's host. Each URL is signed for the bucket's own AWS
// host, whatever endpoint the config overrides, because that's the host the
// distribution's origin forwards it to and S3 checks it against.
type UploadPresigner struct {
	presign s3PresignAPI
	base    string
}

var _ s3PresignAPI = (*UploadPresigner)(nil)

// NewUploadPresigner returns an UploadPresigner whose URLs start with
// baseURL, a scheme and host such as https://uploads.mykeebs.info.
func NewUploadPresigner(cfg aws.Config, baseURL string) (*UploadPresigner, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parsing upload base URL %q: %w", baseURL, err)
	}
	if base.Scheme == "" || base.Host == "" || strings.Trim(base.Path, "/") != "" {
		return nil, fmt.Errorf("upload base URL %q must be a scheme and host only", baseURL)
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) { o.BaseEndpoint = nil })
	return &UploadPresigner{presign: s3.NewPresignClient(client), base: base.Scheme + "://" + base.Host}, nil
}

// PresignPutObject implements s3PresignAPI.
func (p *UploadPresigner) PresignPutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error) {
	req, err := p.presign.PresignPutObject(ctx, params, optFns...)
	if err != nil {
		return nil, err
	}
	signed, err := url.Parse(req.URL)
	if err != nil {
		return nil, fmt.Errorf("parsing presigned URL: %w", err)
	}
	if signed.Host == "" {
		return nil, errors.New("presigned URL has no host")
	}
	out := *req
	out.URL = p.base + strings.TrimPrefix(req.URL, signed.Scheme+"://"+signed.Host)
	return &out, nil
}
