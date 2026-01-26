package cmd

import (
	"fmt"

	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/spf13/cobra"
)

var bundleShowCmd = &cobra.Command{
	Use:   "show <bundle-name>",
	Short: "Show details of a specific bundle",
	Long:  "Display bundle metadata and list all skills with their full paths.",
	Example: `  skill-keeper bundle show document-tools
  skill-keeper bundle show data-analysis`,
	Args: cobra.ExactArgs(1),
	RunE: runBundleShow,
}

func init() {
	bundleCmd.AddCommand(bundleShowCmd)
}

func runBundleShow(cmd *cobra.Command, args []string) error {
	name := args[0]
	bundlesDir := config.BundlesDir()

	b, err := bundle.Load(bundlesDir, name)
	if err != nil {
		return fmt.Errorf("bundle '%s' not found", name)
	}

	fmt.Printf("Bundle: %s\n", b.Name)
	fmt.Printf("Description: %s\n", b.Description)
	fmt.Println()

	fmt.Printf("Skills (%d):\n", len(b.Skills))
	for _, ref := range b.Skills {
		fmt.Printf("  %s\n", ref)
	}

	fmt.Println()
	fmt.Printf("Commands (%d):\n", len(b.Commands))
	for _, ref := range b.Commands {
		fmt.Printf("  %s\n", ref)
	}

	fmt.Println()
	fmt.Printf("Agents (%d):\n", len(b.Agents))
	for _, ref := range b.Agents {
		fmt.Printf("  %s\n", ref)
	}

	fmt.Println()
	fmt.Printf("Hooks (%d repos):\n", len(b.Hooks))
	for _, repoName := range b.Hooks {
		fmt.Printf("  %s\n", repoName)
	}

	fmt.Println()
	fmt.Printf("MCP Servers (%d):\n", len(b.MCPServers))
	for _, name := range b.MCPServers {
		fmt.Printf("  %s\n", name)
	}

	fmt.Println()
	fmt.Printf("LSP Servers (%d):\n", len(b.LSPServers))
	for _, name := range b.LSPServers {
		fmt.Printf("  %s\n", name)
	}

	return nil
}
