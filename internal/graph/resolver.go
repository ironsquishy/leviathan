// Package graph is Leviathan's GraphQL API. Resolvers stay thin: they
// translate between GraphQL types and the service layer, nothing more.
package graph

//go:generate go tool gqlgen generate

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/graph/model"
	"github.com/ironsquishy/leviathan/internal/hoststats"
	"github.com/ironsquishy/leviathan/internal/service"
	"github.com/ironsquishy/leviathan/internal/store"
)

// userService is what the resolvers need from the user service.
type userService interface {
	List(ctx context.Context) ([]service.User, error)
	SetRole(ctx context.Context, id int64, role service.Role) (service.User, error)
	Create(ctx context.Context, username string, role service.Role) (service.NewAccount, error)
	ResetPassphrase(ctx context.Context, id int64) (service.NewAccount, error)
	Delete(ctx context.Context, id int64) error
	ChangePassphrase(ctx context.Context, current, next string) error
}

// serverService is what the resolvers need from the game server service.
type serverService interface {
	List(ctx context.Context) ([]service.Server, error)
	Start(ctx context.Context, id int64) (service.Server, error)
	Stop(ctx context.Context, id int64) (service.Server, error)
	Create(ctx context.Context, in service.CreateInput) (service.Server, error)
	UpdateSettings(ctx context.Context, id int64, changes map[string]string) (service.Server, error)
	UpdateLimits(ctx context.Context, id int64, limits store.Limits) (service.Server, error)
	Mods(ctx context.Context, id int64) ([]service.ModFile, error)
	DeleteMod(ctx context.Context, id int64, name string) error
	Delete(ctx context.Context, id int64, deleteData bool) error
	Logs(ctx context.Context, id int64, tail int) (<-chan string, error)
	SendCommand(ctx context.Context, id int64, command string) (string, error)
	Stats(ctx context.Context, id int64) (<-chan docker.Stats, error)
}

// auditService is what the resolvers need from the audit log.
type auditService interface {
	List(ctx context.Context, f service.AuditFilter) ([]service.AuditEvent, error)
}

// twoFactorService is what the resolvers need for two-factor login.
type twoFactorService interface {
	Status(ctx context.Context) (service.TwoFactorStatus, error)
	Begin(ctx context.Context, passphrase string) (service.TwoFactorSetup, error)
	Confirm(ctx context.Context, code string) ([]string, error)
	Disable(ctx context.Context, passphrase, code string) error
}

// hostService is what the resolvers need for the machine's stats.
type hostService interface {
	Stats(ctx context.Context) (hoststats.Sample, error)
	History(ctx context.Context) ([]hoststats.Sample, error)
	Watch(ctx context.Context) (<-chan hoststats.Sample, error)
}

// historyService is what the resolvers need for the charts.
type historyService interface {
	Host(ctx context.Context, r service.ChartRange) ([]store.HostPoint, error)
	Server(ctx context.Context, id int64, r service.ChartRange) ([]store.ServerPoint, error)
}

// Resolver holds the dependencies every resolver can use.
type Resolver struct {
	Users   userService
	Servers serverService
	Audit   auditService

	TwoFactor twoFactorService
	Host      hostService
	History   historyService

	// PublicAddress is the config's public_address, or "" when not set.
	PublicAddress string
}

// errInvalidID is returned for an ID that isn't a positive number.
var errInvalidID = errors.New("invalid id")

