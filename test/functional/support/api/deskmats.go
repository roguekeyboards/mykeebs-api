package api

import (
	"bytes"
	"context"
	"encoding/json"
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

// List calls GET /v1/users/{ownerID}/deskmats.
func (c *DeskmatsClient) List(ctx context.Context, ownerID, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/deskmats", token, nil)
}

// Get calls GET /v1/users/{ownerID}/deskmats/{id}.
func (c *DeskmatsClient) Get(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/deskmats/"+id, token, nil)
}

// Create calls POST /v1/users/{ownerID}/deskmats.
func (c *DeskmatsClient) Create(ctx context.Context, ownerID, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/deskmats", token, bytes.NewBufferString(body))
}

// Update calls PUT /v1/users/{ownerID}/deskmats/{id}.
func (c *DeskmatsClient) Update(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/deskmats/"+id, token, bytes.NewBufferString(body))
}

// Delete calls DELETE /v1/users/{ownerID}/deskmats/{id}.
func (c *DeskmatsClient) Delete(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/deskmats/"+id, token, nil)
}

// AddImage calls POST /v1/users/{ownerID}/deskmats/{id}/images.
func (c *DeskmatsClient) AddImage(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/deskmats/"+id+"/images", token, bytes.NewBufferString(body))
}

// ReorderImages calls PUT /v1/users/{ownerID}/deskmats/{id}/images.
func (c *DeskmatsClient) ReorderImages(ctx context.Context, ownerID, id, token string, imageIDs ...string) (*http.Response, error) {
	body, err := json.Marshal(map[string][]string{"image_ids": imageIDs})
	if err != nil {
		return nil, err
	}
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/deskmats/"+id+"/images", token, bytes.NewReader(body))
}

// DeleteImage calls DELETE /v1/users/{ownerID}/deskmats/{id}/images/{imageID}.
func (c *DeskmatsClient) DeleteImage(ctx context.Context, ownerID, id, imageID, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/deskmats/"+id+"/images/"+imageID, token, nil)
}
