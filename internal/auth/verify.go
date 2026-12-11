package auth

import (
	"context"
	"fmt"
	"slices"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Claims holds a verified token's claims.
type Claims struct {
	Subject string
}

type verifiedToken interface {
	audience() []string
	subject() string
}

type oidcToken struct{ *oidc.IDToken }

func (t oidcToken) audience() []string { return t.Audience }
func (t oidcToken) subject() string    { return t.Subject }

// tokenVerifier is the part of *oidc.IDTokenVerifier that Verifier uses, so
// tests can mock it.
type tokenVerifier interface {
	Verify(ctx context.Context, rawIDToken string) (*oidc.IDToken, error)
}

// Verifier verifies raw JWTs issued by a single OIDC provider.
type Verifier struct {
	verifier tokenVerifier
	audience string
}

// NewVerifier runs OIDC discovery against issuerURL. It skips go-oidc's
// client ID check, which needs aud to equal one value, because the IdP's aud
// can hold several; [Verifier.VerifyToken] checks that it contains audience.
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

// VerifyToken checks rawToken's signature, expiry and issuer, and that its aud
// claim contains the verifier's audience.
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

func (v *Verifier) checkAudience(token verifiedToken) error {
	aud := token.audience()
	if !slices.Contains(aud, v.audience) {
		return fmt.Errorf("expected audience %q, got %v", v.audience, aud)
	}

	return nil
}
