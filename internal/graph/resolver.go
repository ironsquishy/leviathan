// Package graph is Leviathan's GraphQL API. Resolvers stay thin: they
// translate between GraphQL types and the service layer, nothing more.
package graph

//go:generate go tool gqlgen generate

import (
	"context"

	"github.com/ironsquishy/leviathan/internal/service"
)

// userLister is what the resolvers need from the user service.
type userLister interface {
	List(ctx context.Context) ([]service.User, error)
}

// Resolver holds the dependencies every resolver can use.
type Resolver struct {
	Users userLister
}
