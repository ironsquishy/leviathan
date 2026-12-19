package games

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestBuiltinTemplates(t *testing.T) {
	// load panics at package start if a built-in file is broken, so
	// reaching this line already proves they parse. Check the list too.
	var keys []string
	for _, tmpl := range All() {
		keys = append(keys, tmpl.Key)
	}
	if want := []string{"minecraft", "valheim", "zomboid"}; !slices.Equal(keys, want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}

	mc, _ := Get("minecraft")
	if mc.Ports[0] != (Port{HostPort: 25565, ContainerPort: 25565, Protocol: "tcp"}) || mc.Env["EULA"] != "" {
		t.Errorf("minecraft = %+v", mc)
	}
}

// valid is a small template that passes every check.
const valid = `
key: test
name: Test game
image: example/test
ports: [{host_port: 7777, container_port: 7777, protocol: udp}]
settings:
  - {key: size, label: Size, type: INT, default: "5", min: 1, max: 10, env: SIZE}
`

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{name: "misspelled field", yaml: valid + "imagee: x\n", wantErr: "field imagee not found"},
		{name: "bad key", yaml: strings.Replace(valid, "key: test", "key: Test Game", 1), wantErr: "lowercase"},
		{name: "no image", yaml: strings.Replace(valid, "image: example/test", "", 1), wantErr: "image is required"},
		{name: "bad protocol", yaml: strings.Replace(valid, "protocol: udp", "protocol: sctp", 1), wantErr: "tcp or udp"},
		{name: "bad type", yaml: strings.Replace(valid, "type: INT", "type: NUMBER", 1), wantErr: "STRING, INT, BOOL or ENUM"},
		{name: "default out of range", yaml: strings.Replace(valid, `default: "5"`, `default: "50"`, 1), wantErr: "between 1 and 10"},
		{name: "enum without options", yaml: strings.Replace(valid, "type: INT", "type: ENUM", 1), wantErr: "needs options"},
		{name: "relative volume", yaml: valid + "volumes: [data]\n", wantErr: "absolute"},
		{name: "accept with a default", yaml: valid + "  - {key: ok, label: OK, type: BOOL, required: true, accept: true, default: \"true\", env: OK}\n", wantErr: "no default"},
		{name: "accept on a string", yaml: valid + "  - {key: ok, label: OK, type: STRING, required: true, accept: true, env: OK}\n", wantErr: "type BOOL"},
		{name: "mods path without help", yaml: valid + "mods_path: /mods\n", wantErr: "go together"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse([]byte(tc.yaml))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to mention %q", err, tc.wantErr)
			}
		})
	}

	if _, err := parse([]byte(valid)); err != nil {
		t.Fatalf("valid template: %v", err)
	}
}

func TestLoadRejectsDuplicateKeys(t *testing.T) {
	fsys := fstest.MapFS{
		"a.yaml": {Data: []byte(valid)},
		"b.yaml": {Data: []byte(valid)},
	}
	if _, err := load(fsys, "."); err == nil || !strings.Contains(err.Error(), `key "test"`) {
		t.Fatalf("err = %v, want a duplicate key error", err)
	}
}

func TestLoadDir(t *testing.T) {
	saved := templates
	t.Cleanup(func() { templates = saved })

	// A missing folder is fine: most installs won't have one.
	if keys, err := LoadDir(filepath.Join(t.TempDir(), "nope")); err != nil || len(keys) != 0 {
		t.Fatalf("missing dir: %v, %v", keys, err)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "test.yaml"), []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	keys, err := LoadDir(dir)
	if err != nil || !slices.Equal(keys, []string{"test"}) {
		t.Fatalf("LoadDir = %v, %v", keys, err)
	}
	if _, err := Get("test"); err != nil {
		t.Fatalf("Get(test) after LoadDir: %v", err)
	}

	// A file can't replace a built-in game.
	clash := strings.Replace(valid, "key: test", "key: minecraft", 1)
	if err := os.WriteFile(filepath.Join(dir, "test.yaml"), []byte(clash), 0o644); err != nil {
		t.Fatal(err)
	}
	templates = saved
	if _, err := LoadDir(dir); err == nil || !strings.Contains(err.Error(), "minecraft") {
		t.Fatalf("err = %v, want a duplicate key error", err)
	}
}
