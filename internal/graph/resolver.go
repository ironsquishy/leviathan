// Package graph is Leviathan's GraphQL API. Resolvers stay thin: they
// translate between GraphQL types and the service layer, nothing more.
package graph

//go:generate go tool gqlgen generate

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/ironsquishy/leviathan/internal/graph/model"
	"github.com/ironsquishy/leviathan/internal/service"
)

// userLister is what the resolvers need from the user service.
type userLister interface {
	List(ctx context.Context) ([]service.User, error)
}

// serverService is what the resolvers need from the game server service.
type serverService interface {
	List(ctx context.Context) ([]service.Server, error)
	Start(ctx context.Context, id int64) (service.Server, error)
	Stop(ctx context.Context, id int64) (service.Server, error)
}

// Resolver holds the dependencies every resolver can use.
type Resolver struct {
	Users   userLister
	Servers serverService
}

// errInvalidID is returned for an ID that isn't a positive number.
var errInvalidID = errors.New("invalid id")

// parseID turns a GraphQL ID (always a string) into a database id.
func parseID(id string) (int64, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n <= 0 {
		return 0, errInvalidID
	}

	return n, nil
}

// toModelUser converts a service.User into the GraphQL User type.
func toModelUser(u service.User) *model.User {
	return &model.User{
		ID:        strconv.FormatInt(u.ID, 10),
		Username:  u.Username,
		CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}
}

// toModelServer converts a service.Server into the GraphQL GameServer type.
// The status strings are the same on both sides, so a conversion is enough;
// TestStatusValues checks every one is a valid GraphQL enum value.
func toModelServer(s service.Server) *model.GameServer {
	ports := make([]*model.Port, 0, len(s.Ports))

	for _, p := range s.Ports {
		ports = append(ports, &model.Port{HostPort: p.HostPort, ContainerPort: p.ContainerPort, Protocol: p.Protocol})
	}

	return &model.GameServer{
		ID:        strconv.FormatInt(s.ID, 10),
		Name:      s.Name,
		Game:      s.Game,
		Status:    model.ServerStatus(s.Status),
		Ports:     ports,
		CreatedAt: s.CreatedAt.Format(time.RFC3339),
	}
}
