package repomcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// keycapSetIDToMCP resolves an optional reference to one of ownerID's
// keycap sets. A reference to a deleted set reads as none.
func keycapSetIDToMCP(ctx context.Context, repo repository.KeycapSetRepository, ownerID string, id *string) (*string, error) {
	if id == nil {
		return nil, nil //nolint:nilnil // no keycap set is a valid, expected result
	}

	_, err := repo.Get(ctx, ownerID, *id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil //nolint:nilnil // a deleted keycap set reads as none
	}
	if err != nil {
		return nil, fmt.Errorf("getting keycap set %q: %w", *id, err)
	}

	return id, nil
}
