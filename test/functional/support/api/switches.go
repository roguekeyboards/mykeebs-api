package api

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// SwitchesClient calls the /v1/users/{userId}/switches routes.
type SwitchesClient struct {
	client *Client
}

// NewSwitchesClient returns a ready-to-use SwitchesClient.
func NewSwitchesClient() *SwitchesClient {
	return &SwitchesClient{client: NewClient()}
}

// List calls GET /v1/users/{ownerID}/switches. limit, if >= 0, is sent as
// the limit query parameter; a negative limit omits it entirely, letting the
// server apply its default.
func (c *SwitchesClient) List(ctx context.Context, ownerID, token string, limit int) (*http.Response, error) {
	path := "/v1/users/" + ownerID + "/switches"
	if limit >= 0 {
		query := url.Values{"limit": []string{strconv.Itoa(limit)}}
		path += "?" + query.Encode()
	}

	return c.client.Do(ctx, http.MethodGet, path, token, nil)
}

// ListWithRawLimit is List with limit sent verbatim.
func (c *SwitchesClient) ListWithRawLimit(ctx context.Context, ownerID, token, limit string) (*http.Response, error) {
	query := url.Values{"limit": []string{limit}}
	path := "/v1/users/" + ownerID + "/switches?" + query.Encode()

	return c.client.Do(ctx, http.MethodGet, path, token, nil)
}

// Get calls GET /v1/users/{ownerID}/switches/{switchId}.
func (c *SwitchesClient) Get(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/switches/"+id, token, nil)
}

// Create calls POST /v1/users/{ownerID}/switches with body as the raw JSON
// request body.
func (c *SwitchesClient) Create(ctx context.Context, ownerID, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/switches", token, bytes.NewBufferString(body))
}

// Update calls PUT /v1/users/{ownerID}/switches/{switchId} with body as the
// raw JSON request body.
func (c *SwitchesClient) Update(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/switches/"+id, token, bytes.NewBufferString(body))
}

// Delete calls DELETE /v1/users/{ownerID}/switches/{switchId}.
func (c *SwitchesClient) Delete(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/switches/"+id, token, nil)
}

// DeleteWithOnDelete is Delete, but appends an on_delete query parameter.
func (c *SwitchesClient) DeleteWithOnDelete(ctx context.Context, ownerID, id, token, onDelete string) (*http.Response, error) {
	path := "/v1/users/" + ownerID + "/switches/" + id
	if onDelete != "" {
		path += "?" + url.Values{"on_delete": []string{onDelete}}.Encode()
	}
	return c.client.Do(ctx, http.MethodDelete, path, token, nil)
}

// SetImage calls POST /v1/users/{ownerID}/switches/{id}/image with body as
// the raw JSON request body.
func (c *SwitchesClient) SetImage(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/switches/"+id+"/image", token, bytes.NewBufferString(body))
}

// DeleteImage calls DELETE /v1/users/{ownerID}/switches/{id}/image.
func (c *SwitchesClient) DeleteImage(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/switches/"+id+"/image", token, nil)
}

// Split calls POST /v1/users/{ownerID}/switches/{switchId}/split with body
// as the raw JSON request body.
func (c *SwitchesClient) Split(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/switches/"+id+"/split", token, bytes.NewBufferString(body))
}
