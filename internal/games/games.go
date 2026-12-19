// Package games holds the game templates: which Docker image runs each
// game, the ports and folders it needs, and the settings a user may
// change. Each setting is typed, so the UI can build a form from it.
//
// Templates are YAML files. The built-in ones in templates/ are compiled
// into the binary; more can be added from a folder at startup (LoadDir).
package games

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// SettingType says how a setting's value is checked and shown in the UI.
type SettingType string

const (
	TypeString SettingType = "STRING"
	TypeInt    SettingType = "INT"
	TypeBool   SettingType = "BOOL" // "true" or "false"
	TypeEnum   SettingType = "ENUM" // one of Options
)

// maxStringLen caps free-text settings such as a message of the day.
const maxStringLen = 256

// Setting is one value a user can change. Values are always stored as
// strings, because they end up as environment variables.
type Setting struct {
	Key      string      `yaml:"key"`      // stable id, e.g. "max_players"
	Label    string      `yaml:"label"`    // shown in the UI
	Help     string      `yaml:"help"`     // one line of help text
	Type     SettingType `yaml:"type"`     // STRING, INT, BOOL or ENUM
	Default  string      `yaml:"default"`  // "" with Required means the user must give a value
	Required bool        `yaml:"required"` // an empty value is not allowed
	Secret   bool        `yaml:"secret"`   // hidden when settings are read back, e.g. a password
	Options  []string    `yaml:"options"`  // allowed values for ENUM
	Min      int         `yaml:"min"`      // range for INT
	Max      int         `yaml:"max"`
	MinLen   int         `yaml:"min_len"` // minimum length for STRING
	Accept   bool        `yaml:"accept"`  // BOOL that must be "true", e.g. agreeing to a EULA
	Env      string      `yaml:"env"`     // environment variable the image reads
}

// Port is a port the game listens on. HostPort is the default port on
// the machine; ContainerPort is the port inside the container.
type Port struct {
	HostPort      int    `yaml:"host_port"`
	ContainerPort int    `yaml:"container_port"`
	Protocol      string `yaml:"protocol"` // "tcp" or "udp"
}

// Template describes how to run one game.
type Template struct {
	Key      string            `yaml:"key"`
	Name     string            `yaml:"name"`
	Image    string            `yaml:"image"`
	Ports    []Port            `yaml:"ports"`
	Volumes  []string          `yaml:"volumes"` // folders inside the container that hold saves and config
	Env      map[string]string `yaml:"env"`     // fixed environment, not user-editable
	Settings []Setting         `yaml:"settings"`
	// Console is the command that runs one console command inside the
	// container; the user's text is added as the last argument. Empty
	// means the game has no console commands, only logs.
	Console []string `yaml:"console"`
	// ModsPath is the folder inside the container where uploaded mod files
	// go. Empty means the game has no mods manager.
	ModsPath string `yaml:"mods_path"`
	// ModsHelp tells users which files belong there.
	ModsHelp string `yaml:"mods_help"`
}

var (
	// ErrUnknownGame means no template has that key.
	ErrUnknownGame = errors.New("unknown game")

	// ErrInvalidSetting is wrapped by every settings validation error.
	ErrInvalidSetting = errors.New("invalid setting")
)

// Get returns the template for key, or ErrUnknownGame.
func Get(key string) (Template, error) {
	for _, t := range templates {
		if t.Key == key {
			return t, nil
		}
	}

	return Template{}, fmt.Errorf("%w: %q", ErrUnknownGame, key)
}

// All returns every template, in a stable order.
func All() []Template {
	return slices.Clone(templates) // a copy, so callers can't change ours
}

// Resolve checks user-given values against the template's settings and
// fills in defaults. It returns a value for every setting.
func (t Template) Resolve(values map[string]string) (map[string]string, error) {
	for key := range values {
		if _, ok := t.setting(key); !ok {
			return nil, fmt.Errorf("%w: %q is not a %s setting", ErrInvalidSetting, key, t.Name)
		}
	}

	out := make(map[string]string, len(t.Settings))
	for _, s := range t.Settings {
		v, given := values[s.Key]
		if !given {
			v = s.Default
		}
		if err := s.check(v); err != nil {
			return nil, err
		}

		out[s.Key] = v
	}
	return out, nil
}

// EnvFor returns the container environment ("KEY=value" lines) for
// resolved setting values, sorted so the result is always the same.
func (t Template) EnvFor(values map[string]string) []string {
	env := make([]string, 0, len(t.Env)+len(t.Settings))
	for k, v := range t.Env {
		env = append(env, k+"="+v)
	}

	for _, s := range t.Settings {
		if v, ok := values[s.Key]; ok && s.Env != "" {
			env = append(env, s.Env+"="+v)
		}
	}

	sort.Strings(env)
	return env
}

// Public returns values with secret settings blanked out, for showing to
// users.
func (t Template) Public(values map[string]string) map[string]string {
	out := make(map[string]string, len(values))
	for k, v := range values {
		if s, ok := t.setting(k); ok && s.Secret {
			v = ""
		}
		out[k] = v
	}

	return out
}

// Has reports whether the template has a setting called key.
func (t Template) Has(key string) bool {
	_, ok := t.setting(key)
	return ok
}

// IsSecret reports whether key is a secret setting, such as a password.
func (t Template) IsSecret(key string) bool {
	s, ok := t.setting(key)
	return ok && s.Secret
}

func (t Template) setting(key string) (Setting, bool) {
	for _, s := range t.Settings {
		if s.Key == key {
			return s, true
		}
	}

	return Setting{}, false
}

// check validates one value against the setting's type and limits.
func (s Setting) check(v string) error {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: %s %s", ErrInvalidSetting, s.Label, fmt.Sprintf(format, args...))
	}

	if v == "" {
		if s.Required {
			return bad("is required")
		}
		return nil
	}

	switch s.Type {
	case TypeInt:
		n, err := strconv.Atoi(v)
		if err != nil {
			return bad("must be a whole number")
		}
		if n < s.Min || n > s.Max {
			return bad("must be between %d and %d", s.Min, s.Max)
		}
	case TypeBool:
		if v != "true" && v != "false" {
			return bad("must be true or false")
		}
		if s.Accept && v != "true" {
			return bad("must be accepted")
		}
	case TypeEnum:
		if !slices.Contains(s.Options, v) {
			return bad("must be one of: %s", strings.Join(s.Options, ", "))
		}
	case TypeString:
		if len(v) > maxStringLen || strings.ContainsAny(v, "\r\n") {
			return bad("must be one line of at most %d characters", maxStringLen)
		}
		if len(v) < s.MinLen {
			return bad("must be at least %d characters", s.MinLen)
		}
	default:
		return bad("has unknown type %q", s.Type)
	}
	return nil
}
