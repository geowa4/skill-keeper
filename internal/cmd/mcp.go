package cmd

import "github.com/spf13/cobra"

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Manage MCP servers",
	Long:  "List, add, export, and manage Model Context Protocol (MCP) servers from plugins and user configuration.",
	Example: `  skill-keeper mcp list
  skill-keeper mcp list --source plugin
  skill-keeper mcp add
  skill-keeper mcp add my-server --type stdio --command npx
  skill-keeper mcp export
  skill-keeper mcp export --name github-tools
  skill-keeper mcp export -o .mcp.json`,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}
