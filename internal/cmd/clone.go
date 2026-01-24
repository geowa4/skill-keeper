package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var cloneCmd = &cobra.Command{
	Use:   "clone <repo-url>",
	Short: "Clone a git repository containing plugins",
	Long:  "Clone a git repository containing plugins into the plugins directory.",
	Example: `  skill-keeper clone https://github.com/anthropics/skills
  skill-keeper clone git@github.com:anthropics/skills.git --name my-skills`,
	Args: cobra.ExactArgs(1),
	RunE: runClone,
}

func init() {
	cloneCmd.Flags().String("name", "", "Override the directory name for the cloned repo")
	rootCmd.AddCommand(cloneCmd)
}

func runClone(cmd *cobra.Command, args []string) error {
	repoURL := args[0]
	pluginsDir := config.PluginsDir()

	name, _ := cmd.Flags().GetString("name")

	dest, err := plugin.Clone(pluginsDir, repoURL, name)
	if err != nil {
		return err
	}

	repoName := filepath.Base(dest)

	if !plugin.HasMarketplace(dest) {
		if output.IsInteractive() {
			fmt.Printf("Cloned %s (no marketplace.json found)\n", repoName)
		} else {
			fmt.Println(repoName)
		}
		return nil
	}

	marketplace, err := plugin.ParseMarketplace(dest)
	if err != nil {
		return fmt.Errorf("cloned successfully but failed to parse marketplace.json: %w", err)
	}

	if output.IsInteractive() {
		fmt.Printf("Cloning into %s...\n", dest)
		fmt.Printf("Found %d plugins with %d skills:\n", len(marketplace.Plugins), marketplace.SkillCount())
		for _, p := range marketplace.Plugins {
			skills := make([]string, len(p.Skills))
			for i, s := range p.Skills {
				skills[i] = filepath.Base(s)
			}
			fmt.Printf("  %s (%d skills): %s\n", p.Name, len(p.Skills), joinSkills(skills))
		}
	} else {
		fmt.Println(repoName)
	}

	return nil
}

func joinSkills(skills []string) string {
	result := ""
	for i, s := range skills {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}
