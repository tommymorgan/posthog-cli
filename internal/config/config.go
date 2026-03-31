package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	APIKey    string `yaml:"api_key"`
	ProjectID string `yaml:"project_id"`
	Host      string `yaml:"host"`
}

const (
	DefaultHost    = "https://us.i.posthog.com"
	configFilePerms = fs.FileMode(0600)
)

type Overrides struct {
	APIKey    string
	ProjectID string
	Host      string
}

func Load(overrides Overrides) (*Config, []string, error) {
	cfg := &Config{}
	var warnings []string

	filePath := configFilePath()
	data, err := os.ReadFile(filePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("reading config file %s: %w", filePath, err)
	}
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, nil, fmt.Errorf("parsing config file %s: %w", filePath, err)
		}
		if w, err := checkFilePermissions(filePath); err != nil {
			warnings = append(warnings, fmt.Sprintf("could not check permissions on %s: %v", filePath, err))
		} else if w != "" {
			warnings = append(warnings, w)
		}
	}

	if v := os.Getenv("POSTHOG_API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("POSTHOG_PROJECT_ID"); v != "" {
		cfg.ProjectID = v
	}
	if v := os.Getenv("POSTHOG_HOST"); v != "" {
		cfg.Host = v
	}

	if overrides.APIKey != "" {
		cfg.APIKey = overrides.APIKey
	}
	if overrides.ProjectID != "" {
		cfg.ProjectID = overrides.ProjectID
	}
	if overrides.Host != "" {
		cfg.Host = overrides.Host
	}

	if cfg.Host == "" {
		cfg.Host = DefaultHost
	}

	return cfg, warnings, nil
}

func (c *Config) Validate() error {
	if c.APIKey == "" {
		return fmt.Errorf("no API key configured. Set POSTHOG_API_KEY, use --api-key, or run 'posthog init'")
	}
	if c.ProjectID == "" {
		return fmt.Errorf("no project ID configured. Set POSTHOG_PROJECT_ID, use --project-id, or run 'posthog init'")
	}
	return nil
}

func Save(cfg *Config) error {
	filePath := configFilePath()
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(filePath, data, configFilePerms); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}
	return nil
}

func ConfigFilePath() string {
	return configFilePath()
}

func configFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "posthog-cli", "config.yaml")
}

func checkFilePermissions(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	perm := info.Mode().Perm()
	if perm&0077 != 0 {
		return fmt.Sprintf("config file %s has permissions %04o, recommended 0600", path, perm), nil
	}
	return "", nil
}

func Exists() bool {
	_, err := os.Stat(configFilePath())
	return err == nil
}
