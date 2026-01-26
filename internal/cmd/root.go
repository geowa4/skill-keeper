package cmd

import (
	"os"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "skill-keeper",
	Short: "Manage Claude Code plugins",
	Long:  "A CLI tool for managing Claude Code plugins with interactive TUI support. Manages skills, commands, agents, hooks, MCP servers, and LSP servers.",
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
