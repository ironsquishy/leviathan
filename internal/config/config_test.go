package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		file    string            // TOML contents; "" means no file
		env     map[string]string // env vars to set for this case
		want    Config
		wantErr bool
	}{
		{
			name: "defaults when no file",
			want: Default(),
		},
		{
			name: "file overrides defaults",
			file: "addr = \":9000\"\ndata_dir = \"/var/lib/leviathan\"\n",
			want: Config{Addr: ":9000", DataDir: "/var/lib/leviathan"},
		},
		{
			name: "env overrides file",
			file: "addr = \":9000\"\n",
			env:  map[string]string{"LEVIATHAN_ADDR": ":7000"},
			want: Config{Addr: ":7000", DataDir: "./data"},
		},
		{
			name:    "unknown key is rejected",
			file:    "adr = \":9000\"\n",
			wantErr: true,
		},
		{
			name:    "malformed toml is rejected",
			file:    "addr = \n",
			wantErr: true,
		},
		{
			name:    "empty addr fails validation",
			env:     map[string]string{"LEVIATHAN_ADDR": ""},
			wantErr: true,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v) // restored automatically after the subtest
			}

			path := filepath.Join(t.TempDir(), "leviathan.toml")

			if tc.file != "" {
				if err := os.WriteFile(path, []byte(tc.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			got, err := Load(path)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got config %+v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
