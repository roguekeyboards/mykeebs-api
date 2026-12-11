package middleware

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	logpkg "github.com/roguekeyboards/mykeebs-api/internal/log"
)

// Logging puts a request-scoped logger carrying a new request ID on the
// context, and logs the request's start and its end with status and duration.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := uuid.NewString()
		l := logpkg.WithRequestID(logpkg.New(), requestID)
		ctx := logpkg.WithLogger(r.Context(), l)
		r = r.WithContext(ctx)

		l.Info("request started", "method", r.Method, "path", r.URL.Path)

		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		l.Info("request finished",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.written {
		return
	}
	r.written = true
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// headerWritten reports true only for the *statusRecorder Logging installs.
func headerWritten(w http.ResponseWriter) bool {
	rec, ok := w.(*statusRecorder)
	return ok && rec.written
}
