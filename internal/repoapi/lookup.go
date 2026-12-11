package repoapi

import (
	"github.com/roguekeyboards/mykeebs-api/internal/handlers/api"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
)

// Lookup maps lookup.Lookup to its wire representation.
type Lookup struct{}

// ToAPI maps a lookup.Lookup to its wire representation.
func (Lookup) ToAPI(l lookup.Lookup) api.Lookup {
	return api.Lookup{
		Category: string(l.Category),
		Values:   l.Values,
	}
}
