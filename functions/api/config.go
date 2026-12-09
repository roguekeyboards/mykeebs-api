package main

// Config is read from environment variables by Kong.
type Config struct {
	OIDCIssuerURL            string `env:"OIDC_ISSUER_URL" required:""`
	OIDCAudience             string `env:"OIDC_AUDIENCE" required:""`
	IDPConsentPublicToken    string `env:"IDP_CONSENT_PUBLIC_TOKEN" required:"" help:"IdP browser-SDK public token for the GET /authorize consent page."`
	ImagesBucketName         string `env:"IMAGES_BUCKET_NAME" required:""`
	UploadsBucketName        string `env:"UPLOADS_BUCKET_NAME" required:""`
	ImagesBaseURL            string `env:"IMAGES_BASE_URL" required:"" help:"Base of image GET URLs, e.g. https://images.mykeebs.info."`
	UploadsBaseURL           string `env:"UPLOADS_BASE_URL" required:"" help:"Base of image upload URLs, e.g. https://uploads.mykeebs.info."`
	ImagesSigningKeyParam    string `env:"IMAGES_SIGNING_KEY_PARAM" required:"" help:"SSM parameter holding the image URL signing private key."`
	ImagesSigningKeyIDParam  string `env:"IMAGES_SIGNING_KEY_ID_PARAM" required:"" help:"SSM parameter holding the signing key's CloudFront public key ID."`
	ImagesDistributionID     string `env:"IMAGES_DISTRIBUTION_ID" help:"Images CloudFront distribution to invalidate on image delete. Empty invalidates nothing."`
	SwitchTableName          string `env:"SWITCH_TABLE_NAME" required:""`
	ECPartTableName          string `env:"EC_PART_TABLE_NAME" required:""`
	DeskmatTableName         string `env:"DESKMAT_TABLE_NAME" required:""`
	ArtisanTableName         string `env:"ARTISAN_TABLE_NAME" required:""`
	KeyboardTableName        string `env:"KEYBOARD_TABLE_NAME" required:""`
	KeycapSetTableName       string `env:"KEYCAP_SET_TABLE_NAME" required:""`
	BuildTableName           string `env:"BUILD_TABLE_NAME" required:""`
	ProfileTableName         string `env:"PROFILE_TABLE_NAME" required:""`
	ProfileUsernameTableName string `env:"PROFILE_USERNAME_TABLE_NAME" required:""`
	UploadCounterTableName   string `env:"UPLOAD_COUNTER_TABLE_NAME" required:""`
	DailyUploadLimit         int64  `env:"DAILY_UPLOAD_LIMIT" required:"" help:"Upload URLs issued per UTC day across all users."`
	AccountDeleteTopicARN    string `env:"ACCOUNT_DELETE_TOPIC_ARN" help:"SNS topic for account delete notices. Empty sends none."`
}
