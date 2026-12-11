package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// These marker keys must match internal/repository/dynamo's.
func keyboardRefMarkerSortKey(keyboardID, buildID string) string {
	return fmt.Sprintf("zREF#keyboard#%s#%s", keyboardID, buildID)
}

func switchRefMarkerSortKey(switchID, buildID string) string {
	return fmt.Sprintf("zREF#switch#%s#%s", switchID, buildID)
}

func keycapKitRefID(keycapSetID, kitID string) string {
	return fmt.Sprintf("%s#%s", keycapSetID, kitID)
}

func keycapKitRefMarkerSortKey(keycapSetID, kitID, buildID string) string {
	return fmt.Sprintf("zREF#keycap_kit#%s#%s", keycapKitRefID(keycapSetID, kitID), buildID)
}

// SeedBuild writes a build of keyboardID, and its reference marker,
// directly into DynamoDB. keyboardID need not exist.
func SeedBuild(ctx context.Context, ownerID, id, keyboardID, visibility string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"keyboard":   keyboardID,
		"visibility": visibility,
		"images":     map[string]any{},
	}); err != nil {
		return err
	}

	return table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keyboardRefMarkerSortKey(keyboardID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keyboard",
		"ref_id":    keyboardID,
		"build_id":  id,
	})
}

// SeedBuildWithStabs is SeedBuild with priced stabs.
func SeedBuildWithStabs(ctx context.Context, ownerID, id, keyboardID, visibility string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"keyboard":   keyboardID,
		"visibility": visibility,
		"images":     map[string]any{},
		"stabs": map[string]any{
			"name":       "Durock v3",
			"mount_type": "Screw-in",
			"price":      12.5,
		},
	}); err != nil {
		return err
	}

	return table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keyboardRefMarkerSortKey(keyboardID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keyboard",
		"ref_id":    keyboardID,
		"build_id":  id,
	})
}

// SeedBuildWithParts is SeedBuild, but the build uses keyboardID's seeded
// plate and PCB ([SeededPlateID], [SeededPCBID]).
func SeedBuildWithParts(ctx context.Context, ownerID, id, keyboardID, visibility string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"keyboard":   keyboardID,
		"plate":      SeededPlateID,
		"pcb":        SeededPCBID,
		"visibility": visibility,
		"images":     map[string]any{},
	}); err != nil {
		return err
	}

	return table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keyboardRefMarkerSortKey(keyboardID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keyboard",
		"ref_id":    keyboardID,
		"build_id":  id,
	})
}

// DeleteBuild deletes a build and its keyboard reference marker, attempting
// both deletes.
func DeleteBuild(ctx context.Context, ownerID, id, keyboardID string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())

	buildErr := table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
	markerErr := table.DeleteItem(ctx, map[string]string{
		"user_id": ownerID,
		"id":      keyboardRefMarkerSortKey(keyboardID, id),
	})

	return errors.Join(buildErr, markerErr)
}

// SeedBuildWithSwitch writes a build of one switchID, and its reference
// marker, directly into DynamoDB. switchID need not exist.
func SeedBuildWithSwitch(ctx context.Context, ownerID, id, switchID, visibility string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"switches":   []map[string]any{{"switch": switchID, "count": 1}},
		"visibility": visibility,
		"images":     map[string]any{},
	}); err != nil {
		return err
	}

	return table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        switchRefMarkerSortKey(switchID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "switch",
		"ref_id":    switchID,
		"build_id":  id,
	})
}

// SeedBuildWithSwitchAndKeyboard is SeedBuildWithSwitch plus keyboardID and
// its reference marker.
func SeedBuildWithSwitchAndKeyboard(ctx context.Context, ownerID, id, keyboardID, switchID, visibility string) error {
	if err := SeedBuildWithSwitch(ctx, ownerID, id, switchID, visibility); err != nil {
		return err
	}

	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"keyboard":   keyboardID,
		"switches":   []map[string]any{{"switch": switchID, "count": 1}},
		"visibility": visibility,
		"images":     map[string]any{},
	}); err != nil {
		return err
	}

	return table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keyboardRefMarkerSortKey(keyboardID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keyboard",
		"ref_id":    keyboardID,
		"build_id":  id,
	})
}

