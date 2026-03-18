package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Load reads a config file at the given path and merges it over defaults.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if err := Validate(cfg); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

// LoadWithDefaults returns the default config merged with any discovered
// config files using the three-layer merge strategy:
//  1. Built-in defaults (lowest priority)
//  2. Global config (~/.palisade/config.yaml)
//  3. Project config (.palisade.yaml in working dir)
//
// Enterprise-managed config is a placeholder for future SaaS integration.
func LoadWithDefaults() (*Config, error) {
	cfg := DefaultConfig()

	// Layer 2: Global config
	home, err := os.UserHomeDir()
	if err == nil {
		globalPath := filepath.Join(home, ".palisade", "config.yaml")
		if err := mergeFromFile(cfg, globalPath); err != nil {
			return nil, fmt.Errorf("loading global config: %w", err)
		}
	}

	// Layer 3: Project config
	if err := mergeFromFile(cfg, ".palisade.yaml"); err != nil {
		return nil, fmt.Errorf("loading project config: %w", err)
	}

	// Layer 4 (placeholder): Enterprise-managed config would be merged here.

	if err := Validate(cfg); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

// mergeFromFile reads a YAML file and unmarshals it over the existing config.
// If the file does not exist, it is silently skipped.
func mergeFromFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return yaml.Unmarshal(data, cfg)
}
