package db

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// The seeded keyboard's one plate and one PCB. The plate has its own
// purchase price, so the keyboard's total_cost is 329.99 + 40.
const (
	SeededPlateID = "seeded-plate"
	SeededPCBID   = "seeded-pcb"
)

var (
	seededPlates = map[string]any{SeededPlateID: map[string]any{
		"id":       SeededPlateID,
		"material": "FR4",
		"color":    "Raw",
		"purchase": map[string]any{"vendor": "Amazon", "price": 40},
		"seq":      0,
	}}
	seededPCBs = map[string]any{SeededPCBID: map[string]any{
		"id":       SeededPCBID,
		"firmware": "QMK/VIA",
		"purchase": map[string]any{},
		"seq":      0,
	}}
)

// SeedKeyboard writes a keyboard, with a design, plate, PCB and purchase,
// directly into DynamoDB. Its images map is empty, as Create writes it, so
// images can be added to it.
func SeedKeyboard(ctx context.Context, ownerID, id, visibility string) error {
	table := NewDynamoTable(ctx, support.KeyboardTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "Keychron",
		"name":       "Q1",
		"size":       "60%",
		"visibility": visibility,
		"images":     map[string]any{},
		"design": map[string]any{
			"top_case": map[string]any{"material": "Aluminum", "color": "Black"},
		},
		"plates": seededPlates,
		"pcbs":   seededPCBs,
		"purchase": map[string]any{
			"vendor":       "Amazon",
			"price":        329.99,
			"order_status": "Delivered",
		},
	})
}

// SeedKeyboardWithImage is [SeedKeyboard] plus one image with no S3 object
// behind it.
func SeedKeyboardWithImage(ctx context.Context, ownerID, id, imageID, visibility string) error {
	table := NewDynamoTable(ctx, support.KeyboardTableName())
	return table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "Keychron",
		"name":       "Q1",
		"size":       "60%",
		"visibility": visibility,
		"design": map[string]any{
			"top_case": map[string]any{"material": "Aluminum", "color": "Black"},
		},
		"plates": seededPlates,
		"pcbs":   seededPCBs,
		"purchase": map[string]any{
			"vendor":       "Amazon",
			"price":        329.99,
			"order_status": "Delivered",
		},
		"images": map[string]any{
			imageID: map[string]any{
				"path": fmt.Sprintf("keyboards/%s/%s/images/%s", ownerID, id, imageID),
				"seq":  0,
			},
		},
	})
}

// DeleteKeyboard deletes a keyboard.
func DeleteKeyboard(ctx context.Context, ownerID, id string) error {
	table := NewDynamoTable(ctx, support.KeyboardTableName())
	return table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
}
