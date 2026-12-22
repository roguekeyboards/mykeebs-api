package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// KeyboardsClient calls the /v1/users/{userId}/keyboards routes.
type KeyboardsClient struct {
	client *Client
}

// NewKeyboardsClient returns a ready-to-use KeyboardsClient.
func NewKeyboardsClient() *KeyboardsClient {
	return &KeyboardsClient{client: NewClient()}
}

// List calls GET /v1/users/{ownerID}/keyboards. A negative limit omits the
// limit query parameter.
func (c *KeyboardsClient) List(ctx context.Context, ownerID, token string, limit int) (*http.Response, error) {
	path := "/v1/users/" + ownerID + "/keyboards"
	if limit >= 0 {
		query := url.Values{"limit": []string{strconv.Itoa(limit)}}
		path += "?" + query.Encode()
	}

	return c.client.Do(ctx, http.MethodGet, path, token, nil)
}

// ListWithRawLimit is List with limit sent verbatim.
func (c *KeyboardsClient) ListWithRawLimit(ctx context.Context, ownerID, token, limit string) (*http.Response, error) {
	query := url.Values{"limit": []string{limit}}
	path := "/v1/users/" + ownerID + "/keyboards?" + query.Encode()

	return c.client.Do(ctx, http.MethodGet, path, token, nil)
}

// Get calls GET /v1/users/{ownerID}/keyboards/{keyboardId}.
func (c *KeyboardsClient) Get(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodGet, "/v1/users/"+ownerID+"/keyboards/"+id, token, nil)
}

// Create calls POST /v1/users/{ownerID}/keyboards.
func (c *KeyboardsClient) Create(ctx context.Context, ownerID, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/keyboards", token, bytes.NewBufferString(body))
}

// Update calls PUT /v1/users/{ownerID}/keyboards/{keyboardId}.
func (c *KeyboardsClient) Update(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/keyboards/"+id, token, bytes.NewBufferString(body))
}

// Delete calls DELETE /v1/users/{ownerID}/keyboards/{keyboardId}.
func (c *KeyboardsClient) Delete(ctx context.Context, ownerID, id, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/keyboards/"+id, token, nil)
}

// DeleteWithOnDelete is Delete, but appends an on_delete query parameter.
func (c *KeyboardsClient) DeleteWithOnDelete(ctx context.Context, ownerID, id, token, onDelete string) (*http.Response, error) {
	path := "/v1/users/" + ownerID + "/keyboards/" + id
	if onDelete != "" {
		path += "?" + url.Values{"on_delete": []string{onDelete}}.Encode()
	}
	return c.client.Do(ctx, http.MethodDelete, path, token, nil)
}

// AddImage calls POST /v1/users/{ownerID}/keyboards/{id}/images.
func (c *KeyboardsClient) AddImage(ctx context.Context, ownerID, id, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/keyboards/"+id+"/images", token, bytes.NewBufferString(body))
}

// ReorderImages calls PUT /v1/users/{ownerID}/keyboards/{id}/images.
func (c *KeyboardsClient) ReorderImages(ctx context.Context, ownerID, id, token string, imageIDs ...string) (*http.Response, error) {
	body, err := json.Marshal(map[string][]string{"image_ids": imageIDs})
	if err != nil {
		return nil, err
	}
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/keyboards/"+id+"/images", token, bytes.NewReader(body))
}

// DeleteImage calls DELETE /v1/users/{ownerID}/keyboards/{id}/images/{imageID}.
func (c *KeyboardsClient) DeleteImage(ctx context.Context, ownerID, id, imageID, token string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodDelete, "/v1/users/"+ownerID+"/keyboards/"+id+"/images/"+imageID, token, nil)
}

// CreatePart calls POST /v1/users/{ownerID}/keyboards/{id}/{kind}, where
// kind is "plates" or "pcbs".
func (c *KeyboardsClient) CreatePart(ctx context.Context, ownerID, id, kind, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPost, "/v1/users/"+ownerID+"/keyboards/"+id+"/"+kind, token, bytes.NewBufferString(body))
}

// UpdatePart calls PUT /v1/users/{ownerID}/keyboards/{id}/{kind}/{partID}.
func (c *KeyboardsClient) UpdatePart(ctx context.Context, ownerID, id, kind, partID, token, body string) (*http.Response, error) {
	return c.client.Do(ctx, http.MethodPut, "/v1/users/"+ownerID+"/keyboards/"+id+"/"+kind+"/"+partID, token, bytes.NewBufferString(body))
}

// DeletePart calls DELETE /v1/users/{ownerID}/keyboards/{id}/{kind}/{partID},
// appending on_delete when it's non-empty.
func (c *KeyboardsClient) DeletePart(ctx context.Context, ownerID, id, kind, partID, token, onDelete string) (*http.Response, error) {
	path := "/v1/users/" + ownerID + "/keyboards/" + id + "/" + kind + "/" + partID
	if onDelete != "" {
		path += "?" + url.Values{"on_delete": []string{onDelete}}.Encode()
	}
	return c.client.Do(ctx, http.MethodDelete, path, token, nil)
}
