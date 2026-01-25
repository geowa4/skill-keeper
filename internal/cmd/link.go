package cmd

import (
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/geowa4/skill-keeper/internal/symlink"
	"github.com/geowa4/skill-keeper/internal/tui"
	"github.com/spf13/cobra"
)

var linkCmd = &cobra.Command{
	Use:   "link",
	Short: "Link skills to project directory",
	Long:  "Create symlinks to skills in the link directory. When run interactively without a subcommand, displays a tree selection UI.",
	Example: `  skill-keeper link
  skill-keeper link --dir ./my-project/.claude/skills
  skill-keeper link --dry-run`,
	RunE: runLinkInteractive,
}

func init() {
	linkCmd.Flags().String("dir", "", "Override link directory")
	linkCmd.Flags().String("commands-dir", "", "Override commands link directory")
	linkCmd.Flags().Bool("dry-run", false, "Show what would be linked without creating symlinks")
	rootCmd.AddCommand(linkCmd)
}

func runLinkInteractive(cmd *cobra.Command, args []string) error {
	if !output.IsInteractive() {
		return fmt.Errorf("interactive mode required; use 'skill-keeper link skill <name>' or 'skill-keeper link bundle <name>' for non-interactive usage")
	}

	pluginsDir := config.PluginsDir()
	linkDir := config.LinkDir()
	if dir, _ := cmd.Flags().GetString("dir"); dir != "" {
		linkDir = dir
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return err
	}
	if len(repos) == 0 {
		return fmt.Errorf("no repositories found in %s; run 'skill-keeper clone <url>' first", pluginsDir)
	}

	roots := buildTreeFromRepos(repos)
	model := tui.NewTreeModel(roots)

	p := tea.NewProgram(model)
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	result := finalModel.(tui.TreeModel)
	if !result.Confirmed() {
		return nil
	}

	items := result.SelectedItems()
	totalCount := len(items.Skills) + len(items.Commands)
	if totalCount == 0 {
		fmt.Println("No skills or commands selected.")
		return nil
	}

	commandsLinkDir := config.CommandsLinkDir()
	if dir, _ := cmd.Flags().GetString("commands-dir"); dir != "" {
		commandsLinkDir = dir
	}

	if dryRun {
		if len(items.Skills) > 0 {
			fmt.Printf("Would link %d skill%s to %s:\n", len(items.Skills), pluralS(len(items.Skills)), linkDir)
			for _, s := range items.Skills {
				fmt.Printf("  %s -> %s\n", s.Name, s.ItemPath)
			}
		}
		if len(items.Commands) > 0 {
			fmt.Printf("Would link %d command%s to %s:\n", len(items.Commands), pluralS(len(items.Commands)), commandsLinkDir)
			for _, c := range items.Commands {
				fmt.Printf("  %s -> %s\n", c.Name, c.ItemPath)
			}
		}
		return nil
	}

	// Link skills
	for _, s := range items.Skills {
		linkPath := filepath.Join(linkDir, s.Name)
		if err := symlink.Create(linkPath, s.ItemPath); err != nil {
			return fmt.Errorf("linking skill %s: %w", s.Name, err)
		}
	}

	// Link commands
	for _, c := range items.Commands {
		linkPath := filepath.Join(commandsLinkDir, c.Name+".md")
		if err := symlink.Create(linkPath, c.ItemPath); err != nil {
			return fmt.Errorf("linking command %s: %w", c.Name, err)
		}
	}

	// Print success messages
	if len(items.Skills) > 0 {
		fmt.Printf("Linked %d skill%s to %s/:\n", len(items.Skills), pluralS(len(items.Skills)), linkDir)
		for _, s := range items.Skills {
			fmt.Printf("  %s -> %s\n", s.Name, s.ItemPath)
		}
	}
	if len(items.Commands) > 0 {
		fmt.Printf("Linked %d command%s to %s/:\n", len(items.Commands), pluralS(len(items.Commands)), commandsLinkDir)
		for _, c := range items.Commands {
			fmt.Printf("  %s -> %s\n", c.Name, c.ItemPath)
		}
	}
	return nil
}

func buildTreeFromRepos(repos []plugin.Repository) []*tui.TreeNode {
	var roots []*tui.TreeNode
	for _, repo := range repos {
		repoNode := &tui.TreeNode{
			Name:     repo.Name,
			NodeType: tui.NodeTypeRepo,
			Expanded: true,
		}
		for _, p := range repo.Marketplace.Plugins {
			pluginNode := &tui.TreeNode{
				Name:     p.Name,
				NodeType: tui.NodeTypePlugin,
			}

			// Resolve skills and commands for this plugin
			skills := plugin.ResolveSkills(repo)
			commands := plugin.ResolveCommands(repo)

			// Filter skills for this plugin
			var pluginSkills []plugin.Skill
			for _, s := range skills {
				if s.PluginName == p.Name {
					pluginSkills = append(pluginSkills, s)
				}
			}

			// Filter commands for this plugin
			var pluginCommands []plugin.Command
			for _, c := range commands {
				if c.PluginName == p.Name {
					pluginCommands = append(pluginCommands, c)
				}
			}

			// Create Skills category node if there are skills
			if len(pluginSkills) > 0 {
				skillsCategoryNode := &tui.TreeNode{
					Name:     "Skills",
					NodeType: tui.NodeTypeCategory,
					Expanded: true,
				}
				for _, s := range pluginSkills {
					skillNode := &tui.TreeNode{
						Name:       s.Name,
						NodeType:   tui.NodeTypeSkill,
						ItemPath:   s.Path,
						RepoName:   s.RepoName,
						PluginName: s.PluginName,
					}
					skillsCategoryNode.Children = append(skillsCategoryNode.Children, skillNode)
				}
				pluginNode.Children = append(pluginNode.Children, skillsCategoryNode)
			}

			// Create Commands category node if there are commands
			if len(pluginCommands) > 0 {
				commandsCategoryNode := &tui.TreeNode{
					Name:     "Commands",
					NodeType: tui.NodeTypeCategory,
					Expanded: true,
				}
				for _, c := range pluginCommands {
					commandNode := &tui.TreeNode{
						Name:       c.Name,
						NodeType:   tui.NodeTypeCommand,
						ItemPath:   c.Path,
						RepoName:   c.RepoName,
						PluginName: c.PluginName,
					}
					commandsCategoryNode.Children = append(commandsCategoryNode.Children, commandNode)
				}
				pluginNode.Children = append(pluginNode.Children, commandsCategoryNode)
			}

			// Only add plugin node if it has skills or commands
			if len(pluginNode.Children) > 0 {
				repoNode.Children = append(repoNode.Children, pluginNode)
			}
		}
		if len(repoNode.Children) > 0 {
			roots = append(roots, repoNode)
		}
	}
	return roots
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
