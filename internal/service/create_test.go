package service

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

// The fakes in servers_test.go only need to satisfy the interfaces here;
// the create tests below use a real store and createDocker instead.
var errNotUsed = errors.New("not used in this test")

func (fakeServerStore) CreateServer(context.Context, store.Server) (int64, error) {
	return 0, errNotUsed
}
func (fakeServerStore) SetContainerID(context.Context, int64, string) error { return errNotUsed }
func (fakeServerStore) DeleteServer(context.Context, int64) error           { return errNotUsed }

func (*fakeDocker) CreateContainer(context.Context, docker.ContainerSpec) (string, error) {
	return "", errNotUsed
}
func (*fakeDocker) RemoveContainer(context.Context, string) error { return errNotUsed }
func (*fakeDocker) PublishedPorts(context.Context) ([]docker.PortBinding, error) {
	return nil, errNotUsed
}

// acceptEULA is the setting every Minecraft server needs. A new map each
// time, so one test can't change another's.
func acceptEULA() map[string]string {
	return map[string]string{"eula": "true"}
}

// createDocker is a fake Docker for Create: it records the specs it was
// given and can be told to fail. Embedding *fakeDocker gives it the other
// methods; the two below replace fakeDocker's versions.
type createDocker struct {
	*fakeDocker
	createErr error
	removeErr error
	specs     []docker.ContainerSpec
	removed   []string // container IDs
	volumes   []string // removed volume names
	published []docker.PortBinding
}

// PublishedPorts makes the fake machine look like it runs other
// containers with these host ports.
func (d *createDocker) PublishedPorts(context.Context) ([]docker.PortBinding, error) {
	return d.published, nil
}

func (d *createDocker) CreateContainer(ctx context.Context, spec docker.ContainerSpec) (string, error) {
	if d.createErr != nil {
		return "", d.createErr
	}
	d.specs = append(d.specs, spec)
	id := "cid-" + spec.Name
	d.states[id] = "created"
	return id, nil
}

func (d *createDocker) RemoveContainer(ctx context.Context, id string) error {
	if d.removeErr != nil {
		return d.removeErr
	}
	d.removed = append(d.removed, id)
	delete(d.states, id)
	return nil
}

// newCreateTest returns a Servers service on a real temporary database.
func newCreateTest(t *testing.T) (*Servers, *createDocker, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	if _, err := st.CreateUser(context.Background(), "alice", "hash", "CAPTAIN"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	d := &createDocker{fakeDocker: &fakeDocker{states: map[string]string{}}}
	return NewServers(st, d), d, st
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		in      CreateInput
		wantErr error
	}{
		{name: "minecraft without the EULA", ctx: loggedIn(), in: CreateInput{Name: "mc", Game: "minecraft"}, wantErr: games.ErrInvalidSetting},
		{name: "minecraft with defaults", ctx: loggedIn(), in: CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}},
		{name: "valheim with password", ctx: loggedIn(), in: CreateInput{Name: "vh", Game: "valheim", Settings: map[string]string{"password": "hunter22"}}},
		{name: "zomboid with passwords", ctx: loggedIn(), in: CreateInput{Name: "pz", Game: "zomboid", Settings: map[string]string{"admin_password": "changeme1", "password": "friends"}}},
		{name: "bad name", ctx: loggedIn(), in: CreateInput{Name: "My Server!", Game: "minecraft", Settings: acceptEULA()}, wantErr: ErrInvalidServerName},
		{name: "unknown game", ctx: loggedIn(), in: CreateInput{Name: "x", Game: "tetris"}, wantErr: games.ErrUnknownGame},
		{name: "bad setting", ctx: loggedIn(), in: CreateInput{Name: "x", Game: "minecraft", Settings: map[string]string{"eula": "true", "difficulty": "nightmare"}}, wantErr: games.ErrInvalidSetting},
		{name: "not logged in", ctx: context.Background(), in: CreateInput{Name: "x", Game: "minecraft", Settings: acceptEULA()}, wantErr: ErrUnauthenticated},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, d, _ := newCreateTest(t)

			got, err := svc.Create(tc.ctx, tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if len(d.specs) != 0 {
					t.Fatal("Docker was called for an invalid request")
				}
				return
			}
			if got.Name != tc.in.Name || got.Status != StatusStopped {
				t.Fatalf("got %+v, want name %q and STOPPED", got, tc.in.Name)
			}
			if got.Settings["password"] != "" || got.Settings["admin_password"] != "" {
				t.Fatal("secret setting returned to the caller")
			}
		})
	}
}