// DeleteBuildWithSwitchAndKeyboard deletes everything
// SeedBuildWithSwitchAndKeyboard wrote.
func DeleteBuildWithSwitchAndKeyboard(ctx context.Context, ownerID, id, keyboardID, switchID string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())

	buildErr := table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
	switchMarkerErr := table.DeleteItem(ctx, map[string]string{
		"user_id": ownerID,
		"id":      switchRefMarkerSortKey(switchID, id),
	})
	keyboardMarkerErr := table.DeleteItem(ctx, map[string]string{
		"user_id": ownerID,
		"id":      keyboardRefMarkerSortKey(keyboardID, id),
	})

	return errors.Join(buildErr, switchMarkerErr, keyboardMarkerErr)
}

// SeedBuildWithSwitchesAndKeyboard is SeedBuildWithSwitchAndKeyboard with
// one switches entry, of count 1, per switchID.
func SeedBuildWithSwitchesAndKeyboard(ctx context.Context, ownerID, id, keyboardID string, switchIDs []string, visibility string) error {
	switches := make([]map[string]any, len(switchIDs))
	for i, switchID := range switchIDs {
		switches[i] = map[string]any{"switch": switchID, "count": 1}
	}

	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":    ownerID,
		"id":         id,
		"keyboard":   keyboardID,
		"switches":   switches,
		"visibility": visibility,
		"images":     map[string]any{},
	}); err != nil {
		return err
	}

	if err := table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keyboardRefMarkerSortKey(keyboardID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keyboard",
		"ref_id":    keyboardID,
		"build_id":  id,
	}); err != nil {
		return err
	}

	for _, switchID := range switchIDs {
		if err := table.PutItem(ctx, map[string]any{
			"user_id":   ownerID,
			"id":        switchRefMarkerSortKey(switchID, id),
			"item_type": "build_ref_marker",
			"ref_type":  "switch",
			"ref_id":    switchID,
			"build_id":  id,
		}); err != nil {
			return err
		}
	}

	return nil
}

// DeleteBuildWithSwitchesAndKeyboard deletes everything
// SeedBuildWithSwitchesAndKeyboard wrote.
func DeleteBuildWithSwitchesAndKeyboard(ctx context.Context, ownerID, id, keyboardID string, switchIDs []string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())

	buildErr := table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
	keyboardMarkerErr := table.DeleteItem(ctx, map[string]string{
		"user_id": ownerID,
		"id":      keyboardRefMarkerSortKey(keyboardID, id),
	})

	var switchMarkerErrs []error
	for _, switchID := range switchIDs {
		switchMarkerErrs = append(switchMarkerErrs, table.DeleteItem(ctx, map[string]string{
			"user_id": ownerID,
			"id":      switchRefMarkerSortKey(switchID, id),
		}))
	}

	return errors.Join(append([]error{buildErr, keyboardMarkerErr}, switchMarkerErrs...)...)
}

// DeleteBuildWithSwitch deletes a build and its switch reference marker,
// attempting both deletes.
func DeleteBuildWithSwitch(ctx context.Context, ownerID, id, switchID string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())

	buildErr := table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
	markerErr := table.DeleteItem(ctx, map[string]string{
		"user_id": ownerID,
		"id":      switchRefMarkerSortKey(switchID, id),
	})

	return errors.Join(buildErr, markerErr)
}

// SeedBuildWithKeycapKit writes a build of one keycap kit, and its
// reference marker, directly into DynamoDB. The kit need not exist.
func SeedBuildWithKeycapKit(ctx context.Context, ownerID, id, keycapSetID, kitID, visibility string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":     ownerID,
		"id":          id,
		"keycap_kits": []map[string]any{{"keycap_set": keycapSetID, "kit": kitID}},
		"visibility":  visibility,
		"images":      map[string]any{},
	}); err != nil {
		return err
	}

	return table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keycapKitRefMarkerSortKey(keycapSetID, kitID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keycap_kit",
		"ref_id":    keycapKitRefID(keycapSetID, kitID),
		"build_id":  id,
	})
}

