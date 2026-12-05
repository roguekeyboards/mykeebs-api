package mcp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/roguekeyboards/mykeebs-api/internal/artisanrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/deskmatrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/ecpartvalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/mcp/validate"
	"github.com/roguekeyboards/mykeebs-api/internal/profilevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
)

func fieldErrors[E any](fieldErrs []E, describe func(E) (field, reason string)) error {
	if len(fieldErrs) == 0 {
		return nil
	}

	reasons := make([]string, len(fieldErrs))
	for i, fe := range fieldErrs {
		field, reason := describe(fe)
		reasons[i] = field + ": " + reason
	}
	return errors.New(strings.Join(reasons, "; "))
}

func lookupErrors(fieldErrs []lookup.FieldError) error {
	return fieldErrors(fieldErrs, func(fe lookup.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func purchaseErrors(fieldErrs []purchasevalidate.FieldError) error {
	return fieldErrors(fieldErrs, func(fe purchasevalidate.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func splitErrors(fieldErrs []switchsplit.FieldError) error {
	return fieldErrors(fieldErrs, func(fe switchsplit.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func validateErrors(fieldErrs []validate.FieldError) error {
	return fieldErrors(fieldErrs, func(fe validate.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func refReason(value, reason string) string {
	if value == "" {
		return reason
	}
	return fmt.Sprintf("%q %s", value, reason)
}

func buildRefErrors(fieldErrs []buildrefs.FieldError) error {
	return fieldErrors(fieldErrs,
		func(fe buildrefs.FieldError) (string, string) { return fe.Field, refReason(fe.Value, fe.Reason) })
}

func artisanRefErrors(fieldErrs []artisanrefs.FieldError) error {
	return fieldErrors(fieldErrs,
		func(fe artisanrefs.FieldError) (string, string) { return fe.Field, refReason(fe.Value, fe.Reason) })
}

func deskmatRefErrors(fieldErrs []deskmatrefs.FieldError) error {
	return fieldErrors(fieldErrs,
		func(fe deskmatrefs.FieldError) (string, string) { return fe.Field, refReason(fe.Value, fe.Reason) })
}

func ecPartErrors(fieldErrs []ecpartvalidate.FieldError) error {
	return fieldErrors(fieldErrs, func(fe ecpartvalidate.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func profileErrors(fieldErrs []profilevalidate.FieldError) error {
	return fieldErrors(fieldErrs, func(fe profilevalidate.FieldError) (string, string) { return fe.Field, fe.Reason })
}
