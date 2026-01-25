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
	linkBundleCmd.Flags().String("commands-dir", "", "Override commands link directory")
	linkCmd.AddCommand(linkBundleCmd)
}

func runLinkBundle(cmd *cobra.Command, args []string) error {
	name := args[0]
	bundlesDir := config.BundlesDir()
	pluginsDir := config.PluginsDir()
	linkDir := config.LinkDir()
	commandsLinkDir := config.CommandsLinkDir()

	if dir, _ := cmd.Flags().GetString("dir"); dir != "" {
		linkDir = dir
	}
	if dir, _ := cmd.Flags().GetString("commands-dir"); dir != "" {
		commandsLinkDir = dir
	}

	b, err := bundle.Load(bundlesDir, name)
	if err != nil {
		return fmt.Errorf("bundle '%s' not found", name)
	}

	if len(b.Skills) == 0 && len(b.Commands) == 0 {
		return fmt.Errorf("bundle '%s' has no skills or commands defined", name)
	}

	// Verify all skills exist before linking any
	skillPaths := bundle.ResolveSkillPaths(b, pluginsDir)
	for i, path := range skillPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("skill path not found: %s (from bundle reference '%s')", path, b.Skills[i])
		}
	}

	// Verify all commands exist before linking any
	commandPaths := bundle.ResolveCommandPaths(b, pluginsDir)
	for i, path := range commandPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return fmt.Errorf("command path not found: %s (from bundle reference '%s')", path, b.Commands[i])
		}
	}

	// Create all skill symlinks
	var linkedSkills []string
	for i, path := range skillPaths {
		skillName := bundle.SkillName(b.Skills[i])
		linkPath := filepath.Join(linkDir, skillName)
		if err := symlink.Create(linkPath, path); err != nil {
			return fmt.Errorf("linking skill '%s': %w", skillName, err)
		}
		linkedSkills = append(linkedSkills, skillName)
	}

	// Create all command symlinks
	var linkedCommands []string
	for i, path := range commandPaths {
		commandName := bundle.CommandName(b.Commands[i])
		linkPath := filepath.Join(commandsLinkDir, commandName+".md")
		if err := symlink.Create(linkPath, path); err != nil {
			return fmt.Errorf("linking command '%s': %w", commandName, err)
		}
		linkedCommands = append(linkedCommands, commandName)
	}

	if output.IsInteractive() {
		totalItems := len(linkedSkills) + len(linkedCommands)
		fmt.Printf("Linked %d items from bundle '%s':\n", totalItems, name)
		if len(linkedSkills) > 0 {
			fmt.Println("\nSkills:")
			for i, skillName := range linkedSkills {
				fmt.Printf("  %s -> %s\n", skillName, skillPaths[i])
			}
		}
		if len(linkedCommands) > 0 {
			fmt.Println("\nCommands:")
			for i, commandName := range linkedCommands {
				fmt.Printf("  %s -> %s\n", commandName, commandPaths[i])
			}
		}
	} else {
		for _, skillName := range linkedSkills {
			fmt.Println(skillName)
		}
		for _, commandName := range linkedCommands {
			fmt.Println(commandName)
		}
	}

	return nil
}
