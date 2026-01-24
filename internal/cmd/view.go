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
	Use:   "view <skill-name>",
	Short: "View a skill's SKILL.md",
	Long:  "Display the SKILL.md file for a given skill with Glamour-rendered markdown output.",
	Example: `  skill-keeper view pdf
  skill-keeper view pdf --raw
  skill-keeper view my-skill --repo my-custom-skills`,
	Args: cobra.ExactArgs(1),
	RunE: runView,
}

func init() {
	viewCmd.Flags().Bool("raw", false, "Output raw markdown without rendering")
	viewCmd.Flags().String("repo", "", "Disambiguate by specifying repository")
	rootCmd.AddCommand(viewCmd)
}

func runView(cmd *cobra.Command, args []string) error {
	skillName := args[0]
	pluginsDir := config.PluginsDir()
	rawFlag, _ := cmd.Flags().GetBool("raw")
	repoFilter, _ := cmd.Flags().GetString("repo")

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return fmt.Errorf("discovering skills: %w", err)
	}

	matches := findSkillMatches(repos, skillName, repoFilter)

	switch len(matches) {
	case 0:
		return fmt.Errorf("skill '%s' not found", skillName)
	case 1:
		return viewSkill(matches[0], rawFlag)
	default:
		return ambiguousSkillError(skillName, matches)
	}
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

func displayWithPager(content string) error {
	pager := os.Getenv("PAGER")
	if pager == "" {
		pager = "less"
	}

	pagerCmd := exec.Command(pager)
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