func TestCreateBuildsSpec(t *testing.T) {
	svc, d, _ := newCreateTest(t)

	got, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: map[string]string{"eula": "true", "difficulty": "hard"}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Settings["difficulty"] != "hard" || got.Settings["max_players"] != "10" {
		t.Errorf("returned Settings = %v, want difficulty hard and default max_players", got.Settings)
	}

	spec := d.specs[0]
	if spec.Name != "leviathan-mc" || spec.Image != "itzg/minecraft-server" {
		t.Fatalf("spec = %+v", spec)
	}
	for _, want := range []string{"EULA=true", "DIFFICULTY=hard", "MAX_PLAYERS=10"} {
		if !slices.Contains(spec.Env, want) {
			t.Errorf("Env %v is missing %s", spec.Env, want)
		}
	}
	if spec.Volumes["leviathan-mc-0"] != "/data" {
		t.Errorf("Volumes = %v, want leviathan-mc-0 -> /data", spec.Volumes)
	}
	if len(spec.Ports) != 1 || spec.Ports[0].HostPort != 25565 {
		t.Errorf("Ports = %v", spec.Ports)
	}
	if spec.Labels["leviathan.server-id"] != "1" {
		t.Errorf("Labels = %v", spec.Labels)
	}
}

func TestCreateConflicts(t *testing.T) {
	svc, _, _ := newCreateTest(t)
	ctx := loggedIn()

	if _, err := svc.Create(ctx, CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	if _, err := svc.Create(ctx, CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); !errors.Is(err, store.ErrServerNameTaken) {
		t.Fatalf("same name: err = %v, want ErrServerNameTaken", err)
	}
	// Both Minecraft servers want host port 25565; the second gets the next.
	second, err := svc.Create(ctx, CreateInput{Name: "mc2", Game: "minecraft", Settings: acceptEULA()})
	if err != nil {
		t.Fatalf("second Minecraft: %v", err)
	}
	if len(second.Ports) != 1 || second.Ports[0].HostPort != 25566 || second.Ports[0].ContainerPort != 25565 {
		t.Fatalf("second Minecraft ports = %+v, want host 25566 to container 25565", second.Ports)
	}
}

func TestCreateUndoesOnDockerFailure(t *testing.T) {
	svc, d, st := newCreateTest(t)
	d.createErr = errors.New("pull failed: no internet")

	_, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()})
	if err == nil || !strings.Contains(err.Error(), "no internet") {
		t.Fatalf("err = %v, want the Docker error", err)
	}

	// The server row must be gone, so the name and port are free again.
	servers, err := st.ListServers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != 0 {
		t.Fatalf("got %d servers after a failed create, want 0", len(servers))
	}

	d.createErr = nil
	if _, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
}

func TestCreateAvoidsOtherContainers(t *testing.T) {
	svc, d, _ := newCreateTest(t)
	// Something outside Leviathan already publishes 25565.
	d.published = []docker.PortBinding{{HostPort: 25565, ContainerPort: 25565, Protocol: "tcp"}}

	srv, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(srv.Ports) != 1 || srv.Ports[0].HostPort != 25566 {
		t.Fatalf("ports = %+v, want host port 25566", srv.Ports)
	}
}
