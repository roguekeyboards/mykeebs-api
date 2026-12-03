package api

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
)

// ArtisansClient calls the /v1/users/{userId}/artisans routes.
type ArtisansClient struct {
	client *Client
}

// NewArtisansClient returns a ready-to-use ArtisansClient.
func NewArtisansClient() *ArtisansClient {
	return &ArtisansClient{client: NewClient()}
}

// List calls GET /v1/users/{ownerID}/artisans with the given bearer token
// (empty for an anonymous request). The caller owns closing resp.Body.
func (c *ArtisansClient) List(ctx context.Context, ownerID, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/artisans", token, nil)
}

// ListByKeycapSet is List with the keycap_set_id filter.
func (c *ArtisansClient) ListByKeycapSet(ctx context.Context, ownerID, keycapSetID, token string) (*http.Response, error) {
	query := url.Values{"keycap_set_id": {keycapSetID}}
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/artisans?"+query.Encode(), token, nil)
}

// Get calls GET /v1/users/{ownerID}/artisans/{id}. The caller owns closing
// resp.Body.
func (c *ArtisansClient) Get(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/artisans/"+id, token, nil)
}

// Create calls POST /v1/users/{ownerID}/artisans with body as the raw JSON
// request body. The caller owns closing resp.Body.
func (c *ArtisansClient) Create(ctx context.Context, ownerID, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/artisans", token, bytes.NewBufferString(body))
}

// Update calls PUT /v1/users/{ownerID}/artisans/{id} with body as the raw
// JSON request body. The caller owns closing resp.Body.
func (c *ArtisansClient) Update(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/artisans/"+id, token, bytes.NewBufferString(body))
}

// Delete calls DELETE /v1/users/{ownerID}/artisans/{id}, with on_delete
// when non-empty. The caller owns closing resp.Body.
func (c *ArtisansClient) Delete(ctx context.Context, ownerID, id, token, onDelete string) (*http.Response, error) {
	path := "/v1/users/" + ownerID + "/artisans/" + id
	if onDelete != "" {
		path += "?" + url.Values{"on_delete": []string{onDelete}}.Encode()
	}
	return c.client.Do(ctx, http.MethodDelete, path, token, nil)
}

// SetImage calls POST /v1/users/{ownerID}/artisans/{id}/image with body as
// the raw JSON request body. The caller owns closing resp.Body.
func (c *ArtisansClient) SetImage(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/artisans/"+id+"/image", token, bytes.NewBufferString(body))
}

// DeleteImage calls DELETE /v1/users/{ownerID}/artisans/{id}/image. The
// caller owns closing resp.Body.
func (c *ArtisansClient) DeleteImage(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/artisans/"+id+"/image", token, nil)
}
