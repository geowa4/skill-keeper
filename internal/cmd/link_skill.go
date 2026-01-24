package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/geowa4/skill-keeper/internal/symlink"
	"github.com/spf13/cobra"
)

var linkSkillCmd = &cobra.Command{
	Use:   "skill <skill-name>",
	Short: "Link a specific skill by name",
	Long:  "Search all repositories for a skill matching the given name and create a symlink.",
	Example: `  skill-keeper link skill pdf
  skill-keeper link skill my-skill --repo my-custom-skills
  skill-keeper link skill pdf --dir ./other-project/.claude/skills`,
	Args: cobra.ExactArgs(1),
	RunE: runLinkSkill,
}

func init() {
	linkSkillCmd.Flags().String("repo", "", "Disambiguate by specifying repository")
	linkSkillCmd.Flags().String("dir", "", "Override link directory")
	linkCmd.AddCommand(linkSkillCmd)
}

func runLinkSkill(cmd *cobra.Command, args []string) error {
	skillName := args[0]
	pluginsDir := config.PluginsDir()
	linkDir := config.LinkDir()

	if dir, _ := cmd.Flags().GetString("dir"); dir != "" {
		linkDir = dir
	}
	repoFilter, _ := cmd.Flags().GetString("repo")

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return err
	}

	matches := findSkillMatches(repos, skillName, repoFilter)

	switch len(matches) {
	case 0:
		return fmt.Errorf("skill '%s' not found", skillName)
	case 1:
		return linkSingleSkill(matches[0], linkDir)
	default:
		return ambiguousSkillError(skillName, matches)
	}
}

func findSkillMatches(repos []plugin.Repository, skillName, repoFilter string) []plugin.Skill {
	var matches []plugin.Skill
	for _, repo := range repos {
		if repoFilter != "" && repo.Name != repoFilter {
			continue
		}
		skills := plugin.ResolveSkills(repo)
		for _, s := range skills {
			if s.Name == skillName {
				matches = append(matches, s)
			}
		}
	}
	return matches
}

func linkSingleSkill(skill plugin.Skill, linkDir string) error {
	linkPath := filepath.Join(linkDir, skill.Name)
	if err := symlink.Create(linkPath, skill.Path); err != nil {
		return fmt.Errorf("linking skill: %w", err)
	}

	if output.IsInteractive() {
		fmt.Printf("Linked %s -> %s\n", skill.Name, skill.Path)
	} else {
		fmt.Println(skill.Name)
	}
	return nil
}

func ambiguousSkillError(skillName string, matches []plugin.Skill) error {
	msg := fmt.Sprintf("Multiple skills named '%s' found:", skillName)
	for _, m := range matches {
		msg += fmt.Sprintf("\n  - %s/%s", m.RepoName, filepath.Base(filepath.Dir(m.Path))+"/"+m.Name)
	}
	msg += "\nUse --repo to specify which repository."
	return fmt.Errorf("%s", msg)
}
