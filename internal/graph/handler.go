package graph

import (
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
)

// maxComplexity caps how expensive a single query may be, so one request
// can't ask for an enormous nested result.
const maxComplexity = 200

// Options controls how the GraphQL endpoint behaves.
type Options struct {
	// Dev turns on schema introspection and the browser playground.
	// Leave it off on anything reachable from the internet.
	Dev bool
}

// NewHandler returns the /graphql endpoint.
func NewHandler(r *Resolver, opts Options) http.Handler {
	srv := handler.New(NewExecutableSchema(Config{Resolvers: r}))

	// Subscriptions (live logs) use a WebSocket on GET /graphql. The
	// browser sends the session cookie with the upgrade request, so
	// withSession has already put the user in its context. The WebSocket
	// library rejects upgrades from other sites' pages by checking the
	// Origin header, so another site can't use a visitor's cookie.
	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
	})
	srv.AddTransport(transport.POST{})
	srv.Use(extension.FixedComplexityLimit(maxComplexity))

	if opts.Dev {
		srv.Use(extension.Introspection{})
	}
	return srv
}

// NewPlayground returns the in-browser GraphQL IDE, pointed at endpoint.
func NewPlayground(endpoint string) http.Handler {
	return playground.Handler("Leviathan GraphQL", endpoint)
}
