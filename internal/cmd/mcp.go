package cmd

import "github.com/spf13/cobra"

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Manage MCP servers",
	Long:  "List, export, and manage Model Context Protocol (MCP) servers from plugins and user configuration.",
	Example: `  skill-keeper mcp list
  skill-keeper mcp list --json
  skill-keeper mcp export
  skill-keeper mcp export -o .mcp.json`,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}
