package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/spf13/cobra"
)

var bundleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all defined bundles",
	Long:  "List all bundle definitions from the bundles directory.",
	Example: `  skill-keeper bundle list
  skill-keeper bundle list --json`,
	RunE: runBundleList,
}

func init() {
	bundleListCmd.Flags().Bool("json", false, "Output as JSON")
	bundleCmd.AddCommand(bundleListCmd)
}

func runBundleList(cmd *cobra.Command, args []string) error {
	bundlesDir := config.BundlesDir()
	jsonOutput, _ := cmd.Flags().GetBool("json")

	bundles, err := bundle.List(bundlesDir)
	if err != nil {
		return err
	}

	if len(bundles) == 0 {
		if output.IsInteractive() {
			fmt.Println("No bundles defined.")
			fmt.Printf("Run 'skill-keeper bundle create' to create one.\n")
		}
		return nil
	}

	if jsonOutput {
		data, err := json.MarshalIndent(bundles, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling JSON: %w", err)
		}
		fmt.Println(string(data))
		return nil
	}

	if output.IsInteractive() {
		fmt.Println("Bundles:")
		fmt.Println()
		for _, b := range bundles {
			fmt.Println(b.Name)
			fmt.Printf("  %s\n", b.Description)
			if len(b.Skills) > 0 {
				fmt.Printf("  %d skill%s: %s\n", len(b.Skills), pluralS(len(b.Skills)), skillNamesList(b))
			}
			if len(b.Commands) > 0 {
				fmt.Printf("  %d command%s: %s\n", len(b.Commands), pluralS(len(b.Commands)), commandNamesList(b))
			}
			if len(b.MCPServers) > 0 {
				fmt.Printf("  %d mcp server%s: %s\n", len(b.MCPServers), pluralS(len(b.MCPServers)), mcpServerNamesList(b))
			}
			fmt.Println()
		}
	} else {
		for _, b := range bundles {
			fmt.Printf("%s\t%d\t%d\t%d\t%s\n", b.Name, len(b.Skills), len(b.Commands), len(b.MCPServers), b.Description)
		}
	}

	return nil
}

func skillNamesList(b bundle.Bundle) string {
	names := make([]string, len(b.Skills))
	for i, ref := range b.Skills {
		names[i] = bundle.SkillName(ref)
	}
	result := ""
	for i, name := range names {
		if i > 0 {
			result += ", "
		}
		result += name
	}
	return result
}

func commandNamesList(b bundle.Bundle) string {
	names := make([]string, len(b.Commands))
	for i, ref := range b.Commands {
		names[i] = bundle.CommandName(ref)
	}
	result := ""
	for i, name := range names {
		if i > 0 {
			result += ", "
		}
		result += name
	}
	return result
}

func mcpServerNamesList(b bundle.Bundle) string {
	result := ""
	for i, name := range b.MCPServers {
		if i > 0 {
			result += ", "
		}
		result += name
	}
	return result
}
