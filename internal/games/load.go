package games

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// builtin holds the YAML files in templates/, compiled into the binary.
//
//go:embed templates/*.yaml
var builtin embed.FS

// templates is every loaded template, sorted by key. It's filled from
// builtin when the package loads, and by LoadDir at startup.
var templates = mustLoad(builtin, "templates")

// keyPattern keeps keys short and safe to use in names and URLs.
var keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// mustLoad loads the built-in templates. A broken built-in file is a bug,
// so it panics; TestBuiltinTemplates catches that before it ships.
func mustLoad(fsys fs.FS, dir string) []Template {
	ts, err := load(fsys, dir)
	if err != nil {
		panic("built-in game templates: " + err.Error())
	}
	return ts
}

// LoadDir adds the templates in dir's *.yaml files to the built-in ones,
// so a game can be added without rebuilding Leviathan. A missing dir is
// not an error. Call it once at startup, before anything uses Get or All:
// it changes package state and isn't safe to run at the same time.
func LoadDir(dir string) ([]string, error) {
	extra, err := load(os.DirFS(dir), ".")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	all := slices.Concat(templates, extra)
	if err := checkUnique(all); err != nil {
		return nil, err
	}
	sortByKey(all)
	templates = all

	keys := make([]string, 0, len(extra))
	for _, t := range extra {
		keys = append(keys, t.Key)
	}
	return keys, nil
}

// load parses and checks every *.yaml file in dir of fsys.
func load(fsys fs.FS, dir string) ([]Template, error) {
	if _, err := fs.Stat(fsys, dir); err != nil {
		return nil, err // e.g. fs.ErrNotExist, which LoadDir allows
	}
	names, err := fs.Glob(fsys, path.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}

	ts := make([]Template, 0, len(names))
	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		t, err := parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path.Base(name), err)
		}
		ts = append(ts, t)
	}

	if err := checkUnique(ts); err != nil {
		return nil, err
	}
	sortByKey(ts)
	return ts, nil
}

// parse reads one template and checks it.
func parse(data []byte) (Template, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // a misspelled field is an error, not silently ignored

	var t Template
	if err := dec.Decode(&t); err != nil {
		return Template{}, err
	}
	if err := t.validate(); err != nil {
		return Template{}, err
	}
	return t, nil
}

// validate catches mistakes a Go compiler would have caught before the
// templates moved to YAML, and a few it wouldn't have.
func (t Template) validate() error {
	switch {
	case !keyPattern.MatchString(t.Key):
		return fmt.Errorf("key %q must be 1-32 lowercase letters, digits or dashes", t.Key)
	case t.Name == "":
		return errors.New("name is required")
	case t.Image == "":
		return errors.New("image is required")
	case (t.ModsPath == "") != (t.ModsHelp == ""):
		return errors.New("mods_path and mods_help go together")
	case t.ModsPath != "" && !strings.HasPrefix(t.ModsPath, "/"):
		return fmt.Errorf("mods_path %q must be an absolute path", t.ModsPath)
	}

	for _, p := range t.Ports {
		if p.HostPort < 1 || p.HostPort > 65535 || p.ContainerPort < 1 || p.ContainerPort > 65535 {
			return fmt.Errorf("port %d:%d is out of range", p.HostPort, p.ContainerPort)
		}
		if p.Protocol != "tcp" && p.Protocol != "udp" {
			return fmt.Errorf("port %d protocol must be tcp or udp", p.HostPort)
		}
	}
	for _, v := range t.Volumes {
		if !strings.HasPrefix(v, "/") {
			return fmt.Errorf("volume %q must be an absolute path", v)
		}
	}

	seen := map[string]bool{}
	for _, s := range t.Settings {
		if err := s.validate(); err != nil {
			return fmt.Errorf("setting %q: %w", s.Key, err)
		}
		if seen[s.Key] {
			return fmt.Errorf("setting %q appears twice", s.Key)
		}
		seen[s.Key] = true
	}
	return nil
}

func (s Setting) validate() error {
	switch {
	case s.Key == "":
		return errors.New("key is required")
	case s.Label == "":
		return errors.New("label is required")
	case s.Env == "":
		return errors.New("env is required")
	}

	if s.Accept && (s.Type != TypeBool || !s.Required || s.Default != "") {
		return errors.New("accept needs type BOOL, required: true and no default, so the user ticks it")
	}

	switch s.Type {
	case TypeString, TypeBool:
	case TypeEnum:
		if len(s.Options) == 0 {
			return errors.New("ENUM needs options")
		}
	case TypeInt:
		if s.Min > s.Max {
			return fmt.Errorf("min %d is above max %d", s.Min, s.Max)
		}
	default:
		return fmt.Errorf("type %q must be STRING, INT, BOOL or ENUM", s.Type)
	}

	// The default must pass the setting's own rules. Required settings
	// may have no default: then the user has to give a value.
	if s.Default != "" {
		if err := s.check(s.Default); err != nil {
			return fmt.Errorf("default: %w", err)
		}
	}
	return nil
}

func checkUnique(ts []Template) error {
	seen := map[string]bool{}
	for _, t := range ts {
		if seen[t.Key] {
			return fmt.Errorf("two templates use the key %q", t.Key)
		}
		seen[t.Key] = true
	}
	return nil
}

func sortByKey(ts []Template) {
	slices.SortFunc(ts, func(a, b Template) int { return strings.Compare(a.Key, b.Key) })
}
