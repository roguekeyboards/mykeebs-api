package middleware

import (
	"encoding/json"
	"net/http"
)

// authorizerRequestContext is the part of the X-Amzn-Request-Context header
// aws-lambda-web-adapter forwards that this package reads. Full shape:
// https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
type authorizerRequestContext struct {
	Authorizer struct {
		JWT struct {
			Claims map[string]string `json:"claims"`
		} `json:"jwt"`
	} `json:"authorizer"`
}

// authorizerSubject returns the "sub" claim API Gateway's JWT authorizer
// verified, or false if the header or claim is missing.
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
