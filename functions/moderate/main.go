// Command moderate wires
// [github.com/roguekeyboards/mykeebs-api/internal/moderation] to the Lambda
// that S3 invokes for each upload to the uploads bucket.
package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/alecthomas/kong"
	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/roguekeyboards/mykeebs-api/internal/imagepublish"
	"github.com/roguekeyboards/mykeebs-api/internal/moderation"
	"github.com/roguekeyboards/mykeebs-api/internal/repository/dynamo"
	imagestore "github.com/roguekeyboards/mykeebs-api/internal/repository/s3"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	var cfg Config
	kong.Parse(&cfg)

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("loading AWS config: %v", err)
	}

	dynamoClient := dynamodb.NewFromConfig(awsCfg)
	images := &moderation.Images{
		Keyboards:  dynamo.NewKeyboardRepository(dynamoClient, cfg.KeyboardTableName),
		Builds:     dynamo.NewBuildRepository(dynamoClient, cfg.BuildTableName),
		Switches:   dynamo.NewSwitchRepository(dynamoClient, cfg.SwitchTableName),
		ECParts:    dynamo.NewECPartRepository(dynamoClient, cfg.ECPartTableName),
		Deskmats:   dynamo.NewDeskmatRepository(dynamoClient, cfg.DeskmatTableName),
		Artisans:   dynamo.NewArtisanRepository(dynamoClient, cfg.ArtisanTableName),
		KeycapSets: dynamo.NewKeycapSetRepository(dynamoClient, cfg.KeycapSetTableName),
		Profiles:   dynamo.NewProfileRepository(dynamoClient, cfg.ProfileTableName, cfg.ProfileUsernameTableName),
	}
	buckets := moderation.Buckets{Images: cfg.ImagesBucketName, Uploads: cfg.UploadsBucketName}
	s3Client := s3.NewFromConfig(awsCfg)
	publisher := &imagepublish.Publisher{
		Keyboards:  images.Keyboards,
		Builds:     images.Builds,
		Switches:   images.Switches,
		ECParts:    images.ECParts,
		Deskmats:   images.Deskmats,
		Artisans:   images.Artisans,
		KeycapSets: images.KeycapSets,
		Profiles:   images.Profiles,
		Store:      imagestore.NewPublicImageStore(s3Client, cfg.ImagesBucketName),
	}
	m := moderation.New(s3Client, rekognition.NewFromConfig(awsCfg), images, publisher, buckets, cfg.Calibration)

	lambda.Start(m.Handle)
}
