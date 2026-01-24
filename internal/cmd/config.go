package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show configuration locations and current values",
	Example: `  skill-keeper config
  skill-keeper config --json`,
	RunE: runConfig,
}

func init() {
	configCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(configCmd)
}

func runConfig(cmd *cobra.Command, args []string) error {
	jsonFlag, _ := cmd.Flags().GetBool("json")

	if jsonFlag {
		data := map[string]string{
			"config-file":    config.ConfigFilePath(),
			"bundles-dir":    config.BundlesDir(),
			"plugins-dir":    viper.GetString("plugins-dir"),
			"link-dir":       viper.GetString("link-dir"),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	}

	fmt.Printf("Configuration file: %s\n", config.ConfigFilePath())
	fmt.Printf("Bundles directory: %s\n", config.BundlesDir())
	fmt.Printf("Plugins directory: %s\n", viper.GetString("plugins-dir"))
	fmt.Printf("Default link directory: %s\n", viper.GetString("link-dir"))
	fmt.Println()
	fmt.Println("Current settings:")
	fmt.Printf("  plugins-dir: %s\n", viper.GetString("plugins-dir"))
	fmt.Printf("  link-dir: %s\n", viper.GetString("link-dir"))

	return nil
}
