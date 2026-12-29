package db

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// SeedSwitch writes a switch directly into DynamoDB.
func SeedSwitch(ctx context.Context, ownerID, id, visibility string) error {
	table := NewDynamoTable(ctx, support.SwitchTableName())
	return table.PutItem(ctx, plainSwitch(ownerID, id, visibility))
}

// SeedModdedSwitch is [SeedSwitch] with a lubed stem.
func SeedModdedSwitch(ctx context.Context, ownerID, id, visibility string) error {
	item := plainSwitch(ownerID, id, visibility)
	item["mods"] = map[string]any{"stem": map[string]any{"lube": "Krytox 205g0"}}
	table := NewDynamoTable(ctx, support.SwitchTableName())
	return table.PutItem(ctx, item)
}

func plainSwitch(ownerID, id, visibility string) map[string]any {
	return map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "Gateron",
		"name":       "Yellow",
		"type":       "Linear",
		"visibility": visibility,
		"purchases": []map[string]any{{
			"vendor":       "NovelKeys",
			"price":        0.35,
			"order_status": "Delivered",
			"quantity":     70,
		}},
	}
}

// SeedSwitchWithImage is [SeedSwitch] plus an ImagePath with no S3 object
// behind it, so the switch gets an image URL that can't be fetched.
func SeedSwitchWithImage(ctx context.Context, ownerID, id, visibility string) error {
	table := NewDynamoTable(ctx, support.SwitchTableName())
	return table.PutItem(ctx, switchWithImage(ownerID, id, visibility))
}

// SeedSwitchWithModeratedImage is [SeedSwitchWithImage] with the image's
// moderation status already written. An empty reason is left out.
func SeedSwitchWithModeratedImage(ctx context.Context, ownerID, id, visibility, status, reason string) error {
	item := switchWithImage(ownerID, id, visibility)
	item["image_status"] = status
	if reason != "" {
		item["image_rejection_reason"] = reason
	}
	table := NewDynamoTable(ctx, support.SwitchTableName())
	return table.PutItem(ctx, item)
}

// SeedSwitchWithApprovedImage is [SeedSwitch] plus an approved image at the
// returned key, with no object behind it.
func SeedSwitchWithApprovedImage(ctx context.Context, ownerID, id, visibility string) (string, error) {
	key := fmt.Sprintf("switches/%s/%s/image/up1", ownerID, id)
	return key, SeedSwitchWithModeratedImage(ctx, ownerID, id, visibility, "approved", "")
}

func switchWithImage(ownerID, id, visibility string) map[string]any {
	return map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "Gateron",
		"name":       "Yellow",
		"type":       "Linear",
		"visibility": visibility,
		"purchases": []map[string]any{{
			"vendor":   "NovelKeys",
			"price":    0.35,
			"quantity": 70,
		}},
		"image_path": fmt.Sprintf("switches/%s/%s/image/up1", ownerID, id),
	}
}

// SeedDeliveredSwitch writes a switch with one Delivered purchase of 70
// for 45.00.
func SeedDeliveredSwitch(ctx context.Context, ownerID, id string) error {
	return NewDynamoTable(ctx, support.SwitchTableName()).PutItem(ctx, deliveredSwitch(ownerID, id))
}

// SeedDeliveredSwitchWithApprovedImage is [SeedDeliveredSwitch] plus an
// approved image at the returned key, with no object behind it.
func SeedDeliveredSwitchWithApprovedImage(ctx context.Context, ownerID, id string) (string, error) {
	key := fmt.Sprintf("switches/%s/%s/image/up1", ownerID, id)
	item := deliveredSwitch(ownerID, id)
	item["image_path"] = key
	item["image_status"] = "approved"
	return key, NewDynamoTable(ctx, support.SwitchTableName()).PutItem(ctx, item)
}

func deliveredSwitch(ownerID, id string) map[string]any {
	return map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "Gateron",
		"name":       "Yellow",
		"type":       "Linear",
		"visibility": "private",
		"purchases": []map[string]any{{
			"vendor":       "NovelKeys",
			"price":        45.0,
			"order_status": "Delivered",
			"quantity":     70,
		}},
	}
}

// DeleteSwitch deletes a switch.
func DeleteSwitch(ctx context.Context, ownerID, id string) error {
	table := NewDynamoTable(ctx, support.SwitchTableName())
	return table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
}

// SwitchImage is a switch's stored image slot and its moderation status.
type SwitchImage struct {
	Path            string `dynamodbav:"image_path"`
	Status          string `dynamodbav:"image_status"`
	RejectionReason string `dynamodbav:"image_rejection_reason"`
}

// GetSwitchImage reads a switch's image slot from DynamoDB.
func GetSwitchImage(ctx context.Context, ownerID, id string) (SwitchImage, error) {
	var img SwitchImage
	_, err := NewDynamoTable(ctx, support.SwitchTableName()).
		GetItem(ctx, map[string]string{"user_id": ownerID, "id": id}, &img)
	return img, err
}
