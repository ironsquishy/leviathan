package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/store"
)

// fakeServerStore holds servers in a map instead of SQLite.
type fakeServerStore struct {
	servers []store.Server
	err     error
}

func (f fakeServerStore) ListServers(ctx context.Context) ([]store.Server, error) {
	return f.servers, f.err
}

func (f fakeServerStore) GetServer(ctx context.Context, id int64) (store.Server, error) {
	for _, s := range f.servers {
		if s.ID == id {
			return s, nil
		}
	}
	return store.Server{}, store.ErrNotFound
}

// fakeDocker reports a fixed state per container ID and records calls.
type fakeDocker struct {
	states  map[string]string // container ID -> Docker state
	err     error             // returned by every call when set
	started []string
	stopped []string
}

func (f *fakeDocker) ContainerState(ctx context.Context, id string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	state, ok := f.states[id]
	if !ok {
		return "", docker.ErrNotFound
	}
	return state, nil
}

func (f *fakeDocker) StartContainer(ctx context.Context, id string) error {
	if f.err != nil {
		return f.err
	}
	if _, ok := f.states[id]; !ok {
		return docker.ErrNotFound
	}
	f.started = append(f.started, id)
	f.states[id] = "running"
	return nil
}

func (f *fakeDocker) StopContainer(ctx context.Context, id string) error {
	if f.err != nil {
		return f.err
	}
	if _, ok := f.states[id]; !ok {
		return docker.ErrNotFound
	}
	f.stopped = append(f.stopped, id)
	f.states[id] = "exited"
	return nil
}

var testServers = []store.Server{
	{ID: 1, Name: "mc", Game: "minecraft", ContainerID: "c1", CreatedAt: time.Now(), Ports: []store.Port{{HostPort: 25565, ContainerPort: 25565, Protocol: "tcp"}}},
	{ID: 2, Name: "valheim", Game: "valheim", ContainerID: "c2"},
	{ID: 3, Name: "new", Game: "minecraft"}, // no container yet
	{ID: 4, Name: "gone", Game: "minecraft", ContainerID: "c4"},
	{ID: 5, Name: "looping", Game: "minecraft", ContainerID: "c5"},
}

func newFakeDocker() *fakeDocker {
	return &fakeDocker{states: map[string]string{"c1": "running", "c2": "exited", "c5": "restarting"}}
}

func loggedIn() context.Context {
	return WithUser(context.Background(), User{ID: 1, Username: "alice", Role: RoleAdmiral})
}

func TestStatusFromDocker(t *testing.T) {
	tests := map[string]Status{
		"running":    StatusRunning,
		"restarting": StatusRestarting,
		"created":    StatusStopped,
		"paused":     StatusStopped,
		"exited":     StatusStopped,
		"dead":       StatusStopped,
		"removing":   StatusStopped,
		"something":  StatusUnknown,
	}
	for state, want := range tests {
		if got := statusFromDocker(state); got != want {
			t.Errorf("statusFromDocker(%q) = %s, want %s", state, got, want)
		}
	}
}

func TestListServers(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		docker  *fakeDocker
		want    []Status // status of each server, in order
		wantErr error
	}{
		{
			name:   "live status per server",
			ctx:    loggedIn(),
			docker: newFakeDocker(),
			want:   []Status{StatusRunning, StatusStopped, StatusNotCreated, StatusMissing, StatusRestarting},
		},
		{
			name:   "docker down still lists servers",
			ctx:    loggedIn(),
			docker: &fakeDocker{err: errors.New("no socket")},
			want:   []Status{StatusUnknown, StatusUnknown, StatusNotCreated, StatusUnknown, StatusUnknown},
		},
		{
			name:    "not logged in",
			ctx:     context.Background(),
			docker:  newFakeDocker(),
			wantErr: ErrUnauthenticated,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewServers(fakeServerStore{servers: testServers}, tc.docker)

			got, err := svc.List(tc.ctx)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d servers, want %d", len(got), len(tc.want))
			}
			for i, s := range got {
				if s.Status != tc.want[i] {
					t.Errorf("%s: status = %s, want %s", s.Name, s.Status, tc.want[i])
				}
			}
			if len(got[0].Ports) != 1 || got[0].Ports[0].HostPort != 25565 {
				t.Errorf("ports not copied: %+v", got[0].Ports)
			}
		})
	}
}

func TestStartStop(t *testing.T) {
	tests := []struct {
		name       string
		ctx        context.Context
		stop       bool
		id         int64
		dockerErr  error
		wantStatus Status
		wantErr    error  // checked with errors.Is
		wantErrMsg string // checked when wantErr is nil but an error is expected
	}{
		{name: "start a stopped server", ctx: loggedIn(), id: 2, wantStatus: StatusRunning},
		{name: "stop a running server", ctx: loggedIn(), stop: true, id: 1, wantStatus: StatusStopped},
		{name: "unknown id", ctx: loggedIn(), id: 99, wantErr: ErrServerNotFound},
		{name: "no container yet", ctx: loggedIn(), id: 3, wantErr: ErrNoContainer},
		{name: "container removed outside Leviathan", ctx: loggedIn(), id: 4, wantErr: ErrContainerMissing},
		{name: "docker error", ctx: loggedIn(), id: 2, dockerErr: errors.New("no socket"), wantErrMsg: "no socket"},
		{name: "not logged in", ctx: context.Background(), id: 2, wantErr: ErrUnauthenticated},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := newFakeDocker()
			d.err = tc.dockerErr
			svc := NewServers(fakeServerStore{servers: testServers}, d)

			action := svc.Start
			if tc.stop {
				action = svc.Stop
			}
			got, err := action(tc.ctx, tc.id)

			switch {
			case tc.wantErr != nil:
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
			case tc.wantErrMsg != "":
				if err == nil || !strings.Contains(err.Error(), tc.wantErrMsg) {
					t.Fatalf("err = %v, want it to contain %q", err, tc.wantErrMsg)
				}
			default:
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got.Status != tc.wantStatus {
					t.Fatalf("status = %s, want %s", got.Status, tc.wantStatus)
				}
			}
		})
	}
}
