package deskmatrefs

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateReferences reports dm's KeycapSetID if it doesn't name one of
// ownerID's keycap sets. A set owned by someone else reads as missing, as
// in [buildrefs.ValidateReferences].
func ValidateReferences(
	ctx context.Context, ownerID string, dm repository.Deskmat, keycapSetRepo repository.KeycapSetRepository,
) ([]buildrefs.FieldError, error) {
	if dm.KeycapSetID == nil {
		return nil, nil
	}

	_, err := keycapSetRepo.Get(ctx, ownerID, *dm.KeycapSetID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return []buildrefs.FieldError{{
			Field: "keycap_set_id", Value: *dm.KeycapSetID,
			Reason: "does not reference a keycap set in your collection",
		}}, nil
	case err != nil:
		return nil, fmt.Errorf("checking keycap set %q: %w", *dm.KeycapSetID, err)
	}

	return nil, nil
}
