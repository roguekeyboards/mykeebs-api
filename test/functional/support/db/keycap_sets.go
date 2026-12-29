package db

import (
	"context"
	"fmt"
	"strconv"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// SeedKeycapSet writes a keycap set with no kits directly into DynamoDB.
func SeedKeycapSet(ctx context.Context, ownerID, id, visibility string) error {
	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "GMK",
		"name":       "Laser",
		"kits":       map[string]any{},
		"visibility": visibility,
	})
}

// DeleteKeycapSet deletes a keycap set.
func DeleteKeycapSet(ctx context.Context, ownerID, id string) error {
	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
}

// SeedKeycapSetWithKit is SeedKeycapSet with one kit, kitID.
func SeedKeycapSetWithKit(ctx context.Context, ownerID, id, kitID, visibility string) error {
	return SeedKeycapSetWithKits(ctx, ownerID, id, []string{kitID}, visibility)
}

// SeedKeycapSetWithKits is SeedKeycapSet with one kit per kitID.
func SeedKeycapSetWithKits(ctx context.Context, ownerID, id string, kitIDs []string, visibility string) error {
	kits := make(map[string]any, len(kitIDs))
	for _, kitID := range kitIDs {
		kits[kitID] = map[string]any{"kit_id": kitID, "name": "Base", "purchase": map[string]any{
			"vendor": "MechMarket",
			"price":  85.0,
		}}
	}

	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "GMK",
		"name":       "Laser",
		"kits":       kits,
		"visibility": visibility,
	})
}

// SeedKeycapSetWithKitOrderStatuses is SeedKeycapSet with one kit per
// order status.
func SeedKeycapSetWithKitOrderStatuses(ctx context.Context, ownerID, id string, orderStatuses []string, visibility string) error {
	kits := make(map[string]any, len(orderStatuses))
	for i, status := range orderStatuses {
		kitID := "kit-" + strconv.Itoa(i)
		kits[kitID] = map[string]any{"kit_id": kitID, "name": "Base", "purchase": map[string]any{
			"order_status": status,
		}}
	}

	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "GMK",
		"name":       "Laser",
		"kits":       kits,
		"visibility": visibility,
	})
}

// SeedKeycapSetWithPrimaryKit is SeedKeycapSetWithKit with kitID as its
// primary kit.
func SeedKeycapSetWithPrimaryKit(ctx context.Context, ownerID, id, kitID, visibility string) error {
	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id": ownerID,
		"id":      id,
		"brand":   "GMK",
		"name":    "Laser",
		"kits": map[string]any{
			kitID: map[string]any{"kit_id": kitID, "name": "Base", "purchase": map[string]any{
				"vendor": "MechMarket",
				"price":  85.0,
			}},
		},
		"primary_kit_id": kitID,
		"visibility":     visibility,
	})
}

// SeedKeycapSetWithApprovedKitImage is SeedKeycapSetWithPrimaryKit plus an
// approved image on the kit at the returned key, with no object behind it.
func SeedKeycapSetWithApprovedKitImage(ctx context.Context, ownerID, id, kitID, visibility string) (string, error) {
	key := fmt.Sprintf("keycap-sets/%s/%s/kits/%s/image/up1", ownerID, id, kitID)
	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return key, table.PutItem(ctx, map[string]any{
		"user_id": ownerID,
		"id":      id,
		"brand":   "GMK",
		"name":    "Laser",
		"kits": map[string]any{
			kitID: map[string]any{"kit_id": kitID, "name": "Base", "image_path": key, "image_status": "approved"},
		},
		"primary_kit_id": kitID,
		"visibility":     visibility,
	})
}

// SeedKeycapSetWithDanglingPrimaryKit is SeedKeycapSet with a primary kit
// id that names no kit.
func SeedKeycapSetWithDanglingPrimaryKit(ctx context.Context, ownerID, id, visibility string) error {
	table := NewDynamoTable(ctx, support.KeycapSetTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id":        ownerID,
		"id":             id,
		"brand":          "GMK",
		"name":           "Laser",
		"primary_kit_id": "no-longer-a-kit",
		"visibility":     visibility,
	})
}
