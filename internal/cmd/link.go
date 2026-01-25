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
	linkCmd.Flags().StringSlice("skill", nil, "Link specific skill(s) by name")
	linkCmd.Flags().StringSlice("command", nil, "Link specific command(s) by name")
	linkCmd.Flags().String("plugin", "", "Link all skills and commands from a plugin")
	linkCmd.Flags().String("repo", "", "Disambiguate by specifying repository")
	rootCmd.AddCommand(linkCmd)
}

func runLinkInteractive(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	linkDir := config.LinkDir()
	if dir, _ := cmd.Flags().GetString("dir"); dir != "" {
		linkDir = dir
	}
	commandsLinkDir := config.CommandsLinkDir()
	if dir, _ := cmd.Flags().GetString("commands-dir"); dir != "" {
		commandsLinkDir = dir
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	// Check for non-interactive flag usage
	skillNames, _ := cmd.Flags().GetStringSlice("skill")
	commandNames, _ := cmd.Flags().GetStringSlice("command")
	pluginName, _ := cmd.Flags().GetString("plugin")
	repoFilter, _ := cmd.Flags().GetString("repo")

	// If any non-interactive flags are provided, handle them
	if len(skillNames) > 0 || len(commandNames) > 0 || pluginName != "" {
		return runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, skillNames, commandNames, pluginName, repoFilter, dryRun)
	}

	// Otherwise, require interactive mode
	if !output.IsInteractive() {
		return fmt.Errorf("interactive mode required; use 'skill-keeper link skill <name>' or 'skill-keeper link bundle <name>' for non-interactive usage")
	}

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

func runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir string, skillNames, commandNames []string, pluginName, repoFilter string, dryRun bool) error {
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return err
	}
	if len(repos) == 0 {
		return fmt.Errorf("no repositories found in %s; run 'skill-keeper clone <url>' first", pluginsDir)
	}

	var skillsToLink []plugin.Skill
	var commandsToLink []plugin.Command

	// Handle --plugin flag
	if pluginName != "" {
		for _, repo := range repos {
			if repoFilter != "" && repo.Name != repoFilter {
				continue
			}
			// Check if this plugin exists in this repo
			hasPlugin := false
			for _, p := range repo.Marketplace.Plugins {
				if p.Name == pluginName {
					hasPlugin = true
					break
				}
			}
			if !hasPlugin {
				continue
			}

			// Resolve all skills for this plugin
			skills := plugin.ResolveSkills(repo)
			for _, s := range skills {
				if s.PluginName == pluginName {
					skillsToLink = append(skillsToLink, s)
				}
			}

			// Resolve all commands for this plugin
			commands := plugin.ResolveCommands(repo)
			for _, c := range commands {
				if c.PluginName == pluginName {
					commandsToLink = append(commandsToLink, c)
				}
			}
		}

		if len(skillsToLink) == 0 && len(commandsToLink) == 0 {
			if repoFilter != "" {
				return fmt.Errorf("plugin '%s' not found in repository '%s'", pluginName, repoFilter)
			}
			return fmt.Errorf("plugin '%s' not found", pluginName)
		}
	}

	// Handle --skill flags
	for _, skillName := range skillNames {
		matches := findSkillMatches(repos, skillName, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("skill '%s' not found", skillName)
		case 1:
			skillsToLink = append(skillsToLink, matches[0])
		default:
			return ambiguousSkillError(skillName, matches)
		}
	}

	// Handle --command flags
	for _, commandName := range commandNames {
		matches := findCommandMatches(repos, commandName, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("command '%s' not found", commandName)
		case 1:
			commandsToLink = append(commandsToLink, matches[0])
		default:
			return ambiguousCommandError(commandName, matches)
		}
	}

	// Validate we have something to link
	if len(skillsToLink) == 0 && len(commandsToLink) == 0 {
		return fmt.Errorf("no skills or commands specified to link")
	}

	// Dry-run output
	if dryRun {
		if len(skillsToLink) > 0 {
			fmt.Printf("Would link %d skill%s to %s:\n", len(skillsToLink), pluralS(len(skillsToLink)), linkDir)
			for _, s := range skillsToLink {
				fmt.Printf("  %s -> %s\n", s.Name, s.Path)
			}
		}
		if len(commandsToLink) > 0 {
			fmt.Printf("Would link %d command%s to %s:\n", len(commandsToLink), pluralS(len(commandsToLink)), commandsLinkDir)
			for _, c := range commandsToLink {
				fmt.Printf("  %s -> %s\n", c.Name, c.Path)
			}
		}
		return nil
	}

	// Actually link skills
	for _, s := range skillsToLink {
		linkPath := filepath.Join(linkDir, s.Name)
		if err := symlink.Create(linkPath, s.Path); err != nil {
			return fmt.Errorf("linking skill %s: %w", s.Name, err)
		}
	}

	// Actually link commands
	for _, c := range commandsToLink {
		linkPath := filepath.Join(commandsLinkDir, c.Name+".md")
		if err := symlink.Create(linkPath, c.Path); err != nil {
			return fmt.Errorf("linking command %s: %w", c.Name, err)
		}
	}

	// Print success messages
	if len(skillsToLink) > 0 {
		if output.IsInteractive() {
			fmt.Printf("Linked %d skill%s to %s/:\n", len(skillsToLink), pluralS(len(skillsToLink)), linkDir)
			for _, s := range skillsToLink {
				fmt.Printf("  %s -> %s\n", s.Name, s.Path)
			}
		} else {
			for _, s := range skillsToLink {
				fmt.Println(s.Name)
			}
		}
	}
	if len(commandsToLink) > 0 {
		if output.IsInteractive() {
			fmt.Printf("Linked %d command%s to %s/:\n", len(commandsToLink), pluralS(len(commandsToLink)), commandsLinkDir)
			for _, c := range commandsToLink {
				fmt.Printf("  %s -> %s\n", c.Name, c.Path)
			}
		} else {
			for _, c := range commandsToLink {
				fmt.Println(c.Name)
			}
		}
	}

	return nil
}

func findCommandMatches(repos []plugin.Repository, commandName, repoFilter string) []plugin.Command {
	var matches []plugin.Command
	for _, repo := range repos {
		if repoFilter != "" && repo.Name != repoFilter {
			continue
		}
		commands := plugin.ResolveCommands(repo)
		for _, c := range commands {
			if c.Name == commandName {
				matches = append(matches, c)
			}
		}
	}
	return matches
}

func ambiguousCommandError(commandName string, matches []plugin.Command) error {
	msg := fmt.Sprintf("Multiple commands named '%s' found:", commandName)
	for _, m := range matches {
		msg += fmt.Sprintf("\n  - %s/%s", m.RepoName, filepath.Base(filepath.Dir(m.Path))+"/"+m.Name)
	}
	msg += "\nUse --repo to specify which repository."
	return fmt.Errorf("%s", msg)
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
