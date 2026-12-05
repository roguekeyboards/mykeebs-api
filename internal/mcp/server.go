package mcp

import (
	"context"
	"encoding/json"
	"net/http"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/roguekeyboards/mykeebs-api/internal/accountdelete"
	"github.com/roguekeyboards/mykeebs-api/internal/auth"
	ctxpkg "github.com/roguekeyboards/mykeebs-api/internal/ctx"
	logpkg "github.com/roguekeyboards/mykeebs-api/internal/log"
	"github.com/roguekeyboards/mykeebs-api/internal/middleware"
	"github.com/roguekeyboards/mykeebs-api/internal/repository"
	"github.com/roguekeyboards/mykeebs-api/internal/uploadlimit"
)

// Handlers holds the MCP endpoint and its RFC 9728 Protected Resource
// Metadata handler, for the router to mount.
type Handlers struct {
	Streamable       http.Handler
	MetadataPath     string
	RootMetadataPath string
	Metadata         http.Handler
}

// MetadataPath and RootMetadataPath both serve the RFC 9728 metadata
// document: discovery tries the endpoint-scoped path, then the origin root.
const (
	MetadataPath     = "/.well-known/oauth-protected-resource/mcp"
	RootMetadataPath = "/.well-known/oauth-protected-resource"
)

// New builds the MCP server. verifier authenticates every /mcp request,
// issuerURL is the issuer its metadata advertises, and version is
// advertised to clients on connect.
func New(
	switchRepo repository.SwitchRepository,
	switchImageStore repository.SwitchImageStore,
	ecPartRepo repository.ECPartRepository,
	ecPartImageStore repository.ECPartImageStore,
	deskmatRepo repository.DeskmatRepository,
	deskmatImageStore repository.DeskmatImageStore,
	artisanRepo repository.ArtisanRepository,
	artisanImageStore repository.ArtisanImageStore,
	keyboardRepo repository.KeyboardRepository,
	keyboardImageStore repository.KeyboardImageStore,
	keycapSetRepo repository.KeycapSetRepository,
	imageStore repository.KeycapKitImageStore,
	buildRepo repository.BuildRepository,
	buildImageStore repository.BuildImageStore,
	profileRepo repository.ProfileRepository,
	profileImageStore repository.ProfileImageStore,
	account accountdelete.Account,
	uploads *uploadlimit.Limiter,
	verifier *auth.Verifier,
	issuerURL, version string,
) Handlers {
	// No listChanged: the SDK's default advertises it, inviting clients to
	// open a subscriptions/listen POST the server holds open, and Lambda
	// buffers responses, so that POST can only end in a timeout. The tool
	// list never changes at runtime anyway.
	mcpServer := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "mykeebs-api", Version: version}, &sdkmcp.ServerOptions{
		Capabilities: &sdkmcp.ServerCapabilities{Tools: &sdkmcp.ToolCapabilities{}},
	})
	mcpServer.AddReceivingMiddleware(identityMiddleware())

	registerTools(mcpServer, switchRepo, switchImageStore, ecPartRepo, ecPartImageStore, deskmatRepo, deskmatImageStore, artisanRepo, artisanImageStore, keyboardRepo, keyboardImageStore, keycapSetRepo, imageStore, buildRepo, buildImageStore, profileRepo, profileImageStore, account, uploads)

	streamable := sdkmcp.NewStreamableHTTPHandler(
		func(*http.Request) *sdkmcp.Server { return mcpServer },
		&sdkmcp.StreamableHTTPOptions{
			Stateless: true,
			// aws-lambda-web-adapter proxies over 127.0.0.1 with the real
			// Host header, which DNS-rebinding protection rejects. That
			// attack needs a browser, not a Lambda proxy.
			DisableLocalhostProtection: true,
		},
	)

	return Handlers{
		Streamable:       middleware.RequireAuth(verifier, MetadataPath)(streamable),
		MetadataPath:     MetadataPath,
		RootMetadataPath: RootMetadataPath,
		Metadata:         metadataHandler(issuerURL),
	}
}

// identityMiddleware adds the caller's user ID to the request logger.
func identityMiddleware() sdkmcp.Middleware {
	return func(next sdkmcp.MethodHandler) sdkmcp.MethodHandler {
		return func(ctx context.Context, method string, req sdkmcp.Request) (sdkmcp.Result, error) {
			userID, ok := ctxpkg.UserID(ctx)
			if !ok {
				logpkg.FromContext(ctx).Error("MCP request reached tool dispatch with no verified identity on context")
				return nil, errNoCaller
			}

			ctx = logpkg.WithLogger(ctx, logpkg.WithUserID(logpkg.FromContext(ctx), userID))

			return next(ctx, method, req)
		}
	}
}

// ResourceURL is the MCP endpoint's URL as reached by r.
func ResourceURL(r *http.Request) string {
	return middleware.Origin(r) + "/mcp"
}

// metadataHandler builds the "resource" field from the request: passing
// the API's domain to this function in template.yaml would be a circular
// dependency.
func metadataHandler(issuerURL string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		metadata := oauthex.ProtectedResourceMetadata{
			Resource:             ResourceURL(r),
			AuthorizationServers: []string{issuerURL},
			ScopesSupported:      []string{"openid", "email", "profile", "offline_access"},
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(metadata)
	})
}
