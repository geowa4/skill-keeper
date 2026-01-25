package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var viewCmd = &cobra.Command{
	Use:   "view <name>",
	Short: "View a skill or command markdown file",
	Long:  "Display the SKILL.md or command .md file with Glamour-rendered markdown output.",
	Example: `  skill-keeper view pdf
  skill-keeper view pdf --raw
  skill-keeper view my-skill --repo my-custom-skills
  skill-keeper view review --type command`,
	Args: cobra.ExactArgs(1),
	RunE: runView,
}

func init() {
	viewCmd.Flags().Bool("raw", false, "Output raw markdown without rendering")
	viewCmd.Flags().String("repo", "", "Disambiguate by specifying repository")
	viewCmd.Flags().String("type", "", "Resource type: 'skill' or 'command' (auto-inferred if omitted)")
	rootCmd.AddCommand(viewCmd)
}

func runView(cmd *cobra.Command, args []string) error {
	name := args[0]
	pluginsDir := config.PluginsDir()
	rawFlag, _ := cmd.Flags().GetBool("raw")
	repoFilter, _ := cmd.Flags().GetString("repo")
	typeFlag, _ := cmd.Flags().GetString("type")

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return fmt.Errorf("discovering skills: %w", err)
	}

	// Normalize type flag
	switch typeFlag {
	case "skill", "command", "":
		// Valid values
	default:
		return fmt.Errorf("invalid --type value: must be 'skill' or 'command'")
	}

	// If type is explicitly specified, only search that type
	if typeFlag == "skill" {
		matches := findSkillMatches(repos, name, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("skill '%s' not found", name)
		case 1:
			return viewSkill(matches[0], rawFlag)
		default:
			return ambiguousSkillError(name, matches)
		}
	}

	if typeFlag == "command" {
		matches := findCommandMatches(repos, name, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("command '%s' not found", name)
		case 1:
			return viewCommand(matches[0], rawFlag)
		default:
			return ambiguousCommandError(name, matches)
		}
	}

	// Type not specified: try to infer
	skillMatches := findSkillMatches(repos, name, repoFilter)
	commandMatches := findCommandMatches(repos, name, repoFilter)

	// If only one type has matches, use that
	if len(skillMatches) > 0 && len(commandMatches) == 0 {
		if len(skillMatches) == 1 {
			return viewSkill(skillMatches[0], rawFlag)
		}
		return ambiguousSkillError(name, skillMatches)
	}

	if len(commandMatches) > 0 && len(skillMatches) == 0 {
		if len(commandMatches) == 1 {
			return viewCommand(commandMatches[0], rawFlag)
		}
		return ambiguousCommandError(name, commandMatches)
	}

	// No matches in either type
	if len(skillMatches) == 0 && len(commandMatches) == 0 {
		return fmt.Errorf("'%s' not found (searched skills and commands)", name)
	}

	// Both types have matches - ambiguous
	return fmt.Errorf("'%s' found in both skills and commands; use --type to specify which to view", name)
}

func viewSkill(skill plugin.Skill, raw bool) error {
	skillMDPath := filepath.Join(skill.Path, "SKILL.md")
	content, err := os.ReadFile(skillMDPath)
	if err != nil {
		return fmt.Errorf("reading SKILL.md: %w", err)
	}

	if raw || !output.IsInteractive() {
		fmt.Print(string(content))
		return nil
	}

	rendered, err := glamour.Render(string(content), "dark")
	if err != nil {
		// Fall back to raw output on render failure
		fmt.Print(string(content))
		return nil
	}

	return displayWithPager(rendered)
}

func viewCommand(cmd plugin.Command, raw bool) error {
	content, err := os.ReadFile(cmd.Path)
	if err != nil {
		return fmt.Errorf("reading command file: %w", err)
	}

	if raw || !output.IsInteractive() {
		fmt.Print(string(content))
		return nil
	}

	rendered, err := glamour.Render(string(content), "dark")
	if err != nil {
		// Fall back to raw output on render failure
		fmt.Print(string(content))
		return nil
	}

	return displayWithPager(rendered)
}

func displayWithPager(content string) error {
	pager := os.Getenv("PAGER")
	if pager == "" {
		pager = "less"
	}

	var pagerCmd *exec.Cmd
	// Add -R flag for less to interpret ANSI escape codes
	if pager == "less" {
		pagerCmd = exec.Command(pager, "-R")
	} else {
		pagerCmd = exec.Command(pager)
	}
	pagerCmd.Stdin = strings.NewReader(content)
	pagerCmd.Stdout = os.Stdout
	pagerCmd.Stderr = os.Stderr

	err := pagerCmd.Run()
	if err != nil {
		// If pager fails (e.g., less not found), just print directly
		fmt.Print(content)
	}
	return nil
}
