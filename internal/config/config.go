// Package config loads Leviathan's settings from defaults, an optional
// TOML file, and environment variables, in that order.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	envAddr    = "LEVIATHAN_ADDR"
	envDataDir = "LEVIATHAN_DATA_DIR"
)

// Config holds every setting the daemon needs at startup.
type Config struct {
	Addr    string `toml:"addr"`
	DataDir string `toml:"data_dir"`
}

func Default() Config {
	return Config{
		Addr:    ":8080",
		DataDir: "./data",
	}
}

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
