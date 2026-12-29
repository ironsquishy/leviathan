package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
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
			want: Config{Addr: ":9000", DataDir: "/var/lib/leviathan", TrustedProxies: Default().TrustedProxies},
		},
		{
			name: "env overrides file",
			file: "addr = \":9000\"\n",
			env:  map[string]string{"LEVIATHAN_ADDR": ":7000"},
			want: Config{Addr: ":7000", DataDir: "./data", TrustedProxies: Default().TrustedProxies},
		},
		{
			name: "trusted proxies from the file replace the default",
			file: "trusted_proxies = [\"192.168.1.10\"]\n",
			want: Config{Addr: ":8080", DataDir: "./data", TrustedProxies: []string{"192.168.1.10"}},
		},
		{
			name: "trusted proxies from the environment",
			file: "trusted_proxies = [\"192.168.1.10\"]\n",
			env:  map[string]string{"LEVIATHAN_TRUSTED_PROXIES": "10.0.0.5,172.18.0.0/16"},
			want: Config{Addr: ":8080", DataDir: "./data", TrustedProxies: []string{"10.0.0.5", "172.18.0.0/16"}},
		},
		{
			name: "no trusted proxies",
			env:  map[string]string{"LEVIATHAN_TRUSTED_PROXIES": ""},
			want: Config{Addr: ":8080", DataDir: "./data"},
		},
		{
			name:    "a host name is not a trusted proxy",
			file:    "trusted_proxies = [\"proxy.example.com\"]\n",
			wantErr: true,
		},
		{
			name: "public address from the file",
			file: "public_address = \"games.example.com\"\n",
			want: Config{Addr: ":8080", DataDir: "./data", TrustedProxies: Default().TrustedProxies, PublicAddress: "games.example.com"},
		},
		{
			name: "public address from the environment",
			env:  map[string]string{"LEVIATHAN_PUBLIC_ADDRESS": "203.0.113.7"},
			want: Config{Addr: ":8080", DataDir: "./data", TrustedProxies: Default().TrustedProxies, PublicAddress: "203.0.113.7"},
		},
		{
			name:    "public address with a scheme is rejected",
			file:    "public_address = \"https://games.example.com\"\n",
			wantErr: true,
		},
		{
			name:    "public address with a port is rejected",
			env:     map[string]string{"LEVIATHAN_PUBLIC_ADDRESS": "games.example.com:25565"},
			wantErr: true,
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

			// Config holds a slice, so == doesn't work on it.
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestProxyPrefixes(t *testing.T) {
	cfg := Config{TrustedProxies: []string{"127.0.0.1", " ::1 ", "172.18.0.0/16", "::ffff:10.0.0.5"}}
	prefixes, err := cfg.ProxyPrefixes()
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, p := range prefixes {
		got = append(got, p.String())
	}
	want := []string{"127.0.0.1/32", "::1/128", "172.18.0.0/16", "10.0.0.5/32"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	// Every mistake is reported, not just the first.
	_, err = Config{TrustedProxies: []string{"localhost", "127.0.0.1", "10.0.0.0/99"}}.ProxyPrefixes()
	if err == nil || !strings.Contains(err.Error(), "localhost") || !strings.Contains(err.Error(), "10.0.0.0/99") {
		t.Errorf("err = %v, want it to name both mistakes", err)
	}
}

func TestDBPath(t *testing.T) {
	tests := []struct {
		name    string
		dataDir string
		want    string
	}{
		{name: "absolute dir", dataDir: "/var/lib/leviathan", want: "/var/lib/leviathan/leviathan.db"},
		{name: "relative dir is cleaned", dataDir: "./data", want: "data/leviathan.db"},
		{name: "trailing slash", dataDir: "/srv/lev/", want: "/srv/lev/leviathan.db"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{DataDir: tc.dataDir}

			if got := cfg.DBPath(); got != filepath.FromSlash(tc.want) {
				t.Fatalf("DBPath() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSecretKeyPath(t *testing.T) {
	want := filepath.FromSlash("/var/lib/leviathan/secret.key")
	if got := (Config{DataDir: "/var/lib/leviathan"}).SecretKeyPath(); got != want {
		t.Fatalf("SecretKeyPath() = %q, want %q", got, want)
	}
}

func TestModsDir(t *testing.T) {
	got, err := Config{DataDir: "./data"}.ModsDir()
	if err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if want := filepath.Join(wd, "data", "mods"); got != want {
		t.Fatalf("ModsDir() = %q, want %q (absolute, for Docker)", got, want)
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv(envConfig, "")
	os.Unsetenv(envConfig)
	if got := DefaultPath(); got != "/etc/leviathan/config.toml" {
		t.Fatalf("DefaultPath() = %q, want the installer's file", got)
	}

	t.Setenv(envConfig, "/tmp/lev.toml")
	if got := DefaultPath(); got != "/tmp/lev.toml" {
		t.Fatalf("DefaultPath() = %q, want $LEVIATHAN_CONFIG", got)
	}
}
