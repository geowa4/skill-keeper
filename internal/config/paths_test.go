package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDir_Default(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ".config", "skill-keeper")
	got := ConfigDir()
	if got != expected {
		t.Errorf("ConfigDir() = %q, want %q", got, expected)
	}
}

func TestConfigDir_XDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/custom-config")
	expected := filepath.Join("/tmp/custom-config", "skill-keeper")
	got := ConfigDir()
	if got != expected {
		t.Errorf("ConfigDir() = %q, want %q", got, expected)
	}
}

func TestDataDir_Default(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ".local", "share", "skill-keeper")
	got := DataDir()
	if got != expected {
		t.Errorf("DataDir() = %q, want %q", got, expected)
	}
}

func TestDataDir_XDG(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/custom-data")
	expected := filepath.Join("/tmp/custom-data", "skill-keeper")
	got := DataDir()
	if got != expected {
		t.Errorf("DataDir() = %q, want %q", got, expected)
	}
}

func TestBundlesDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/test-config")
	expected := filepath.Join("/tmp/test-config", "skill-keeper", "bundles")
	got := BundlesDir()
	if got != expected {
		t.Errorf("BundlesDir() = %q, want %q", got, expected)
	}
}

func TestConfigFilePath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/test-config")
	expected := filepath.Join("/tmp/test-config", "skill-keeper", "config.yaml")
	got := ConfigFilePath()
	if got != expected {
		t.Errorf("ConfigFilePath() = %q, want %q", got, expected)
	}
}

func TestDefaultPluginsDir(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")
	expected := filepath.Join("/tmp/test-data", "skill-keeper", "plugins")
	got := DefaultPluginsDir()
	if got != expected {
		t.Errorf("DefaultPluginsDir() = %q, want %q", got, expected)
	}
}

func TestDefaultLinkDir(t *testing.T) {
	expected := filepath.Join(".", ".claude", "skills")
	got := DefaultLinkDir()
	if got != expected {
		t.Errorf("DefaultLinkDir() = %q, want %q", got, expected)
	}
}
