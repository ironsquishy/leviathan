package games

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// TestTemplatesAreValid catches mistakes in templates.go: every default
// must pass its own checks, and keys must be unique.
func TestTemplatesAreValid(t *testing.T) {
	seen := map[string]bool{}
	for _, tmpl := range All() {
		if seen[tmpl.Key] {
			t.Errorf("duplicate template key %q", tmpl.Key)
		}
		seen[tmpl.Key] = true

		if tmpl.Image == "" || len(tmpl.Ports) == 0 || len(tmpl.Volumes) == 0 {
			t.Errorf("%s: needs an image, ports and volumes", tmpl.Key)
		}

		keys := map[string]bool{}
		for _, s := range tmpl.Settings {
			if keys[s.Key] {
				t.Errorf("%s: duplicate setting %q", tmpl.Key, s.Key)
			}
			keys[s.Key] = true
			if s.Env == "" {
				t.Errorf("%s.%s: no Env", tmpl.Key, s.Key)
			}
			// Required settings with no default are filled in by the user.
			if s.Required && s.Default == "" {
				continue
			}
			if err := s.check(s.Default); err != nil {
				t.Errorf("%s.%s: default fails its own check: %v", tmpl.Key, s.Key, err)
			}
		}
	}
}

func TestGet(t *testing.T) {
	if _, err := Get("minecraft"); err != nil {
		t.Fatalf("Get(minecraft): %v", err)
	}
	if _, err := Get("tetris"); !errors.Is(err, ErrUnknownGame) {
		t.Fatalf("Get(tetris) err = %v, want ErrUnknownGame", err)
	}
}

func TestResolve(t *testing.T) {
	mc, _ := Get("minecraft")
	vh, _ := Get("valheim")
	pz, _ := Get("zomboid")

	tests := []struct {
		name    string
		tmpl    Template
		in      map[string]string
		want    map[string]string // checked keys only
		wantErr bool
	}{
		{name: "EULA not accepted", tmpl: mc, wantErr: true},
		{name: "EULA turned down", tmpl: mc, in: map[string]string{"eula": "false"}, wantErr: true},
		{name: "defaults", tmpl: mc, in: map[string]string{"eula": "true"}, want: map[string]string{"difficulty": "normal", "max_players": "10", "version": "LATEST"}},
		{name: "override", tmpl: mc, in: map[string]string{"eula": "true", "difficulty": "hard", "max_players": "20"}, want: map[string]string{"difficulty": "hard", "max_players": "20"}},
		{name: "enum not in options", tmpl: mc, in: map[string]string{"difficulty": "nightmare"}, wantErr: true},
		{name: "int not a number", tmpl: mc, in: map[string]string{"max_players": "lots"}, wantErr: true},
		{name: "int out of range", tmpl: mc, in: map[string]string{"max_players": "500"}, wantErr: true},
		{name: "unknown setting", tmpl: mc, in: map[string]string{"cheats": "on"}, wantErr: true},
		{name: "newline in string", tmpl: mc, in: map[string]string{"motd": "hi\nEULA=FALSE"}, wantErr: true},
		{name: "required cleared", tmpl: mc, in: map[string]string{"version": ""}, wantErr: true},
		{name: "required with no default", tmpl: vh, wantErr: true},
		{name: "password too short", tmpl: vh, in: map[string]string{"password": "abc"}, wantErr: true},
		{name: "valheim ok", tmpl: vh, in: map[string]string{"password": "hunter22", "public": "true"}, want: map[string]string{"password": "hunter22", "public": "true", "world_name": "Dedicated"}},
		{name: "zomboid needs admin password", tmpl: pz, wantErr: true},
		{name: "zomboid ok, no join password", tmpl: pz, in: map[string]string{"admin_password": "changeme1"}, want: map[string]string{"password": "", "memory": "4096m", "public": "false"}},
		{name: "zomboid memory not in list", tmpl: pz, in: map[string]string{"admin_password": "changeme1", "memory": "64g"}, wantErr: true},
		{name: "bool not true/false", tmpl: vh, in: map[string]string{"password": "hunter22", "public": "yes"}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.tmpl.Resolve(tc.in)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidSetting) {
					t.Fatalf("err = %v, want ErrInvalidSetting", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.tmpl.Settings) {
				t.Fatalf("got %d values, want one per setting (%d)", len(got), len(tc.tmpl.Settings))
			}
			for k, want := range tc.want {
				if got[k] != want {
					t.Errorf("%s = %q, want %q", k, got[k], want)
				}
			}
		})
	}
}

func TestEnvFor(t *testing.T) {
	mc, _ := Get("minecraft")
	values, err := mc.Resolve(map[string]string{"eula": "true", "difficulty": "hard"})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"DIFFICULTY=hard", "EULA=true", "MAX_PLAYERS=10", "MEMORY=2G",
		"MODE=survival", "MOTD=A Leviathan server", "REMOVE_OLD_MODS=TRUE",
		"TYPE=VANILLA", "VERSION=LATEST",
	}
	if got := mc.EnvFor(values); !reflect.DeepEqual(got, want) {
		t.Fatalf("EnvFor =\n%q\nwant\n%q", got, want)
	}
}

func TestPublicHidesSecrets(t *testing.T) {
	vh, _ := Get("valheim")
	got := vh.Public(map[string]string{"password": "hunter22", "world_name": "Dedicated"})
	if got["password"] != "" || got["world_name"] != "Dedicated" {
		t.Fatalf("Public = %v", got)
	}
}

func TestHasAndIsSecret(t *testing.T) {
	vh, _ := Get("valheim")
	if !vh.Has("password") || vh.Has("cheats") {
		t.Error("Has: want password known and cheats unknown")
	}
	if !vh.IsSecret("password") || vh.IsSecret("world_name") || vh.IsSecret("cheats") {
		t.Error("IsSecret: only password is secret")
	}
}

func TestModsPaths(t *testing.T) {
	for _, tmpl := range All() {
		if (tmpl.ModsPath == "") != (tmpl.ModsHelp == "") {
			t.Errorf("%s: ModsPath and ModsHelp must be set together", tmpl.Key)
		}
		if tmpl.ModsPath != "" && !strings.HasPrefix(tmpl.ModsPath, "/") {
			t.Errorf("%s: ModsPath %q must be absolute", tmpl.Key, tmpl.ModsPath)
		}
	}
	if zb, _ := Get("zomboid"); zb.ModsPath != "" {
		t.Error("zomboid mods come from the Workshop, not a folder")
	}
}
