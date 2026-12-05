package middleware

import (
	"errors"
	"net/http"
	"runtime/debug"

	"github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
)

// Recover turns a panic into a 500 Problem response, unless a response has
// already started. It must run inside [Logging].
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(rec)
			}

			log.FromContext(r.Context()).Error("panic recovered", "panic", rec, "stack", string(debug.Stack()))

			if !headerWritten(w) {
				problem.Internal(w, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
