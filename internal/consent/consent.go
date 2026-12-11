// Package consent serves the IdP consent page at GET /authorize, which also
// handles OIDC logout requests, so MCP clients can authenticate standalone.
// The page itself is built in github.com/roguekeyboards/mykeebs-consent.
package consent

import (
	"log"
	"net/http"

	consentpage "github.com/roguekeyboards/mykeebs-consent"
)

// Handler serves the IdP consent, login and logout page. It exits the process
// if the page can't be rendered.
func Handler(idpConsentPublicToken, oidcIssuerBaseURL string) http.Handler {
	page, err := consentpage.Page(consentpage.Config{
		PublicToken:   idpConsentPublicToken,
		IssuerBaseURL: oidcIssuerBaseURL,
	})
	if err != nil {
		log.Fatalf("consent: rendering the page: %v", err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
}
