package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration and create required directories",
	Long:  "Creates the configuration directory, bundles directory, default config file, and plugins directory.",
	Example: `  skill-keeper init
  skill-keeper init --plugins-dir ~/my-plugins
  skill-keeper init --target-dir .my-claude`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().String("plugins-dir", "", "Override default plugins directory in generated config")
	initCmd.Flags().String("target-dir", "", "Override default target directory in generated config")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	configDir := config.ConfigDir()
	bundlesDir := config.BundlesDir()
	configFile := config.ConfigFilePath()

	pluginsDir := config.DefaultPluginsDir()
	if flag := cmd.Flag("plugins-dir"); flag != nil && flag.Changed {
		pluginsDir = flag.Value.String()
	}

	targetDir := config.DefaultTargetDir()
	if flag := cmd.Flag("target-dir"); flag != nil && flag.Changed {
		targetDir = flag.Value.String()
	}

	// Create config directory
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	fmt.Printf("Created configuration directory: %s\n", configDir)

	// Create bundles directory
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		return fmt.Errorf("failed to create bundles directory: %w", err)
	}
	fmt.Printf("Created bundles directory: %s\n", bundlesDir)

	// Create config file if it doesn't exist
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		content := fmt.Sprintf("# skill-keeper configuration\nplugins-dir: %s\ntarget-dir: %s\n",
			pluginsDir, targetDir)
		if err := os.WriteFile(configFile, []byte(content), 0o644); err != nil {
			return fmt.Errorf("failed to create config file: %w", err)
		}
		fmt.Printf("Created config file: %s\n", configFile)
	} else {
		fmt.Printf("Config file already exists: %s\n", configFile)
	}

	// Create plugins directory
	absPluginsDir := pluginsDir
	if !filepath.IsAbs(absPluginsDir) {
		home, _ := os.UserHomeDir()
		absPluginsDir = filepath.Join(home, absPluginsDir)
	}
	if err := os.MkdirAll(absPluginsDir, 0o755); err != nil {
		return fmt.Errorf("failed to create plugins directory: %w", err)
	}
	fmt.Printf("Created plugins directory: %s\n", pluginsDir)

	fmt.Println()
	fmt.Println("Configuration complete. Run 'skill-keeper clone <repo-url>' to add plugin repositories.")

	// Update viper with the plugins-dir and target-dir so subsequent commands use them
	viper.Set("plugins-dir", pluginsDir)
	viper.Set("target-dir", targetDir)

	return nil
}
