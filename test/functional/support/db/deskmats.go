package db

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// SeedDeskmat PutItems a deskmat directly into DynamoDB, bypassing the API,
// for specs that need fixture data in place first. A non-empty keycapSetID
// is stored as its keycap set reference, whether or not that set exists.
// images is seeded as an empty map, matching what Create writes.
func SeedDeskmat(ctx context.Context, ownerID, id, keycapSetID, visibility string) error {
	item := deskmatItem(ownerID, id, visibility)
	item["images"] = map[string]any{}
	if keycapSetID != "" {
		item["keycap_set_id"] = keycapSetID
	}
	return NewDynamoTable(ctx, support.DeskmatTableName()).PutItem(ctx, item)
}

// SeedDeskmatWithImage is [SeedDeskmat] with no keycap set and one Images
// entry with no S3 object behind it.
func SeedDeskmatWithImage(ctx context.Context, ownerID, id, imageID, visibility string) error {
	item := deskmatItem(ownerID, id, visibility)
	item["images"] = map[string]any{
		imageID: map[string]any{
			"path": fmt.Sprintf("deskmats/%s/%s/images/%s", ownerID, id, imageID),
			"seq":  0,
		},
	}
	return NewDynamoTable(ctx, support.DeskmatTableName()).PutItem(ctx, item)
}

func deskmatItem(ownerID, id, visibility string) map[string]any {
	return map[string]any{
		"user_id":        ownerID,
		"id":             id,
		"brand":          "Omnitype",
		"name":           "Deskpad",
		"width_mm":       900,
		"height_mm":      400,
		"thickness_mm":   4,
		"material":       "Rough",
		"stitched_edges": true,
		"visibility":     visibility,
		"purchase": map[string]any{
			"vendor":       "Omnitype",
			"price":        35,
			"order_status": "Delivered",
		},
	}
}

// DeleteDeskmat removes a deskmat directly from DynamoDB.
func DeleteDeskmat(ctx context.Context, ownerID, id string) error {
	table := NewDynamoTable(ctx, support.DeskmatTableName())
	return table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
}
