package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestInit_Defaults(t *testing.T) {
	// Reset viper state
	viper.Reset()
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")
	t.Setenv("XDG_CONFIG_HOME", "/tmp/test-config-nonexist")

	Init()

	expectedPlugins := filepath.Join("/tmp/test-data", "skill-keeper", "plugins")
	if got := viper.GetString("plugins-dir"); got != expectedPlugins {
		t.Errorf("plugins-dir = %q, want %q", got, expectedPlugins)
	}

	expectedTarget := ".claude"
	if got := viper.GetString("target-dir"); got != expectedTarget {
		t.Errorf("target-dir = %q, want %q", got, expectedTarget)
	}
}

func TestInit_ConfigFile(t *testing.T) {
	viper.Reset()

	// Create a temp config directory with a config file
	tmpDir := t.TempDir()
	configDir := filepath.Join(tmpDir, "skill-keeper")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	configContent := "plugins-dir: /custom/plugins\ntarget-dir: /custom/target\n"
	if err := os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_CONFIG_HOME", tmpDir)
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")

	Init()

	if got := viper.GetString("plugins-dir"); got != "/custom/plugins" {
		t.Errorf("plugins-dir = %q, want %q", got, "/custom/plugins")
	}
	if got := viper.GetString("target-dir"); got != "/custom/target" {
		t.Errorf("target-dir = %q, want %q", got, "/custom/target")
	}
}

func TestInit_EnvOverride(t *testing.T) {
	viper.Reset()
	t.Setenv("XDG_CONFIG_HOME", "/tmp/nonexist")
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")
	t.Setenv("SKILL_KEEPER_PLUGINS_DIR", "/env/plugins")

	Init()

	if got := viper.GetString("plugins-dir"); got != "/env/plugins" {
		t.Errorf("plugins-dir = %q, want %q", got, "/env/plugins")
	}
}

func TestPluginsDir(t *testing.T) {
	viper.Reset()
	viper.Set("plugins-dir", "/test/plugins")
	if got := PluginsDir(); got != "/test/plugins" {
		t.Errorf("PluginsDir() = %q, want %q", got, "/test/plugins")
	}
}

func TestTargetDir(t *testing.T) {
	viper.Reset()
	viper.Set("target-dir", "/test/target")
	if got := TargetDir(); got != "/test/target" {
		t.Errorf("TargetDir() = %q, want %q", got, "/test/target")
	}
}

func TestInit_TargetDirEnvOverride(t *testing.T) {
	viper.Reset()
	t.Setenv("XDG_CONFIG_HOME", "/tmp/nonexist")
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")
	t.Setenv("SKILL_KEEPER_TARGET_DIR", "/env/target")

	Init()

	if got := viper.GetString("target-dir"); got != "/env/target" {
		t.Errorf("target-dir = %q, want %q", got, "/env/target")
	}
}
