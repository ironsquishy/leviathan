package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestCreateServer(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	alice, err := s.CreateUser(ctx, "alice", "hash", "CAPTAIN")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	// Cases run in order on one database, so later ones see earlier rows.
	tests := []struct {
		name    string
		server  Server
		wantErr error // nil = success
	}{
		{
			name:   "with ports",
			server: Server{Name: "valheim-friends", Game: "valheim", CreatedBy: alice, Ports: []Port{{2456, 2456, "udp"}, {2457, 2457, "udp"}}},
		},
		{
			name:   "same host port, other protocol",
			server: Server{Name: "web", Game: "test", Ports: []Port{{2456, 80, "tcp"}}},
		},
		{
			name:    "duplicate name",
			server:  Server{Name: "valheim-friends", Game: "valheim"},
			wantErr: ErrServerNameTaken,
		},
		{
			name:    "host port already used",
			server:  Server{Name: "valheim-2", Game: "valheim", Ports: []Port{{2457, 2457, "udp"}}},
			wantErr: ErrPortInUse,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.CreateServer(ctx, tc.server)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}

	// The failed port insert must not leave "valheim-2" half-created.
	servers, err := s.ListServers(ctx)
	if err != nil {
		t.Fatalf("ListServers: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("got %d servers, want 2 (transaction should roll back)", len(servers))
	}
}

func TestGetAndListServers(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	ports := []Port{{25565, 25565, "tcp"}}
	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft", Ports: ports})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}
	if _, err := s.CreateServer(ctx, Server{Name: "empty", Game: "test"}); err != nil {
		t.Fatalf("CreateServer: %v", err)
	}

	got, err := s.GetServer(ctx, id)
	if err != nil {
		t.Fatalf("GetServer: %v", err)
	}
	if got.Name != "mc" || got.Game != "minecraft" || got.CreatedBy != 0 || got.CreatedAt.IsZero() {
		t.Fatalf("GetServer = %+v", got)
	}
	if !reflect.DeepEqual(got.Ports, ports) {
		t.Fatalf("ports = %v, want %v", got.Ports, ports)
	}

	if _, err := s.GetServer(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetServer(999) err = %v, want ErrNotFound", err)
	}

	list, err := s.ListServers(ctx)
	if err != nil {
		t.Fatalf("ListServers: %v", err)
	}
	if len(list) != 2 || list[0].Name != "mc" || list[1].Name != "empty" {
		t.Fatalf("ListServers = %+v", list)
	}
	if len(list[0].Ports) != 1 || len(list[1].Ports) != 0 {
		t.Fatalf("ports not attached to the right servers: %+v", list)
	}
}

func TestSetContainerIDAndDelete(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft", Ports: []Port{{25565, 25565, "tcp"}}})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}

	if err := s.SetContainerID(ctx, id, "abc123"); err != nil {
		t.Fatalf("SetContainerID: %v", err)
	}
	if got, _ := s.GetServer(ctx, id); got.ContainerID != "abc123" {
		t.Fatalf("ContainerID = %q, want abc123", got.ContainerID)
	}
	if err := s.SetContainerID(ctx, 999, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetContainerID(999) err = %v, want ErrNotFound", err)
	}

	if err := s.DeleteServer(ctx, id); err != nil {
		t.Fatalf("DeleteServer: %v", err)
	}
	if err := s.DeleteServer(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second DeleteServer err = %v, want ErrNotFound", err)
	}

	// Its port was freed by ON DELETE CASCADE, so a new server can use it.
	if _, err := s.CreateServer(ctx, Server{Name: "mc2", Game: "minecraft", Ports: []Port{{25565, 25565, "tcp"}}}); err != nil {
		t.Fatalf("port not freed after delete: %v", err)
	}
}

func TestDeletedUserKeepsServer(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	alice, _ := s.CreateUser(ctx, "alice", "hash", "CAPTAIN")
	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft", CreatedBy: alice})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}

	if _, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, alice); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	got, err := s.GetServer(ctx, id)
	if err != nil {
		t.Fatalf("server gone after its creator was deleted: %v", err)
	}
	if got.CreatedBy != 0 {
		t.Fatalf("CreatedBy = %d, want 0 (ON DELETE SET NULL)", got.CreatedBy)
	}
}

func TestServerSettings(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	want := map[string]string{"difficulty": "hard", "max_players": "20"}
	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft", Settings: want})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}
	noSettings, err := s.CreateServer(ctx, Server{Name: "bare", Game: "minecraft"})
	if err != nil {
		t.Fatalf("CreateServer: %v", err)
	}

	got, err := s.GetServer(ctx, id)
	if err != nil {
		t.Fatalf("GetServer: %v", err)
	}
	if !reflect.DeepEqual(got.Settings, want) {
		t.Fatalf("Settings = %v, want %v", got.Settings, want)
	}

	// No settings is stored as {} and read back as an empty, non-nil map.
	bare, _ := s.GetServer(ctx, noSettings)
	if bare.Settings == nil || len(bare.Settings) != 0 {
		t.Fatalf("Settings = %#v, want an empty map", bare.Settings)
	}
}

func TestReplaceContainer(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	id, err := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft", Settings: map[string]string{"difficulty": "easy"}})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.ReplaceContainer(ctx, id, "new-container", map[string]string{"difficulty": "hard"}, Limits{MemoryMB: 4096, CPUCores: 1.5}); err != nil {
		t.Fatalf("ReplaceContainer: %v", err)
	}
	got, err := s.GetServer(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.ContainerID != "new-container" || got.Settings["difficulty"] != "hard" {
		t.Fatalf("got container %q, settings %v", got.ContainerID, got.Settings)
	}
	if got.Limits != (Limits{MemoryMB: 4096, CPUCores: 1.5}) {
		t.Fatalf("got limits %+v", got.Limits)
	}

	if err := s.ReplaceContainer(ctx, 999, "x", nil, Limits{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown id: err = %v, want ErrNotFound", err)
	}
}

func TestMinecraftEULAMigration(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	// Servers saved before migration 0006 have no eula setting.
	mc, _ := s.CreateServer(ctx, Server{Name: "mc", Game: "minecraft", Settings: map[string]string{"difficulty": "hard"}})
	vh, _ := s.CreateServer(ctx, Server{Name: "vh", Game: "valheim", Settings: map[string]string{"world_name": "Midgard"}})

	query, err := migrationFS.ReadFile("migrations/0006_minecraft_eula.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, string(query)); err != nil {
		t.Fatalf("migration: %v", err)
	}

	got, _ := s.GetServer(ctx, mc)
	if got.Settings["eula"] != "true" || got.Settings["difficulty"] != "hard" {
		t.Errorf("minecraft settings = %v, want eula added and the rest kept", got.Settings)
	}
	other, _ := s.GetServer(ctx, vh)
	if _, ok := other.Settings["eula"]; ok {
		t.Errorf("valheim got an eula setting: %v", other.Settings)
	}
}
