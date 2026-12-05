package middleware

import (
	"net/http"

	"github.com/roguekeyboards/mykeebs-api/internal/auth"
	ctxpkg "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	logpkg "github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/problem"
)

// OptionalAuth verifies the bearer token if one is present. A request with no
// token proceeds anonymously; an invalid token gets a 401.
func OptionalAuth(verifier *auth.Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken, ok := auth.BearerToken(r)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}

			authedReq, err := authenticate(r, verifier, rawToken)
			if err != nil {
				problem.Unauthorized(w, "invalid token")
				return
			}

			next.ServeHTTP(w, authedReq)
		})
	}
}

// RequireAuth verifies the bearer token in-process, answering a missing or
// invalid one with a 401 whose WWW-Authenticate header names the RFC 9728
// metadata URL built from metadataPath.
func RequireAuth(verifier *auth.Verifier, metadataPath string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken, ok := auth.BearerToken(r)
			if !ok {
				unauthorizedWithMetadata(w, r, metadataPath, "missing bearer token")
				return
			}

			authedReq, err := authenticate(r, verifier, rawToken)
			if err != nil {
				unauthorizedWithMetadata(w, r, metadataPath, "invalid token")
				return
			}

			next.ServeHTTP(w, authedReq)
		})
	}
}

func unauthorizedWithMetadata(w http.ResponseWriter, r *http.Request, metadataPath, detail string) {
	metadataURL := Origin(r) + metadataPath
	w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+metadataURL+`"`)
	problem.Unauthorized(w, detail)
}

// Origin returns the scheme://host the client sent r to, taking the scheme
// from X-Forwarded-Proto (default https).
func Origin(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// RequireAuthorizerIdentity puts the subject API Gateway's JWT authorizer
// verified on the request context. A request without one is a
// misconfiguration and gets a 500.
func RequireAuthorizerIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sub, ok := authorizerSubject(r)
		if !ok {
			logpkg.FromContext(r.Context()).Error("required-auth route reached with no verified identity from API Gateway authorizer")
			problem.Internal(w, "server misconfiguration")
			return
		}

		ctx := ctxpkg.WithUserID(r.Context(), sub)
		l := logpkg.WithUserID(logpkg.FromContext(ctx), sub)
		ctx = logpkg.WithLogger(ctx, l)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// authenticate verifies rawToken and returns r with its context updated to
// carry the verified caller's user ID and request-scoped logger.
func authenticate(r *http.Request, verifier *auth.Verifier, rawToken string) (*http.Request, error) {
	claims, err := verifier.VerifyToken(r.Context(), rawToken)
	if err != nil {
		logpkg.FromContext(r.Context()).Warn("token verification failed", logpkg.Error, err)
		return nil, err
	}

	ctx := ctxpkg.WithUserID(r.Context(), claims.Subject)
	l := logpkg.WithUserID(logpkg.FromContext(ctx), claims.Subject)
	ctx = logpkg.WithLogger(ctx, l)

	return r.WithContext(ctx), nil
}
