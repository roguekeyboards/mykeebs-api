// Package cascadedelete applies the block/cascade on_delete policy to
// deleting an item Builds may reference.
package cascadedelete

import (
	"errors"
	"fmt"
	"strings"
)

// OnDelete is what a DeleteX call does with builds that still reference the
// item.
type OnDelete string

const (
	// OnDeleteBlock is the default: it fails with a *BlockedError.
	OnDeleteBlock OnDelete = "block"
	// OnDeleteCascade deletes the referencing builds too.
	OnDeleteCascade OnDelete = "cascade"
)

// ParseOnDelete parses a raw on_delete value, treating blank as
// OnDeleteBlock. ok is false for anything but block or cascade.
func ParseOnDelete(raw string) (onDelete OnDelete, ok bool) {
	trimmed := OnDelete(strings.TrimSpace(raw))
	switch trimmed {
	case "":
		return OnDeleteBlock, true
	case OnDeleteBlock, OnDeleteCascade:
		return trimmed, true
	default:
		return "", false
	}
}

// ErrBlocked matches a *BlockedError.
var ErrBlocked = errors.New("item is still referenced by at least one build")

// BlockedError lists the builds blocking a delete.
type BlockedError struct {
	BuildIDs []string
}

func (e *BlockedError) Error() string {
	return fmt.Sprintf("still referenced by builds: %s", strings.Join(e.BuildIDs, ", "))
}

// Is reports whether target is [ErrBlocked].
func (e *BlockedError) Is(target error) bool {
	return target == ErrBlocked
}

// Result lists the builds a cascade deleted.
type Result struct {
	DeletedBuildIDs []string
}
