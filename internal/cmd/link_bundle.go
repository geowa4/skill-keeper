package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/symlink"
	"github.com/spf13/cobra"
)

var linkBundleCmd = &cobra.Command{
	Use:   "bundle <bundle-name>",
	Short: "Link all skills defined in a bundle",
	Long:  "Load a bundle definition and create symlinks for all skills in it.",
	Example: `  skill-keeper link bundle document-tools
  skill-keeper link bundle data-analysis --dir ./project/.claude/skills`,
	Args: cobra.ExactArgs(1),
	RunE: runLinkBundle,
}

func init() {
	linkBundleCmd.Flags().String("dir", "", "Override link directory")
	linkCmd.AddCommand(linkBundleCmd)
}

func runLinkBundle(cmd *cobra.Command, args []string) error {
	name := args[0]
	bundlesDir := config.BundlesDir()
	pluginsDir := config.PluginsDir()
	linkDir := config.LinkDir()

	if dir, _ := cmd.Flags().GetString("dir"); dir != "" {
		linkDir = dir
	}

	b, err := bundle.Load(bundlesDir, name)
	if err != nil {
		return fmt.Errorf("bundle '%s' not found", name)
	}

	if len(b.Skills) == 0 {
		return fmt.Errorf("bundle '%s' has no skills defined", name)
	}

	// Verify all skills exist before linking any
	skillPaths := bundle.ResolveSkillPaths(b, pluginsDir)
	for i, path := range skillPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("skill path not found: %s (from bundle reference '%s')", path, b.Skills[i])
		}
	}

	// Create all symlinks
	var linked []string
	for i, path := range skillPaths {
		skillName := bundle.SkillName(b.Skills[i])
		linkPath := filepath.Join(linkDir, skillName)
		if err := symlink.Create(linkPath, path); err != nil {
			return fmt.Errorf("linking skill '%s': %w", skillName, err)
		}
		linked = append(linked, skillName)
	}

	if output.IsInteractive() {
		fmt.Printf("Linked %d skills from bundle '%s':\n", len(linked), name)
		for i, skillName := range linked {
			fmt.Printf("  %s -> %s\n", skillName, skillPaths[i])
		}
	} else {
		for _, skillName := range linked {
			fmt.Println(skillName)
		}
	}

	return nil
}
