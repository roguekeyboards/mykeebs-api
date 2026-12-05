package handlers

import (
	"net/http"

	"github.com/roguekeyboards/mykeebs-api/internal/buildrefs"
	"github.com/roguekeyboards/mykeebs-api/internal/ecpartvalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/lookup"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
	"github.com/roguekeyboards/mykeebs-api/internal/profilevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/purchasevalidate"
	"github.com/roguekeyboards/mykeebs-api/internal/switchsplit"
)

func writeFieldErrors[E any](w http.ResponseWriter, detail string, fieldErrs []E, describe func(E) (field, reason string)) (ok bool) {
	if len(fieldErrs) == 0 {
		return true
	}

	invalidParams := make([]problem.InvalidParam, len(fieldErrs))
	for i, fe := range fieldErrs {
		field, reason := describe(fe)
		invalidParams[i] = problem.InvalidParam{Name: field, Reason: reason}
	}
	problem.ValidationFailed(w, detail, invalidParams)
	return false
}

func writeLookupErrors(w http.ResponseWriter, fieldErrs []lookup.FieldError) (ok bool) {
	return writeFieldErrors(w, "one or more fields are not approved lookup values", fieldErrs,
		func(fe lookup.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func writePurchaseErrors(w http.ResponseWriter, fieldErrs []purchasevalidate.FieldError) (ok bool) {
	return writeFieldErrors(w, "one or more fields are invalid", fieldErrs,
		func(fe purchasevalidate.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func writeReferenceErrors(w http.ResponseWriter, fieldErrs []buildrefs.FieldError) (ok bool) {
	return writeFieldErrors(w, "one or more fields do not reference resources in your collection", fieldErrs,
		func(fe buildrefs.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func writeECPartErrors(w http.ResponseWriter, fieldErrs []ecpartvalidate.FieldError) (ok bool) {
	return writeFieldErrors(w, "one or more fields are invalid", fieldErrs,
		func(fe ecpartvalidate.FieldError) (string, string) { return fe.Field, fe.Reason })
}

func writeProfileErrors(w http.ResponseWriter, fieldErrs []profilevalidate.FieldError) (ok bool) {
	return writeFieldErrors(w, "one or more fields are invalid", fieldErrs,
		func(fe profilevalidate.FieldError) (string, string) { return fe.Name, fe.Reason })
}

func writeSplitErrors(w http.ResponseWriter, fieldErrs []switchsplit.FieldError) (ok bool) {
	return writeFieldErrors(w, "the split breaks one or more rules", fieldErrs,
		func(fe switchsplit.FieldError) (string, string) { return fe.Field, fe.Reason })
}
