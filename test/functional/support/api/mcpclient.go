package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	. "github.com/onsi/ginkgo/v2" //nolint:staticcheck,revive // Ginkgo's dot-import convention, matching every spec file
	. "github.com/onsi/gomega"    //nolint:staticcheck,revive // ditto

	"github.com/roguekeyboards/mykeebs-api/test/functional/support"
)

// MCPClient speaks MCP over the streamable-HTTP transport.
type MCPClient struct {
	client   *mcp.Client
	endpoint string
	rt       http.RoundTripper
}

// NewMCPClient returns a client targeting endpoint (e.g. "http://host/mcp").
// authToken, if non-empty, is sent as a Bearer token on every request.
func NewMCPClient(endpoint, authToken string) *MCPClient {
	return &MCPClient{
		client:   mcp.NewClient(&mcp.Implementation{Name: "mykeebs-api-functional-test", Version: "1.0"}, nil),
		endpoint: endpoint,
		rt:       bearerTokenTransport{token: authToken},
	}
}

// CallTool opens a session and calls the named tool. A rejected bearer
// token is an HTTP 401, so it returns as an error, not a result.
func (c *MCPClient) CallTool(ctx context.Context, name string, arguments map[string]any) (*mcp.CallToolResult, error) {
	transport := &mcp.StreamableClientTransport{
		Endpoint:   c.endpoint,
		HTTPClient: &http.Client{Transport: c.rt},
	}

	session, err := c.client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connecting: %w", err)
	}
	defer func() { _ = session.Close() }()

	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		return nil, fmt.Errorf("calling %s: %w", name, err)
	}
	return result, nil
}

// NewAuthenticatedMCPClient mints a fresh identity and returns an MCPClient
// authenticated as it, plus its subject.
func NewAuthenticatedMCPClient(ctx context.Context) (client *MCPClient, ownerID string) {
	GinkgoHelper()
	token, ownerID, err := NewAuthIdentity(ctx)
	Expect(err).NotTo(HaveOccurred())
	return NewMCPClient(support.BaseURL()+"/mcp", token), ownerID
}

// NewOtherUserID mints a fresh identity and returns its subject.
func NewOtherUserID(ctx context.Context) string {
	GinkgoHelper()
	_, otherID, err := NewAuthIdentity(ctx)
	Expect(err).NotTo(HaveOccurred())
	return otherID
}

type bearerTokenTransport struct {
	token string
}

func (t bearerTokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.token != "" {
		req = req.Clone(req.Context())
		req.Header.Set("Authorization", "Bearer "+t.token)
	}
	return http.DefaultTransport.RoundTrip(req)
}

// DecodeStructured decodes a tool result's structured content into a T.
func DecodeStructured[T any](result *mcp.CallToolResult) T {
	GinkgoHelper()

	raw, err := json.Marshal(result.StructuredContent)
	Expect(err).NotTo(HaveOccurred())

	var out T
	Expect(json.Unmarshal(raw, &out)).To(Succeed())

	return out
}

// Item is the id every listed item carries. Embed it in a list entry type
// to use IDsOf and FindByID.
type Item struct {
	ID string `json:"id"`
}

// ItemID returns the item's id.
func (i Item) ItemID() string {
	return i.ID
}

// IDsOf returns the id of each item, in order.
func IDsOf[T interface{ ItemID() string }](items []T) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ItemID())
	}

	return ids
}

// FindByID returns the item whose id is id, or nil.
func FindByID[T interface{ ItemID() string }](items []T, id string) *T {
	for i := range items {
		if items[i].ItemID() == id {
			return &items[i]
		}
	}

	return nil
}
