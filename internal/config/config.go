package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Init initializes Viper configuration with defaults, config file, and env vars.
func Init() {
	viper.SetDefault("plugins-dir", DefaultPluginsDir())
	viper.SetDefault("link-dir", DefaultLinkDir())
	viper.SetDefault("commands-link-dir", DefaultCommandsLinkDir())
	viper.SetDefault("agents-link-dir", DefaultAgentsLinkDir())

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(ConfigDir())

	viper.SetEnvPrefix("SKILL_KEEPER")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	// Read config file if it exists, ignore error if not found
	_ = viper.ReadInConfig()
}

// PluginsDir returns the configured plugins directory.
func PluginsDir() string {
	return viper.GetString("plugins-dir")
}

// LinkDir returns the configured link directory for skills.
func LinkDir() string {
	return viper.GetString("link-dir")
}

// CommandsLinkDir returns the configured link directory for commands.
func CommandsLinkDir() string {
	return viper.GetString("commands-link-dir")
}

// AgentsLinkDir returns the configured link directory for agents.
func AgentsLinkDir() string {
	return viper.GetString("agents-link-dir")
}
