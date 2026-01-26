package cmd

import (
	"fmt"
	"os"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/lsp"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var lspExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export LSP servers to .lsp.json format",
	Long:  "Export all discovered LSP servers to .lsp.json format. Output goes to stdout by default, or to a file with -o.",
	Example: `  skill-keeper lsp export
  skill-keeper lsp export --name go
  skill-keeper lsp export --name go --name typescript
  skill-keeper lsp export -o .lsp.json
  skill-keeper lsp export --merge`,
	RunE: runLSPExport,
}

func init() {
	lspExportCmd.Flags().StringP("output", "o", "", "Output file path (default: stdout)")
	lspExportCmd.Flags().Bool("merge", false, "Merge with existing file instead of overwriting")
	lspExportCmd.Flags().StringSliceP("name", "n", nil, "Export only servers with these names (can be repeated)")
	lspCmd.AddCommand(lspExportCmd)
}

func runLSPExport(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	outputPath, _ := cmd.Flags().GetString("output")
	merge, _ := cmd.Flags().GetBool("merge")
	nameFilter, _ := cmd.Flags().GetStringSlice("name")

	servers, conflicts, err := lsp.LoadAllServers(pluginsDir)
	if err != nil {
		return fmt.Errorf("loading LSP servers: %w", err)
	}

	// Print conflict warnings to stderr
	for _, c := range conflicts {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: server %q from %s overrides server from %s\n",
			c.Name, c.NewServer.Source, c.OldServer.Source)
	}

	// Apply name filter
	if len(nameFilter) > 0 {
		servers = filterLSPServersByName(servers, nameFilter)
	}

	if len(servers) == 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "No LSP servers found")
		return nil
	}

	// If no output path, write to stdout
	if outputPath == "" {
		data, err := lsp.ToJSON(servers)
		if err != nil {
			return err
		}
		fmt.Fprint(cmd.OutOrStdout(), string(data))
		return nil
	}

	// Write to file
	if merge {
		// Merge with existing file
		mergeConflicts, err := lsp.MergeInto(outputPath, servers)
		if err != nil {
			return fmt.Errorf("merging into %s: %w", outputPath, err)
		}
		for _, c := range mergeConflicts {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: overwriting %q in %s (was from %s, now from %s)\n",
				c.Name, outputPath, c.OldServer.Source, c.NewServer.Source)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Merged %d LSP servers into %s\n", len(servers), outputPath)
	} else {
		// Check if file exists and warn if overwriting
		if _, err := os.Stat(outputPath); err == nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Overwriting %s (use --merge to preserve existing entries)\n", outputPath)
		}
		if err := lsp.WriteFile(outputPath, servers); err != nil {
			return fmt.Errorf("writing %s: %w", outputPath, err)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Exported %d LSP servers to %s\n", len(servers), outputPath)
	}

	return nil
}

func filterLSPServersByName(servers []plugin.LSPServer, names []string) []plugin.LSPServer {
	nameSet := make(map[string]bool)
	for _, n := range names {
		nameSet[n] = true
	}
	var filtered []plugin.LSPServer
	for _, s := range servers {
		if nameSet[s.Name] {
			filtered = append(filtered, s)
		}
	}
	return filtered
}
