package api

import (
	"bytes"
	"context"
	"net/http"
)

// DeskmatsClient calls the /v1/users/{userId}/deskmats routes.
type DeskmatsClient struct {
	client *Client
}

// NewDeskmatsClient returns a ready-to-use DeskmatsClient.
func NewDeskmatsClient() *DeskmatsClient {
	return &DeskmatsClient{client: NewClient()}
}

// List calls GET /v1/users/{ownerID}/deskmats with the given bearer token
// (empty for an anonymous request). The caller owns closing resp.Body.
func (c *DeskmatsClient) List(ctx context.Context, ownerID, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/deskmats", token, nil)
}

// Get calls GET /v1/users/{ownerID}/deskmats/{id}. The caller owns closing
// resp.Body.
func (c *DeskmatsClient) Get(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/deskmats/"+id, token, nil)
}

// Create calls POST /v1/users/{ownerID}/deskmats with body as the raw JSON
// request body. The caller owns closing resp.Body.
func (c *DeskmatsClient) Create(ctx context.Context, ownerID, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/deskmats", token, bytes.NewBufferString(body))
}

// Update calls PUT /v1/users/{ownerID}/deskmats/{id} with body as the raw
// JSON request body. The caller owns closing resp.Body.
func (c *DeskmatsClient) Update(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/deskmats/"+id, token, bytes.NewBufferString(body))
}

// Delete calls DELETE /v1/users/{ownerID}/deskmats/{id}. The caller owns
// closing resp.Body.
func (c *DeskmatsClient) Delete(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/deskmats/"+id, token, nil)
}

// AddImage calls POST /v1/users/{ownerID}/deskmats/{id}/images with body as
// the raw JSON request body. The caller owns closing resp.Body.
func (c *DeskmatsClient) AddImage(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/deskmats/"+id+"/images", token, bytes.NewBufferString(body))
}

// DeleteImage calls DELETE /v1/users/{ownerID}/deskmats/{id}/images/{imageID}.
// The caller owns closing resp.Body.
func (c *DeskmatsClient) DeleteImage(ctx context.Context, ownerID, id, imageID, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/deskmats/"+id+"/images/"+imageID, token, nil)
}