// mapStream returns a channel with every value from in, converted. It's
// for subscriptions: the service sends its own type, gqlgen needs the
// GraphQL one. It ends when in closes or ctx is cancelled.
func mapStream[In, Out any](ctx context.Context, in <-chan In, convert func(In) Out) <-chan Out {
	out := make(chan Out)
	go func() {
		defer close(out)
		for {
			select {
			case v, open := <-in:
				if !open {
					return
				}
				select {
				case out <- convert(v):
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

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
		ID:          strconv.FormatInt(u.ID, 10),
		Username:    u.Username,
		Role:        model.Role(u.Role),
		Permissions: permissionStrings(u.Role.Permissions()),
		CreatedAt:   u.CreatedAt.Format(time.RFC3339),
	}
}

// toModelAccount converts a new account and its one-time passphrase.
func toModelAccount(a service.NewAccount) *model.NewAccount {
	return &model.NewAccount{User: toModelUser(a.User), Passphrase: a.Passphrase}
}

// permissionStrings converts permissions to plain strings for GraphQL.
func permissionStrings(perms []service.Permission) []string {
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		out = append(out, string(p))
	}
	return out
}

// toModelServer converts a service.Server into the GraphQL GameServer type.
// The status strings are the same on both sides, so a conversion is enough;
// TestStatusValues checks every one is a valid GraphQL enum value.
func toModelServer(s service.Server) *model.GameServer {
	ports := make([]*model.Port, 0, len(s.Ports))

	for _, p := range s.Ports {
		ports = append(ports, &model.Port{HostPort: p.HostPort, ContainerPort: p.ContainerPort, Protocol: p.Protocol})
	}

	// Map iteration order is random, so sort keys for a stable response.
	keys := slices.Sorted(maps.Keys(s.Settings))
	settings := make([]*model.SettingValue, 0, len(keys))
	for _, k := range keys {
		settings = append(settings, &model.SettingValue{Key: k, Value: s.Settings[k]})
	}

	return &model.GameServer{
		ID:        strconv.FormatInt(s.ID, 10),
		Name:      s.Name,
		Game:      s.Game,
		Status:    model.ServerStatus(s.Status),
		Ports:     ports,
		Settings:  settings,
		Limits:    toModelLimits(s.Limits),
		CreatedAt: s.CreatedAt.Format(time.RFC3339),
	}
}

// toModelLimits converts limits, where 0 means none, into the GraphQL type,
// where null does.
func toModelLimits(l store.Limits) *model.Limits {
	var out model.Limits
	if l.MemoryMB != 0 {
		out.MemoryMb = new(int(l.MemoryMB))
	}
	if l.CPUCores != 0 {
		out.CPUCores = new(l.CPUCores)
	}
	return &out
}

// fromLimitsInput is the way back. in is nil when it was left out.
func fromLimitsInput(in *model.LimitsInput) store.Limits {
	var out store.Limits
	if in == nil {
		return out
	}
	if in.MemoryMb != nil {
		out.MemoryMB = int64(*in.MemoryMb)
	}
	if in.CPUCores != nil {
		out.CPUCores = *in.CPUCores
	}
	return out
}

// toModelGame converts a game template into the GraphQL Game type.
func toModelGame(t games.Template) *model.Game {
	settings := make([]*model.GameSetting, 0, len(t.Settings))

	for _, s := range t.Settings {
		gs := &model.GameSetting{
			Key:      s.Key,
			Label:    s.Label,
			Help:     s.Help,
			Type:     model.SettingType(s.Type),
			Default:  s.Default,
			Required: s.Required,
			Secret:   s.Secret,
			Accept:   s.Accept,
			Options:  s.Options,
		}
		if gs.Options == nil {
			gs.Options = []string{} // GraphQL list is non-null
		}
		if s.Type == games.TypeInt {
			gs.Min, gs.Max = &s.Min, &s.Max
		}
		settings = append(settings, gs)
	}
	return &model.Game{
		Key:        t.Key,
		Name:       t.Name,
		HasConsole: len(t.Console) > 0,
		HasMods:    t.ModsPath != "",
		ModsHelp:   t.ModsHelp,
		Settings:   settings,
	}
}

// toModelServerStats converts one measurement of a game server.
func toModelServerStats(s docker.Stats) *model.ServerStats {
	out := &model.ServerStats{
		At:              s.At.UTC().Format(time.RFC3339),
		CPUCores:        s.CPUCores,
		MemoryUsed:      float64(s.MemoryUsed),
		NetworkReceived: s.NetReceived,
		NetworkSent:     s.NetSent,
		DiskRead:        s.DiskRead,
		DiskWritten:     s.DiskWritten,
	}
	if s.MemoryLimit != 0 {
		out.MemoryLimit = new(float64(s.MemoryLimit))
	}
	return out
}

// toModelHostStats converts a sample of the machine for GraphQL.
func toModelHostStats(s hoststats.Sample) *model.HostStats {
	return &model.HostStats{
		At:              s.At.UTC().Format(time.RFC3339),
		CPUPercent:      s.CPUPercent,
		CPUCount:        s.CPUCount,
		Load1:           s.Load1,
		Load5:           s.Load5,
		Load15:          s.Load15,
		MemoryTotal:     float64(s.MemoryTotal),
		MemoryUsed:      float64(s.MemoryUsed),
		SwapTotal:       float64(s.SwapTotal),
		SwapUsed:        float64(s.SwapUsed),
		DiskTotal:       float64(s.DiskTotal),
		DiskUsed:        float64(s.DiskUsed),
		DiskFree:        float64(s.DiskFree),
		NetworkReceived: s.NetReceived,
		NetworkSent:     s.NetSent,
		UptimeSeconds:   int(s.Uptime.Seconds()),
	}
}

// settingsMap turns GraphQL key/value pairs into a map, rejecting a key
// that appears twice (a map would silently keep only the last one).
func settingsMap(in []*model.SettingInput) (map[string]string, error) {
	out := make(map[string]string, len(in))
	for _, s := range in {
		if _, dup := out[s.Key]; dup {
			return nil, fmt.Errorf("setting %q given twice", s.Key)
		}
		out[s.Key] = s.Value
	}
	return out, nil
}

// toModelHostPoint converts one point of the machine's chart.
func toModelHostPoint(p store.HostPoint) *model.HostChartPoint {
	return &model.HostChartPoint{
		At:              p.At.Format(time.RFC3339),
		CPUPercent:      p.CPUPercent,
		CPUPeak:         p.CPUPeak,
		Load1:           p.Load1,
		MemoryUsed:      p.MemoryUsed,
		DiskUsed:        p.DiskUsed,
		NetworkReceived: p.NetReceived,
		NetworkSent:     p.NetSent,
	}
}

// toModelServerPoint converts one point of a game server's chart.
func toModelServerPoint(p store.ServerPoint) *model.ServerChartPoint {
	return &model.ServerChartPoint{
		At:              p.At.Format(time.RFC3339),
		CPUCores:        p.CPUCores,
		CPUPeak:         p.CPUPeak,
		MemoryUsed:      p.MemoryUsed,
		NetworkReceived: p.NetReceived,
		NetworkSent:     p.NetSent,
		DiskRead:        p.DiskRead,
		DiskWritten:     p.DiskWritten,
	}
}
