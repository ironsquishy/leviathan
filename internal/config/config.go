// Package config loads Leviathan's settings from defaults, an optional
// TOML file, and environment variables, in that order.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	envAddr    = "LEVIATHAN_ADDR"
	envDataDir = "LEVIATHAN_DATA_DIR"
	envConfig  = "LEVIATHAN_CONFIG"
)

// dbFileName is the SQLite file created inside DataDir.
const dbFileName = "leviathan.db"

// modsDirName is the folder inside DataDir that holds mod files.
const modsDirName = "mods"

// secretKeyName is the file inside DataDir with the key that encrypts
// secrets in the database, such as those for two-factor login.
const secretKeyName = "secret.key"

// gamesDirName is the folder inside DataDir for extra game templates.
const gamesDirName = "games"

// dataDirPerm lets the owner read/write/enter the folder, lets the group
// read and enter it, and gives everyone else no access.
const dataDirPerm os.FileMode = 0o750

// Config holds every setting the daemon needs at startup.
type Config struct {
	Addr    string `toml:"addr"`
	DataDir string `toml:"data_dir"`
}

// systemConfigPath is where the installer puts the config file.
const systemConfigPath = "/etc/leviathan/config.toml"

// DefaultPath is the config file used when --config isn't given:
// $LEVIATHAN_CONFIG if set, else the installer's file. On a machine
// without that file (such as a dev laptop) Load just uses the defaults.
func DefaultPath() string {
	if p, ok := os.LookupEnv(envConfig); ok {
		return p
	}
	return systemConfigPath
}

// Default returns the settings used when no config file or environment
// variable overrides them: listen on :8080 and keep data in ./data.
func Default() Config {
	return Config{
		Addr:    ":8080",
		DataDir: "./data",
	}
}

// Load builds the Config by starting from Default, then applying the TOML
// file at path (if any), then LEVIATHAN_* environment variables. An empty
// path or a missing file is not an error; a malformed file, an unknown key,
// or an invalid final value is.
func Load(path string) (Config, error) {
	cfg := Default()

	if path != "" {
		if err := loadFile(path, &cfg); err != nil {
			return Config{}, fmt.Errorf("load config %s: %w", path, err)
		}
	}

	applyEnv(&cfg)

	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func loadFile(path string, cfg *Config) error {
	md, err := toml.DecodeFile(path, cfg)

	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return fmt.Errorf("unknown keys %v", undecoded)
	}

	return nil
}

func applyEnv(cfg *Config) {
	if value, ok := os.LookupEnv(envAddr); ok {
		cfg.Addr = value
	}

	if value, ok := os.LookupEnv(envDataDir); ok {
		cfg.DataDir = value
	}
}

func (c Config) validate() error {
	var errs []error

	if strings.TrimSpace(c.Addr) == "" {
		errs = append(errs, errors.New("addr must not be empty"))
	}

	if strings.TrimSpace(c.DataDir) == "" {
		errs = append(errs, errors.New("data_dir must not be empty"))
	}

	return errors.Join(errs...)
}

// EnsureDataDir creates DataDir (and any parents) if it doesn't exist.
func (c Config) EnsureDataDir() error {
	return os.MkdirAll(c.DataDir, dataDirPerm)
}

// ModsDir returns the absolute path of the folder that holds each server's
// mods folder. It's absolute because Docker mounts it into containers.
func (c Config) ModsDir() (string, error) {
	return filepath.Abs(filepath.Join(c.DataDir, modsDirName))
}

// GamesDir returns the folder Leviathan reads extra game templates
// (*.yaml) from at startup.
func (c Config) GamesDir() string {
	return filepath.Join(c.DataDir, gamesDirName)
}

// SecretKeyPath returns the full path to the encryption key file.
func (c Config) SecretKeyPath() string {
	return filepath.Join(c.DataDir, secretKeyName)
}

// DBPath returns the full path to the SQLite database file.
func (c Config) DBPath() string {
	return filepath.Join(c.DataDir, dbFileName)
}
