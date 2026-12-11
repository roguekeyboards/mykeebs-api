package middleware

import (
	"encoding/json"
	"net/http"
)

// authorizerRequestContext is the part of the X-Amzn-Request-Context header,
// forwarded by aws-lambda-web-adapter, that this package reads.
type authorizerRequestContext struct {
	Authorizer struct {
		JWT struct {
			Claims map[string]string `json:"claims"`
		} `json:"jwt"`
	} `json:"authorizer"`
}

func authorizerSubject(r *http.Request) (string, bool) {
	raw := r.Header.Get("X-Amzn-Request-Context")
	if raw == "" {
		return "", false
	}

	var rc authorizerRequestContext
	if err := json.Unmarshal([]byte(raw), &rc); err != nil {
		return "", false
	}

	sub, ok := rc.Authorizer.JWT.Claims["sub"]
	if !ok || sub == "" {
		return "", false
	}
	return sub, true
}
