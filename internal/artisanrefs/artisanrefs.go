package artisanrefs

import (
	"context"
	"errors"
	"fmt"

	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ValidateReferences reports a's KeycapSetID if it doesn't name one of
// ownerID's keycap sets. A set owned by someone else reads as missing, as
// in [buildrefs.ValidateReferences].
func ValidateReferences(
	ctx context.Context, ownerID string, a repository.Artisan, keycapSetRepo repository.KeycapSetRepository,
) ([]buildrefs.FieldError, error) {
	if a.KeycapSetID == nil {
		return nil, nil
	}

	_, err := keycapSetRepo.Get(ctx, ownerID, *a.KeycapSetID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return []buildrefs.FieldError{{
			Field: "keycap_set_id", Value: *a.KeycapSetID,
			Reason: "does not reference a keycap set in your collection",
		}}, nil
	case err != nil:
		return nil, fmt.Errorf("checking keycap set %q: %w", *a.KeycapSetID, err)
	}

	return nil, nil
}
