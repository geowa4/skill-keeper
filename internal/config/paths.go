package config

import (
	"os"
	"path/filepath"
)

// ConfigDir returns the skill-keeper configuration directory.
// Uses XDG_CONFIG_HOME if set, otherwise defaults to ~/.config/skill-keeper.
func ConfigDir() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "skill-keeper")
}

// DataDir returns the default data directory for skill-keeper.
// Uses XDG_DATA_HOME if set, otherwise defaults to ~/.local/share/skill-keeper.
func DataDir() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "skill-keeper")
}

// BundlesDir returns the directory for bundle definitions.
func BundlesDir() string {
	return filepath.Join(ConfigDir(), "bundles")
}

// ConfigFilePath returns the path to the main config file.
func ConfigFilePath() string {
	return filepath.Join(ConfigDir(), "config.yaml")
}

// DefaultPluginsDir returns the default plugins directory.
func DefaultPluginsDir() string {
	return filepath.Join(DataDir(), "plugins")
}

// DefaultLinkDir returns the default link directory for skills.
func DefaultLinkDir() string {
	return filepath.Join(".", ".claude", "skills")
}

// DefaultCommandsLinkDir returns the default link directory for commands.
func DefaultCommandsLinkDir() string {
	return filepath.Join(".", ".claude", "commands")
}

// DefaultAgentsLinkDir returns the default link directory for agents.
func DefaultAgentsLinkDir() string {
	return filepath.Join(".", ".claude", "agents")
}
