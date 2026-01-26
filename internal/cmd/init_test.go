package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestInitCommand(t *testing.T) {
	// Set up temp directories
	tmpDir := t.TempDir()
	configHome := filepath.Join(tmpDir, "config")
	dataHome := filepath.Join(tmpDir, "data")

	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_DATA_HOME", dataHome)

	viper.Reset()

	// Execute init command
	rootCmd.SetArgs([]string{"init"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	// Verify config directory was created
	configDir := filepath.Join(configHome, "skill-keeper")
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		t.Errorf("config directory not created: %s", configDir)
	}

	// Verify bundles directory was created
	bundlesDir := filepath.Join(configDir, "bundles")
	if _, err := os.Stat(bundlesDir); os.IsNotExist(err) {
		t.Errorf("bundles directory not created: %s", bundlesDir)
	}

	// Verify config file was created
	configFile := filepath.Join(configDir, "config.yaml")
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		t.Errorf("config file not created: %s", configFile)
	}

	// Verify plugins directory was created
	pluginsDir := filepath.Join(dataHome, "skill-keeper", "plugins")
	if _, err := os.Stat(pluginsDir); os.IsNotExist(err) {
		t.Errorf("plugins directory not created: %s", pluginsDir)
	}
}

func TestInitCommand_WithPluginsDir(t *testing.T) {
	tmpDir := t.TempDir()
	configHome := filepath.Join(tmpDir, "config")
	customPlugins := filepath.Join(tmpDir, "my-plugins")

	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmpDir, "data"))

	viper.Reset()

	rootCmd.SetArgs([]string{"init", "--plugins-dir", customPlugins})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	// Verify custom plugins directory was created
	if _, err := os.Stat(customPlugins); os.IsNotExist(err) {
		t.Errorf("custom plugins directory not created: %s", customPlugins)
	}

	// Verify config file contains custom plugins dir
	configFile := filepath.Join(configHome, "skill-keeper", "config.yaml")
	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}
	if !contains(string(content), customPlugins) {
		t.Errorf("config file does not contain custom plugins dir %q:\n%s", customPlugins, content)
	}
}

func TestInitCommand_WithTargetDir(t *testing.T) {
	tmpDir := t.TempDir()
	configHome := filepath.Join(tmpDir, "config")
	customTargetDir := ".my-claude"

	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmpDir, "data"))

	viper.Reset()

	rootCmd.SetArgs([]string{"init", "--target-dir", customTargetDir})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	// Verify config file contains custom target dir
	configFile := filepath.Join(configHome, "skill-keeper", "config.yaml")
	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}
	if !contains(string(content), "target-dir: "+customTargetDir) {
		t.Errorf("config file does not contain custom target dir %q:\n%s", customTargetDir, content)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
