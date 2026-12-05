package auth

import (
	"context"
	"fmt"
	"slices"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Claims holds the subset of verified token claims the rest of the
// application cares about.
type Claims struct {
	Subject string
}

// verifiedToken is the subset of *oidc.IDToken's claims VerifyToken needs.
type verifiedToken interface {
	audience() []string
	subject() string
}

// oidcToken adapts *oidc.IDToken to verifiedToken.
type oidcToken struct{ *oidc.IDToken }

func (t oidcToken) audience() []string { return t.Audience }
func (t oidcToken) subject() string    { return t.Subject }

// tokenVerifier is the single method of *oidc.IDTokenVerifier that Verifier
// depends on. Depending on this interface rather than the concrete type lets
// tests inject a mock instead of standing up a real OIDC discovery/key set.
type tokenVerifier interface {
	Verify(ctx context.Context, rawIDToken string) (*oidc.IDToken, error)
}

// Verifier verifies raw JWTs issued by a single OIDC provider.
type Verifier struct {
	verifier tokenVerifier
	audience string
}

// NewVerifier constructs a Verifier for issuerURL via OIDC discovery.
// audience is the expected token audience (typically the IdP project ID -
// see checkAudience).
//
// The audience check itself is done by VerifyToken, not go-oidc's own
// Verify: go-oidc's built-in check (oidc.Config.ClientID) expects aud to
// match a single value exactly, but the IdP's tokens can carry aud as a
// multi-value array (e.g. [project_id, ...]) that must merely contain the
// expected value - see checkAudience's slices.Contains. SkipClientIDCheck
// is set here so go-oidc's own (incompatible) check is bypassed in favor
// of that.
func NewVerifier(ctx context.Context, issuerURL, audience string) (*Verifier, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, fmt.Errorf("auth: OIDC discovery failed: %w", err)
	}

	return &Verifier{
		verifier: provider.Verifier(&oidc.Config{SkipClientIDCheck: true}),
		audience: audience,
	}, nil
}

// NewVerifierForTesting returns a Verifier that verifies tokens with v.
func NewVerifierForTesting(v tokenVerifier, audience string) *Verifier {
	return &Verifier{verifier: v, audience: audience}
}

// VerifyToken verifies rawToken's signature, expiry, and issuer via the
// underlying tokenVerifier, then separately checks that its aud claim
// contains v.audience (see checkAudience). Returns the verified claims, or
// an error if the token or its audience is invalid.
func (v *Verifier) VerifyToken(ctx context.Context, rawToken string) (*Claims, error) {
	idToken, err := v.verifier.Verify(ctx, rawToken)
	if err != nil {
		return nil, fmt.Errorf("auth: verifying token: %w", err)
	}

	token := oidcToken{idToken}
	if err := v.checkAudience(token); err != nil {
		return nil, fmt.Errorf("auth: verifying token: %w", err)
	}

	return &Claims{Subject: token.subject()}, nil
}

// checkAudience rejects token unless its aud claim contains v.audience.
// aud is checked as a multi-value array rather than requiring an exact
// match, since some IdPs' tokens carry other values alongside the expected
// one (e.g. aud: [project_id, ...]) - see NewVerifier.
func (v *Verifier) checkAudience(token verifiedToken) error {
	aud := token.audience()
	if !slices.Contains(aud, v.audience) {
		return fmt.Errorf("expected audience %q, got %v", v.audience, aud)
	}

	return nil
}
