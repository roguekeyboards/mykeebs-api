package mcp

import (
	"errors"
	"strings"

	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
)

// splitErrors joins a split's rule violations into one tool error, or
// returns nil if there are none.
func splitErrors(fieldErrs []switchsplit.FieldError) error {
	if len(fieldErrs) == 0 {
		return nil
	}

	reasons := make([]string, len(fieldErrs))
	for i, fe := range fieldErrs {
		reasons[i] = fe.Field + ": " + fe.Reason
	}
	return errors.New(strings.Join(reasons, "; "))
}
