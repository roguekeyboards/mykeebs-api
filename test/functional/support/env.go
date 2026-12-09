package support

import (
	"os"
	"path/filepath"
	"runtime"
)

// BaseURL returns the base URL of the API under test.
func BaseURL() string {
	return os.Getenv("MYKEEBS_API_BASE_URL")
}

// OidcIssuer returns the iss claim every test token carries.
func OidcIssuer() string {
	return os.Getenv("MYKEEBS_OIDC_ISSUER")
}

// OidcAudience returns the aud claim every test token carries.
func OidcAudience() string {
	return os.Getenv("MYKEEBS_OIDC_AUDIENCE")
}

// OidcSigningKeyPath returns the path of the PEM key test tokens are signed
// with.
func OidcSigningKeyPath() string {
	return os.Getenv("MYKEEBS_OIDC_SIGNING_KEY_PATH")
}

// SwitchTableName returns the switch table's name.
func SwitchTableName() string {
	return os.Getenv("MYKEEBS_SWITCH_TABLE_NAME")
}

// ECPartTableName returns the EC part table's name.
func ECPartTableName() string {
	return os.Getenv("MYKEEBS_EC_PART_TABLE_NAME")
}

// DeskmatTableName returns the deskmat table's name.
func DeskmatTableName() string {
	return os.Getenv("MYKEEBS_DESKMAT_TABLE_NAME")
}

// ArtisanTableName returns the artisan table's name.
func ArtisanTableName() string {
	return os.Getenv("MYKEEBS_ARTISAN_TABLE_NAME")
}

// KeyboardTableName returns the keyboard table's name.
func KeyboardTableName() string {
	return os.Getenv("MYKEEBS_KEYBOARD_TABLE_NAME")
}

// KeycapSetTableName returns the keycap set table's name.
func KeycapSetTableName() string {
	return os.Getenv("MYKEEBS_KEYCAP_SET_TABLE_NAME")
}

// BuildTableName returns the build table's name.
func BuildTableName() string {
	return os.Getenv("MYKEEBS_BUILD_TABLE_NAME")
}

// ProfileTableName returns the profile table's name.
func ProfileTableName() string {
	return os.Getenv("MYKEEBS_PROFILE_TABLE_NAME")
}

// ProfileUsernameTableName returns the DynamoDB table name holding
// username claims.
func ProfileUsernameTableName() string {
	return os.Getenv("MYKEEBS_PROFILE_USERNAME_TABLE_NAME")
}

// UploadCounterTableName returns the DynamoDB table name holding the
// per-day image upload counts.
func UploadCounterTableName() string {
	return os.Getenv("MYKEEBS_UPLOAD_COUNTER_TABLE_NAME")
}

// ImagesBucketName returns the bucket uploaded images are stored in.
func ImagesBucketName() string {
	return os.Getenv("MYKEEBS_IMAGES_BUCKET_NAME")
}

// UploadsBucketName returns the bucket image uploads land in before
// moderation.
func UploadsBucketName() string {
	return os.Getenv("MYKEEBS_UPLOADS_BUCKET_NAME")
}

// AlarmTopicArn returns the stack's alarm topic, which also carries
// account delete notices.
func AlarmTopicArn() string {
	return os.Getenv("MYKEEBS_ALARM_TOPIC_ARN")
}

// StackName returns the deployed stack's name.
func StackName() string {
	return os.Getenv("MYKEEBS_STACK_NAME")
}

// AWSEndpointURL returns the SNS and SQS endpoint. Empty uses default AWS
// endpoint resolution.
func AWSEndpointURL() string {
	return os.Getenv("MYKEEBS_AWS_ENDPOINT_URL")
}

// S3EndpointURL returns the S3 endpoint. Empty uses default AWS endpoint
// resolution.
func S3EndpointURL() string {
	return os.Getenv("MYKEEBS_S3_ENDPOINT_URL")
}

// DynamoDBEndpointURL returns the DynamoDB endpoint. Empty uses default AWS
// endpoint resolution.
func DynamoDBEndpointURL() string {
	return os.Getenv("MYKEEBS_DYNAMODB_ENDPOINT_URL")
}

// CACertPath returns a PEM CA certificate to trust on top of the system
// roots when fetching image URLs: floci's test CA locally, empty against real
// AWS.
func CACertPath() string {
	return os.Getenv("MYKEEBS_CA_CERT_PATH")
}

// ImagesDomain returns the host image URLs must be served from: the stack's
// ImagesDomain output.
func ImagesDomain() string {
	return os.Getenv("MYKEEBS_IMAGES_DOMAIN")
}

// UploadsDomain returns the host image upload URLs must point at: the
// stack's UploadsDomain output.
func UploadsDomain() string {
	return os.Getenv("MYKEEBS_UPLOADS_DOMAIN")
}

// IsCI reports whether the suite runs in CI, against real AWS.
func IsCI() bool {
	return os.Getenv("CI") == "true"
}

// ImagesDistributionID returns the stack's images distribution.
func ImagesDistributionID() string {
	return os.Getenv("MYKEEBS_IMAGES_DISTRIBUTION_ID")
}

// ImagesInvalidation reports whether the stack invalidates deleted images:
// off in CI's PR stacks, on for floci.
func ImagesInvalidation() bool {
	return os.Getenv("MYKEEBS_IMAGES_INVALIDATION") == "true"
}

// RepoRoot returns the mykeebs-api repository's root directory.
func RepoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}
