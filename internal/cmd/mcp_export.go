package cmd

import (
	"fmt"
	"os"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/mcp"
	"github.com/spf13/cobra"
)

var mcpExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export MCP servers to .mcp.json format",
	Long:  "Export all discovered MCP servers to .mcp.json format. Output goes to stdout by default, or to a file with -o.",
	Example: `  skill-keeper mcp export              # Output to stdout
  skill-keeper mcp export -o .mcp.json  # Write to file
  skill-keeper mcp export --merge       # Merge with existing .mcp.json`,
	RunE: runMCPExport,
}

func init() {
	mcpExportCmd.Flags().StringP("output", "o", "", "Output file path (default: stdout)")
	mcpExportCmd.Flags().Bool("merge", false, "Merge with existing file instead of overwriting")
	mcpCmd.AddCommand(mcpExportCmd)
}

func runMCPExport(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	outputPath, _ := cmd.Flags().GetString("output")
	merge, _ := cmd.Flags().GetBool("merge")

	servers, conflicts, err := mcp.LoadAllServers(pluginsDir)
	if err != nil {
		return fmt.Errorf("loading MCP servers: %w", err)
	}

	// Print conflict warnings to stderr
	for _, c := range conflicts {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: server %q from %s overrides server from %s\n",
			c.Name, c.NewServer.Source, c.OldServer.Source)
	}

	if len(servers) == 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "No MCP servers found to export.")
		return nil
	}

	// If no output path, write to stdout
	if outputPath == "" {
		data, err := mcp.ToJSON(servers)
		if err != nil {
			return err
		}
		fmt.Fprint(cmd.OutOrStdout(), string(data))
		return nil
	}

	// Write to file
	if merge {
		// Merge with existing file
		mergeConflicts, err := mcp.MergeInto(outputPath, servers)
		if err != nil {
			return fmt.Errorf("merging into %s: %w", outputPath, err)
		}
		for _, c := range mergeConflicts {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: overwriting %q in %s (was from %s, now from %s)\n",
				c.Name, outputPath, c.OldServer.Source, c.NewServer.Source)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Merged %d MCP servers into %s\n", len(servers), outputPath)
	} else {
		// Check if file exists and warn if overwriting
		if _, err := os.Stat(outputPath); err == nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "Overwriting %s (use --merge to preserve existing entries)\n", outputPath)
		}
		if err := mcp.WriteFile(outputPath, servers); err != nil {
			return fmt.Errorf("writing %s: %w", outputPath, err)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "Exported %d MCP servers to %s\n", len(servers), outputPath)
	}

	return nil
}
