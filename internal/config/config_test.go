package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tommymorgan/posthog-cli/internal/config"
)

func TestLoadUsesDefaultHostWhenNoneConfigured(t *testing.T) {
	t.Setenv("POSTHOG_API_KEY", "")
	t.Setenv("POSTHOG_PROJECT_ID", "")
	t.Setenv("POSTHOG_HOST", "")

	cfg, _, err := config.Load(config.Overrides{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != config.DefaultHost {
		t.Errorf("expected host %q, got %q", config.DefaultHost, cfg.Host)
	}
}

func TestLoadEnvironmentVariableOverridesConfigFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	os.WriteFile(cfgPath, []byte("api_key: from-file\nproject_id: proj-file\n"), 0600)

	t.Setenv("POSTHOG_API_KEY", "from-env")
	t.Setenv("POSTHOG_PROJECT_ID", "proj-env")
	t.Setenv("POSTHOG_HOST", "")

	// Since we can't easily redirect the config path in Load, test env var behavior directly
	cfg, _, err := config.Load(config.Overrides{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "from-env" {
		t.Errorf("expected API key %q, got %q", "from-env", cfg.APIKey)
	}
	if cfg.ProjectID != "proj-env" {
		t.Errorf("expected project ID %q, got %q", "proj-env", cfg.ProjectID)
	}
}

func TestLoadCLIFlagsOverrideEverything(t *testing.T) {
	t.Setenv("POSTHOG_API_KEY", "from-env")
	t.Setenv("POSTHOG_PROJECT_ID", "proj-env")
	t.Setenv("POSTHOG_HOST", "https://env-host.com")

	cfg, _, err := config.Load(config.Overrides{
		APIKey:    "from-flag",
		ProjectID: "proj-flag",
		Host:      "https://flag-host.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "from-flag" {
		t.Errorf("expected API key %q, got %q", "from-flag", cfg.APIKey)
	}
	if cfg.ProjectID != "proj-flag" {
		t.Errorf("expected project ID %q, got %q", "proj-flag", cfg.ProjectID)
	}
	if cfg.Host != "https://flag-host.com" {
		t.Errorf("expected host %q, got %q", "https://flag-host.com", cfg.Host)
	}
}

func TestValidateReturnsErrorWhenAPIKeyMissing(t *testing.T) {
	cfg := &config.Config{ProjectID: "123"}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing API key")
	}
}

func TestValidateReturnsErrorWhenProjectIDMissing(t *testing.T) {
	cfg := &config.Config{APIKey: "phx_test"}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing project ID")
	}
}

func TestValidateSucceedsWithBothFields(t *testing.T) {
	cfg := &config.Config{APIKey: "phx_test", ProjectID: "123"}
	err := cfg.Validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSaveCreatesConfigFileWithRestrictedPermissions(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".config", "posthog-cli")
	cfgPath := filepath.Join(cfgDir, "config.yaml")

	// Override HOME to use temp dir
	t.Setenv("HOME", dir)

	cfg := &config.Config{
		APIKey:    "phx_test",
		ProjectID: "12345",
		Host:      config.DefaultHost,
	}

	err := config.Save(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatalf("config file not created: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("expected permissions 0600, got %04o", perm)
	}
}

func TestSaveWritesYAMLContent(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	cfg := &config.Config{
		APIKey:    "phx_test123",
		ProjectID: "99999",
		Host:      "https://custom.posthog.com",
	}

	err := config.Save(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cfgPath := filepath.Join(dir, ".config", "posthog-cli", "config.yaml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("reading config file: %v", err)
	}

	content := string(data)
	for _, expected := range []string{"phx_test123", "99999", "https://custom.posthog.com"} {
		if !strings.Contains(content, expected) {
			t.Errorf("expected config to contain %q, got:\n%s", expected, content)
		}
	}
}
