package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/repoapi"
)

// ListLookups returns the category names only; see [GetLookup] for their
// values.
func ListLookups(w http.ResponseWriter, r *http.Request) {
	names := lookup.ListCategoryNames(r.Context())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(names)
}

// GetLookup returns the {category} lookup's values.
func GetLookup(w http.ResponseWriter, r *http.Request) {
	category := r.PathValue("category")

	l, ok := lookup.GetCategory(r.Context(), lookup.Category(category))
	if !ok {
		problem.NotFound(w, "resource not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(repoapi.Lookup{}.ToAPI(l))
}
