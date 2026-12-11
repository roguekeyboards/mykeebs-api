package repository

// Visibility is who may read an item. Only its owner may write it, whatever
// its visibility.
type Visibility string

const (
	// VisibilityPublic items are readable with no authentication at all.
	VisibilityPublic Visibility = "public"
	// VisibilityAuthenticated items are readable by any signed-in user,
	// but not anonymous callers.
	VisibilityAuthenticated Visibility = "authenticated"
	// VisibilityPrivate items are readable only by their owner.
	VisibilityPrivate Visibility = "private"
)

// Valid reports whether v is a defined visibility.
func (v Visibility) Valid() bool {
	switch v {
	case VisibilityPublic, VisibilityAuthenticated, VisibilityPrivate:
		return true
	default:
		return false
	}
}