// SeedBuildWithKeycapKitAndKeyboard is SeedBuildWithKeycapKit, but also
// sets the build's keyboard and writes its reference marker.
func SeedBuildWithKeycapKitAndKeyboard(ctx context.Context, ownerID, id, keyboardID, keycapSetID, kitID, visibility string) error {
	return SeedBuildWithKeycapKitsAndKeyboard(ctx, ownerID, id, keyboardID, keycapSetID, []string{kitID}, visibility)
}

// SeedBuildWithKeycapKitsAndKeyboard is SeedBuildWithKeycapKitAndKeyboard
// with one keycap_kits[] entry, and marker, per kitID of keycapSetID.
func SeedBuildWithKeycapKitsAndKeyboard(ctx context.Context, ownerID, id, keyboardID, keycapSetID string, kitIDs []string, visibility string) error {
	kits := make([]map[string]any, len(kitIDs))
	for i, kitID := range kitIDs {
		kits[i] = map[string]any{"keycap_set": keycapSetID, "kit": kitID}
	}

	table := NewDynamoTable(ctx, support.BuildTableName())
	if err := table.PutItem(ctx, map[string]any{
		"user_id":     ownerID,
		"id":          id,
		"keyboard":    keyboardID,
		"keycap_kits": kits,
		"visibility":  visibility,
		"images":      map[string]any{},
	}); err != nil {
		return err
	}

	if err := table.PutItem(ctx, map[string]any{
		"user_id":   ownerID,
		"id":        keyboardRefMarkerSortKey(keyboardID, id),
		"item_type": "build_ref_marker",
		"ref_type":  "keyboard",
		"ref_id":    keyboardID,
		"build_id":  id,
	}); err != nil {
		return err
	}

	for _, kitID := range kitIDs {
		if err := table.PutItem(ctx, map[string]any{
			"user_id":   ownerID,
			"id":        keycapKitRefMarkerSortKey(keycapSetID, kitID, id),
			"item_type": "build_ref_marker",
			"ref_type":  "keycap_kit",
			"ref_id":    keycapKitRefID(keycapSetID, kitID),
			"build_id":  id,
		}); err != nil {
			return err
		}
	}

	return nil
}

// DeleteBuildWithKeycapKitAndKeyboard deletes everything
// SeedBuildWithKeycapKitAndKeyboard wrote.
func DeleteBuildWithKeycapKitAndKeyboard(ctx context.Context, ownerID, id, keyboardID, keycapSetID, kitID string) error {
	return DeleteBuildWithKeycapKitsAndKeyboard(ctx, ownerID, id, keyboardID, keycapSetID, []string{kitID})
}

// DeleteBuildWithKeycapKitsAndKeyboard deletes everything
// SeedBuildWithKeycapKitsAndKeyboard wrote, attempting every delete.
func DeleteBuildWithKeycapKitsAndKeyboard(ctx context.Context, ownerID, id, keyboardID, keycapSetID string, kitIDs []string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())

	errs := []error{
		table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id}),
		table.DeleteItem(ctx, map[string]string{
			"user_id": ownerID,
			"id":      keyboardRefMarkerSortKey(keyboardID, id),
		}),
	}
	for _, kitID := range kitIDs {
		errs = append(errs, table.DeleteItem(ctx, map[string]string{
			"user_id": ownerID,
			"id":      keycapKitRefMarkerSortKey(keycapSetID, kitID, id),
		}))
	}

	return errors.Join(errs...)
}

// DeleteBuildWithKeycapKit deletes a build and its keycap kit reference
// marker, attempting both deletes.
func DeleteBuildWithKeycapKit(ctx context.Context, ownerID, id, keycapSetID, kitID string) error {
	table := NewDynamoTable(ctx, support.BuildTableName())

	buildErr := table.DeleteItem(ctx, map[string]string{"user_id": ownerID, "id": id})
	markerErr := table.DeleteItem(ctx, map[string]string{
		"user_id": ownerID,
		"id":      keycapKitRefMarkerSortKey(keycapSetID, kitID, id),
	})

	return errors.Join(buildErr, markerErr)
}
