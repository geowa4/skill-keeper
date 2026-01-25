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

	selected := result.SelectedSkills()
	if len(selected) == 0 {
		fmt.Println("No skills selected.")
		return nil
	}

	if dryRun {
		fmt.Printf("Would link %d skill%s to %s:\n", len(selected), pluralS(len(selected)), linkDir)
		for _, s := range selected {
			fmt.Printf("  %s -> %s\n", s.Name, s.ItemPath)
		}
		return nil
	}

	for _, s := range selected {
		linkPath := filepath.Join(linkDir, s.Name)
		if err := symlink.Create(linkPath, s.ItemPath); err != nil {
			return fmt.Errorf("linking skill %s: %w", s.Name, err)
		}
	}

	fmt.Printf("Linked %d skill%s to %s/:\n", len(selected), pluralS(len(selected)), linkDir)
	for _, s := range selected {
		fmt.Printf("  %s -> %s\n", s.Name, s.ItemPath)
	}
	return nil
}

func buildTreeFromRepos(repos []plugin.Repository) []*tui.TreeNode {
	var roots []*tui.TreeNode
	for _, repo := range repos {
		repoNode := &tui.TreeNode{
			Name:     repo.Name,
			Expanded: true,
		}
		for _, p := range repo.Marketplace.Plugins {
			pluginNode := &tui.TreeNode{
				Name: p.Name,
			}
			skills := plugin.ResolveSkills(repo)
			for _, s := range skills {
				if s.PluginName == p.Name {
					skillNode := &tui.TreeNode{
						Name:       s.Name,
						NodeType:   tui.NodeTypeSkill,
						ItemPath:   s.Path,
						RepoName:   s.RepoName,
						PluginName: s.PluginName,
					}
					pluginNode.Children = append(pluginNode.Children, skillNode)
				}
			}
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
