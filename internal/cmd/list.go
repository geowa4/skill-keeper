package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available skills",
	Long:  "List all available skills organized by repository and plugin.",
	Example: `  skill-keeper list
  skill-keeper list --repo anthropics-skills
  skill-keeper list --plugin document-skills
  skill-keeper list --json`,
	RunE: runList,
}

func init() {
	listCmd.Flags().Bool("json", false, "Output as JSON array")
	listCmd.Flags().String("repo", "", "Filter to specific repository")
	listCmd.Flags().String("plugin", "", "Filter to specific plugin")
	rootCmd.AddCommand(listCmd)
}

type skillJSON struct {
	Repository  string `json:"repository"`
	Plugin      string `json:"plugin"`
	Skill       string `json:"skill"`
	Description string `json:"description"`
}

func runList(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	jsonFlag, _ := cmd.Flags().GetBool("json")
	repoFilter, _ := cmd.Flags().GetString("repo")
	pluginFilter, _ := cmd.Flags().GetString("plugin")

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return fmt.Errorf("discovering skills: %w", err)
	}

	if repoFilter != "" {
		var filtered []plugin.Repository
		for _, r := range repos {
			if r.Name == repoFilter {
				filtered = append(filtered, r)
			}
		}
		repos = filtered
	}

	if pluginFilter != "" {
		for i := range repos {
			var filtered []plugin.Plugin
			for _, p := range repos[i].Marketplace.Plugins {
				if p.Name == pluginFilter {
					filtered = append(filtered, p)
				}
			}
			repos[i].Marketplace.Plugins = filtered
		}
	}

	if jsonFlag {
		return listJSON(repos)
	}

	if output.IsInteractive() {
		return listTree(repos)
	}

	return listPlain(repos)
}

func listJSON(repos []plugin.Repository) error {
	var items []skillJSON
	for _, repo := range repos {
		for _, p := range repo.Marketplace.Plugins {
			skills := plugin.ResolveSkills(repo)
			for _, s := range skills {
				if s.PluginName != p.Name {
					continue
				}
				items = append(items, skillJSON{
					Repository:  repo.Name,
					Plugin:      p.Name,
					Skill:       s.Name,
					Description: s.Description,
				})
			}
		}
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func listTree(repos []plugin.Repository) error {
	if len(repos) == 0 {
		fmt.Println("No skills found. Run 'skill-keeper clone <url>' to add a repository.")
		return nil
	}

	for ri, repo := range repos {
		fmt.Println(repo.Name)
		for pi, p := range repo.Marketplace.Plugins {
			isLastPlugin := pi == len(repo.Marketplace.Plugins)-1
			pluginPrefix := "├── "
			childPrefix := "│   "
			if isLastPlugin {
				pluginPrefix = "└── "
				childPrefix = "    "
			}
			fmt.Printf("%s%s\n", pluginPrefix, p.Name)

			skills := resolvePluginSkills(repo, p)
			for si, s := range skills {
				isLastSkill := si == len(skills)-1
				skillPrefix := "├── "
				if isLastSkill {
					skillPrefix = "└── "
				}
				if s.Description != "" {
					fmt.Printf("%s%s%s - %s\n", childPrefix, skillPrefix, s.Name, s.Description)
				} else {
					fmt.Printf("%s%s%s\n", childPrefix, skillPrefix, s.Name)
				}
			}
		}
		if ri < len(repos)-1 {
			fmt.Println()
		}
	}
	return nil
}

func listPlain(repos []plugin.Repository) error {
	for _, repo := range repos {
		for _, p := range repo.Marketplace.Plugins {
			skills := resolvePluginSkills(repo, p)
			for _, s := range skills {
				parts := []string{repo.Name, p.Name, s.Name, s.Description}
				fmt.Println(strings.Join(parts, "\t"))
			}
		}
	}
	return nil
}

func resolvePluginSkills(repo plugin.Repository, p plugin.Plugin) []plugin.Skill {
	allSkills := plugin.ResolveSkills(repo)
	var filtered []plugin.Skill
	for _, s := range allSkills {
		if s.PluginName == p.Name {
			filtered = append(filtered, s)
		}
	}
	return filtered
}
