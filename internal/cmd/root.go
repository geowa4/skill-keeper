package cmd

import (
	"os"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "skill-keeper",
	Short: "Manage Claude Code skills",
	Long:  "A CLI tool for managing Claude Code skills with interactive TUI support.",
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(config.Init)
}
