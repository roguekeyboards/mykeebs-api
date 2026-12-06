package api

import (
	"context"
	"net/http"
)

// LookupsClient calls the /v1/lookups routes.
type LookupsClient struct {
	client *Client
}

// NewLookupsClient returns a ready-to-use LookupsClient.
func NewLookupsClient() *LookupsClient {
	return &LookupsClient{client: NewClient()}
}

// ListCategories calls GET /v1/lookups.
func (c *LookupsClient) ListCategories(ctx context.Context) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/lookups", "", nil)
}

// GetCategory calls GET /v1/lookups/{category}.
func (c *LookupsClient) GetCategory(ctx context.Context, category string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/lookups/"+category, "", nil)
}
