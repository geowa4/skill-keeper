package cmd

import "github.com/spf13/cobra"

var lspCmd = &cobra.Command{
	Use:   "lsp",
	Short: "Manage LSP servers",
	Long:  "List, add, export, and manage Language Server Protocol (LSP) servers from plugins and user configuration.",
	Example: `  skill-keeper lsp list
  skill-keeper lsp list --source plugin
  skill-keeper lsp add
  skill-keeper lsp add my-lsp --command gopls --ext-lang ".go=go"
  skill-keeper lsp export
  skill-keeper lsp export --name go
  skill-keeper lsp export -o .lsp.json`,
}

func init() {
	rootCmd.AddCommand(lspCmd)
}
