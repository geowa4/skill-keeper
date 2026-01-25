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

	expectedLink := filepath.Join(".", ".claude", "skills")
	if got := viper.GetString("link-dir"); got != expectedLink {
		t.Errorf("link-dir = %q, want %q", got, expectedLink)
	}

	expectedCommandsLink := filepath.Join(".", ".claude", "commands")
	if got := viper.GetString("commands-link-dir"); got != expectedCommandsLink {
		t.Errorf("commands-link-dir = %q, want %q", got, expectedCommandsLink)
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
	configContent := "plugins-dir: /custom/plugins\nlink-dir: /custom/links\ncommands-link-dir: /custom/commands\n"
	if err := os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(configContent), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_CONFIG_HOME", tmpDir)
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")

	Init()

	if got := viper.GetString("plugins-dir"); got != "/custom/plugins" {
		t.Errorf("plugins-dir = %q, want %q", got, "/custom/plugins")
	}
	if got := viper.GetString("link-dir"); got != "/custom/links" {
		t.Errorf("link-dir = %q, want %q", got, "/custom/links")
	}
	if got := viper.GetString("commands-link-dir"); got != "/custom/commands" {
		t.Errorf("commands-link-dir = %q, want %q", got, "/custom/commands")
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

func TestLinkDir(t *testing.T) {
	viper.Reset()
	viper.Set("link-dir", "/test/links")
	if got := LinkDir(); got != "/test/links" {
		t.Errorf("LinkDir() = %q, want %q", got, "/test/links")
	}
}

func TestCommandsLinkDir(t *testing.T) {
	viper.Reset()
	viper.Set("commands-link-dir", "/test/commands")
	if got := CommandsLinkDir(); got != "/test/commands" {
		t.Errorf("CommandsLinkDir() = %q, want %q", got, "/test/commands")
	}
}

func TestInit_CommandsLinkDirEnvOverride(t *testing.T) {
	viper.Reset()
	t.Setenv("XDG_CONFIG_HOME", "/tmp/nonexist")
	t.Setenv("XDG_DATA_HOME", "/tmp/test-data")
	t.Setenv("SKILL_KEEPER_COMMANDS_LINK_DIR", "/env/commands")

	Init()

	if got := viper.GetString("commands-link-dir"); got != "/env/commands" {
		t.Errorf("commands-link-dir = %q, want %q", got, "/env/commands")
	}
}
