package db

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// SeedArtisan PutItems an artisan directly into DynamoDB, bypassing the API,
// for specs that need fixture data in place first. A non-empty keycapSetID
// is stored as its keycap set reference, whether or not that set exists.
func SeedArtisan(ctx context.Context, ownerID, id, keycapSetID, visibility string) error {
	item := artisanItem(ownerID, id, visibility)
	if keycapSetID != "" {
		item["keycap_set_id"] = keycapSetID
	}
	return NewDynamoTable(ctx, support.ArtisanTableName()).PutItem(ctx, item)
}

// SeedArtisanWithImage is [SeedArtisan] with no keycap set and an image path
// with no S3 object behind it.
func SeedArtisanWithImage(ctx context.Context, ownerID, id, uploadID, visibility string) error {
	item := artisanItem(ownerID, id, visibility)
	item["image_path"] = fmt.Sprintf("artisans/%s/%s/image/%s", ownerID, id, uploadID)
	return NewDynamoTable(ctx, support.ArtisanTableName()).PutItem(ctx, item)
}

func artisanItem(ownerID, id, visibility string) map[string]any {
	return map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"maker":      "Rama Works",
		"name":       "Enter",
		"colorway":   "Copper",
		"size":       "2.25U",
		"profile":    "Cherry/CYL",
		"row":        "R3",
		"material":   "Brass",
		"visibility": visibility,
		"purchase": map[string]any{
			"vendor":       "CannonKeys",
			"price":        95,
			"order_status": "Delivered",
		},
	}
}

// DeleteArtisan removes an artisan directly from DynamoDB.
func DeleteArtisan(ctx context.Context, ownerID, id string) error {
	table := NewDynamoTable(ctx, support.ArtisanTableName())
	return table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
}

// ArtisanImage is an artisan's stored image slot and its moderation status.
type ArtisanImage struct {
	Path   string `dynamodbav:"image_path"`
	Status string `dynamodbav:"image_status"`
}

// GetArtisanImage reads an artisan's image slot straight from DynamoDB, for
// specs waiting on the moderation function.
func GetArtisanImage(ctx context.Context, ownerID, id string) (ArtisanImage, error) {
	var img ArtisanImage
	_, err := NewDynamoTable(ctx, support.ArtisanTableName()).
		GetItem(ctx, map[string]string{"user_id": ownerID, "id": id}, &img)
	return img, err
}
