package repoapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// keycapSetRefToAPI resolves an optional reference to one of ownerID's
// keycap sets. A reference to a deleted set reads as none.
func keycapSetRefToAPI(ctx context.Context, repo repository.KeycapSetRepository, ownerID string, id *string) (*api.KeycapSetRef, error) {
	if id == nil {
		return nil, nil //nolint:nilnil // no keycap set is a valid, expected result
	}

	ks, err := repo.Get(ctx, ownerID, *id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil //nolint:nilnil // a deleted keycap set reads as none
	}
	if err != nil {
		return nil, fmt.Errorf("getting keycap set %q: %w", *id, err)
	}

	return &api.KeycapSetRef{Id: ks.ID, Brand: ks.Brand, Name: ks.Name, Profile: ks.Profile}, nil
}
