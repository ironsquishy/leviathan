package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/store"
)

// Stubs so fakeDocker (servers_test.go) still satisfies containers.
func (*fakeDocker) RemoveVolume(context.Context, string) error { return errNotUsed }
func (*fakeDocker) ManagedContainers(context.Context) ([]docker.ManagedContainer, error) {
	return nil, errNotUsed
}

// RemoveVolume records the volume name.
func (d *createDocker) RemoveVolume(ctx context.Context, name string) error {
	d.volumes = append(d.volumes, name)
	return nil
}

// ManagedContainers reports every container the fake knows about.
func (d *createDocker) ManagedContainers(ctx context.Context) ([]docker.ManagedContainer, error) {
	if d.err != nil {
		return nil, d.err
	}
	var out []docker.ManagedContainer
	for id := range d.states {
		out = append(out, docker.ManagedContainer{ID: id, Name: id})
	}
	return out, nil
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name        string
		game        string
		settings    map[string]string
		deleteData  bool
		wantVolumes []string
	}{
		{name: "keep data", game: "minecraft", settings: acceptEULA()},
		{name: "delete data", game: "minecraft", settings: acceptEULA(), deleteData: true, wantVolumes: []string{"leviathan-srv-0"}},
		{name: "delete data, two volumes", game: "zomboid", settings: map[string]string{"admin_password": "changeme1"}, deleteData: true, wantVolumes: []string{"leviathan-srv-0", "leviathan-srv-1"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, d, st := newCreateTest(t)
			srv, err := svc.Create(loggedIn(), CreateInput{Name: "srv", Game: tc.game, Settings: tc.settings})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}

			if err := svc.Delete(loggedIn(), srv.ID, tc.deleteData); err != nil {
				t.Fatalf("Delete: %v", err)
			}

			if !slices.Equal(d.removed, []string{"cid-leviathan-srv"}) {
				t.Errorf("removed containers = %v", d.removed)
			}
			if !slices.Equal(d.volumes, tc.wantVolumes) {
				t.Errorf("removed volumes = %v, want %v", d.volumes, tc.wantVolumes)
			}
			if _, err := st.GetServer(context.Background(), srv.ID); !errors.Is(err, store.ErrNotFound) {
				t.Errorf("server still in database: err = %v", err)
			}
		})
	}
}

func TestDeleteErrors(t *testing.T) {
	svc, d, st := newCreateTest(t)
	srv, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := svc.Delete(context.Background(), srv.ID, false); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("not logged in: err = %v, want ErrUnauthenticated", err)
	}
	if err := svc.Delete(loggedIn(), 999, false); !errors.Is(err, ErrServerNotFound) {
		t.Errorf("unknown id: err = %v, want ErrServerNotFound", err)
	}

	// If Docker fails, the server must stay so the delete can be retried.
	d.removeErr = errors.New("docker is busy")
	if err := svc.Delete(loggedIn(), srv.ID, false); err == nil {
		t.Fatal("want an error when Docker fails")
	}
	if _, err := st.GetServer(context.Background(), srv.ID); err != nil {
		t.Fatalf("server gone after a failed delete: %v", err)
	}

	d.removeErr = nil
	if err := svc.Delete(loggedIn(), srv.ID, false); err != nil {
		t.Fatalf("retry: %v", err)
	}
}
