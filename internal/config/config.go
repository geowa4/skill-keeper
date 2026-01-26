package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Init initializes Viper configuration with defaults, config file, and env vars.
func Init() {
	viper.SetDefault("plugins-dir", DefaultPluginsDir())
	viper.SetDefault("target-dir", DefaultTargetDir())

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

// TargetDir returns the configured target directory for linking skills, commands, and agents.
func TargetDir() string {
	return viper.GetString("target-dir")
}
