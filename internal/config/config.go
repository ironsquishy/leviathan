// Package config loads Leviathan's settings from defaults, an optional
// TOML file, and environment variables, in that order.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	envAddr    = "LEVIATHAN_ADDR"
	envDataDir = "LEVIATHAN_DATA_DIR"
	envConfig  = "LEVIATHAN_CONFIG"
	envProxies = "LEVIATHAN_TRUSTED_PROXIES" // separated by commas
	envPublic  = "LEVIATHAN_PUBLIC_ADDRESS"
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

	// TrustedProxies are addresses (10.0.0.5) or ranges (172.18.0.0/16) of
	// reverse proxies. Leviathan believes what they say about a visitor's
	// IP address. An empty list trusts nobody.
	TrustedProxies []string `toml:"trusted_proxies"`

	// PublicAddress is the host name or IP address players type into a
	// game to reach this machine, such as games.example.com. The dashboard
	// shows it with each server's port. Empty means not set.
	PublicAddress string `toml:"public_address"`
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
// variable overrides them: listen on :8080, keep data in ./data, and
// trust a proxy on this machine.
func Default() Config {
	return Config{
		Addr:    ":8080",
		DataDir: "./data",

		TrustedProxies: []string{"127.0.0.1", "::1"},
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

	if value, ok := os.LookupEnv(envProxies); ok {
		cfg.TrustedProxies = nil // set but empty: trust nobody
		if strings.TrimSpace(value) != "" {
			cfg.TrustedProxies = strings.Split(value, ",")
		}
	}

	if value, ok := os.LookupEnv(envPublic); ok {
		cfg.PublicAddress = value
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

	if _, err := c.ProxyPrefixes(); err != nil {
		errs = append(errs, err)
	}

	if err := checkPublicAddress(c.PublicAddress); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

// ProxyPrefixes returns TrustedProxies in the form the server compares
// addresses with. A single address becomes a range of one.
func (c Config) ProxyPrefixes() ([]netip.Prefix, error) {
	var (
		prefixes []netip.Prefix
		errs     []error
	)

	for _, s := range c.TrustedProxies {
		s = strings.TrimSpace(s)

		if ip, err := netip.ParseAddr(s); err == nil {
			ip = ip.Unmap().WithZone("")
			prefixes = append(prefixes, netip.PrefixFrom(ip, ip.BitLen()))
			continue
		}

		p, err := netip.ParsePrefix(s)
		if err != nil {
			errs = append(errs, fmt.Errorf("trusted_proxies: %q is not an IP address or range", s))
			continue
		}
		prefixes = append(prefixes, p)
	}

	return prefixes, errors.Join(errs...)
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

// checkPublicAddress accepts an empty string, an IP address, or a host name
// made of letters, digits, dots and dashes. Players add the port
// themselves, so a scheme (https://), a port or a path is a mistake.
func checkPublicAddress(address string) error {
	if address == "" {
		return nil
	}

	if _, err := netip.ParseAddr(address); err == nil {
		return nil
	}

	for _, r := range address {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		if !isLetter && !isDigit && r != '.' && r != '-' {
			return fmt.Errorf("public_address %q must be a host name or IP address, without https:// or a port", address)
		}
	}

	return nil
}
