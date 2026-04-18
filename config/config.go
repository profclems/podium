package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds application-level settings that can be loaded from a YAML file
// and overridden by CLI flags.
type Config struct {
	Theme         string `yaml:"theme"`
	Transition    string `yaml:"transition"`
	ShowNotes     bool   `yaml:"show_notes"`
	LiveReload    bool   `yaml:"live_reload"`
	PresenterMode bool   `yaml:"presenter_mode"`
	DefaultAuthor string `yaml:"default_author"`
	CodeTheme     string `yaml:"code_theme"`
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Theme:      "dark",
		Transition: "fade",
		LiveReload: true,
		CodeTheme:  "monokai",
	}
}

// ConfigPath returns the default path to the config file:
// ~/.config/podium/config.yaml
func ConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "podium", "config.yaml")
}

// Load reads the config from the default path. If the file does not exist,
// default values are returned without error.
func Load() (*Config, error) {
	return LoadFrom(ConfigPath())
}

// LoadFrom reads the config from the given path. If the file does not exist,
// default values are returned without error.
func LoadFrom(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Save writes the config to the default path, creating parent directories
// if they do not already exist.
func Save(cfg *Config) error {
	path := ConfigPath()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
