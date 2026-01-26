package cmd

import "github.com/spf13/cobra"

var bundleCmd = &cobra.Command{
	Use:   "bundle",
	Short: "Manage resource bundles",
	Long:  "Create, list, and manage named collections of skills, commands, agents, hooks, MCP servers, and LSP servers.",
	Example: `  skill-keeper bundle list
  skill-keeper bundle show document-tools
  skill-keeper bundle create`,
}

func init() {
	rootCmd.AddCommand(bundleCmd)
}
