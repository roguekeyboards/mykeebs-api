package db

import (
	"context"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// SeedKeyboardWithImages is [SeedKeyboard] plus imageIDs, in order, with no
// S3 objects behind them.
func SeedKeyboardWithImages(ctx context.Context, ownerID, id, visibility string, imageIDs ...string) error {
	return NewDynamoTable(ctx, support.KeyboardTableName()).PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"brand":      "Keychron",
		"name":       "Q1",
		"visibility": visibility,
		"images":     orderedImages("keyboards", ownerID, id, imageIDs),
	})
}

// SeedDeskmatWithImages is [SeedDeskmat] with no keycap set, plus imageIDs,
// in order, with no S3 objects behind them.
func SeedDeskmatWithImages(ctx context.Context, ownerID, id, visibility string, imageIDs ...string) error {
	item := deskmatItem(ownerID, id, visibility)
	item["images"] = orderedImages("deskmats", ownerID, id, imageIDs)
	return NewDynamoTable(ctx, support.DeskmatTableName()).PutItem(ctx, item)
}

// SeedBuildWithImages is [SeedBuild] plus imageIDs, in order, with no S3
// objects behind them.
func SeedBuildWithImages(ctx context.Context, ownerID, id, keyboardID, visibility string, imageIDs ...string) error {
	if err := SeedBuild(ctx, ownerID, id, keyboardID, visibility); err != nil {
		return err
	}
	return NewDynamoTable(ctx, support.BuildTableName()).PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"keyboard":   keyboardID,
		"visibility": visibility,
		"images":     orderedImages("builds", ownerID, id, imageIDs),
	})
}

func orderedImages(entity, ownerID, id string, imageIDs []string) map[string]any {
	images := map[string]any{}
	for seq, imageID := range imageIDs {
		images[imageID] = map[string]any{
			"path": fmt.Sprintf("%s/%s/%s/images/%s", entity, ownerID, id, imageID),
			"seq":  seq,
		}
	}
	return images
}
