package main

// Config is read from environment variables by Kong.
type Config struct {
	SwitchTableName          string `env:"SWITCH_TABLE_NAME" required:""`
	ECPartTableName          string `env:"EC_PART_TABLE_NAME" required:""`
	DeskmatTableName         string `env:"DESKMAT_TABLE_NAME" required:""`
	ArtisanTableName         string `env:"ARTISAN_TABLE_NAME" required:""`
	KeyboardTableName        string `env:"KEYBOARD_TABLE_NAME" required:""`
	KeycapSetTableName       string `env:"KEYCAP_SET_TABLE_NAME" required:""`
	BuildTableName           string `env:"BUILD_TABLE_NAME" required:""`
	ProfileTableName         string `env:"PROFILE_TABLE_NAME" required:""`
	ProfileUsernameTableName string `env:"PROFILE_USERNAME_TABLE_NAME" required:""`
	ImagesBucketName         string `env:"IMAGES_BUCKET_NAME" required:""`
	UploadsBucketName        string `env:"UPLOADS_BUCKET_NAME" required:""`
	Calibration              bool   `env:"MODERATION_CALIBRATION" help:"Log every label Rekognition returns, for tuning the thresholds."`
}
