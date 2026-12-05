package authz

import (
	"context"
	"slices"

	apictx "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
)

// ReadableVisibilities reports which visibility tiers the caller identified
// by ctx (anonymous if no user ID is set) may read in ownerID's collection:
//
//   - ownerID == caller's subject: all tiers (it's their own collection).
//   - no caller (anonymous): public only.
//   - caller present but ownerID differs: public + authenticated.
func ReadableVisibilities(ctx context.Context, ownerID string) []repository.Visibility {
	subject, _ := apictx.UserID(ctx)
	if subject != "" && subject == ownerID {
		return []repository.Visibility{
			repository.VisibilityPublic,
			repository.VisibilityAuthenticated,
			repository.VisibilityPrivate,
		}
	}

	if subject == "" {
		return []repository.Visibility{repository.VisibilityPublic}
	}

	return []repository.Visibility{
		repository.VisibilityPublic,
		repository.VisibilityAuthenticated,
	}
}

// IsOwner reports whether the caller identified by ctx is ownerID.
func IsOwner(ctx context.Context, ownerID string) bool {
	subject, _ := apictx.UserID(ctx)
	return subject != "" && subject == ownerID
}

// CanReadVisibility reports whether visibility is in [ReadableVisibilities]
// for the caller and ownerID.
func CanReadVisibility(ctx context.Context, ownerID string, visibility repository.Visibility) bool {
	return slices.Contains(ReadableVisibilities(ctx, ownerID), visibility)
}
