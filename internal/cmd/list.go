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
	Short: "List all available skills, commands, and agents",
	Long:  "List all available skills, commands, and agents organized by repository and plugin.",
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

type itemJSON struct {
	Repository  string `json:"repository"`
	Plugin      string `json:"plugin"`
	Type        string `json:"type"` // "skill", "command", or "agent"
	Name        string `json:"name"`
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
	var items []itemJSON
	for _, repo := range repos {
		for _, p := range repo.Marketplace.Plugins {
			// Add skills
			skills := plugin.ResolveSkills(repo)
			for _, s := range skills {
				if s.PluginName != p.Name {
					continue
				}
				items = append(items, itemJSON{
					Repository:  repo.Name,
					Plugin:      p.Name,
					Type:        "skill",
					Name:        s.Name,
					Description: s.Description,
				})
			}

			// Add commands
			commands := plugin.ResolveCommands(repo)
			for _, c := range commands {
				if c.PluginName != p.Name {
					continue
				}
				items = append(items, itemJSON{
					Repository:  repo.Name,
					Plugin:      p.Name,
					Type:        "command",
					Name:        c.Name,
					Description: c.Description,
				})
			}

			// Add agents
			for _, a := range repo.Agents {
				if a.PluginName != p.Name {
					continue
				}
				items = append(items, itemJSON{
					Repository:  repo.Name,
					Plugin:      p.Name,
					Type:        "agent",
					Name:        a.Name,
					Description: a.Description,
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
		fmt.Println("No skills, commands, or agents found. Run 'skill-keeper clone <url>' to add a repository.")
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
			commands := resolvePluginCommands(repo, p)
			agents := resolvePluginAgents(repo, p)

			hasSkills := len(skills) > 0
			hasCommands := len(commands) > 0
			hasAgents := len(agents) > 0

			// Display Skills sub-tree
			if hasSkills {
				isLastCategory := !hasCommands && !hasAgents
				categoryPrefix := "├── "
				categoryChildPrefix := "│   "
				if isLastCategory {
					categoryPrefix = "└── "
					categoryChildPrefix = "    "
				}
				fmt.Printf("%s%sSkills\n", childPrefix, categoryPrefix)

				for si, s := range skills {
					isLastSkill := si == len(skills)-1
					itemPrefix := "├── "
					if isLastSkill {
						itemPrefix = "└── "
					}
					if s.Description != "" {
						fmt.Printf("%s%s%s%s - %s\n", childPrefix, categoryChildPrefix, itemPrefix, s.Name, s.Description)
					} else {
						fmt.Printf("%s%s%s%s\n", childPrefix, categoryChildPrefix, itemPrefix, s.Name)
					}
				}
			}

			// Display Commands sub-tree
			if hasCommands {
				isLastCategory := !hasAgents
				categoryPrefix := "├── "
				categoryChildPrefix := "│   "
				if isLastCategory {
					categoryPrefix = "└── "
					categoryChildPrefix = "    "
				}
				fmt.Printf("%s%sCommands\n", childPrefix, categoryPrefix)

				for ci, c := range commands {
					isLastCommand := ci == len(commands)-1
					itemPrefix := "├── "
					if isLastCommand {
						itemPrefix = "└── "
					}
					if c.Description != "" {
						fmt.Printf("%s%s%s%s - %s\n", childPrefix, categoryChildPrefix, itemPrefix, c.Name, c.Description)
					} else {
						fmt.Printf("%s%s%s%s\n", childPrefix, categoryChildPrefix, itemPrefix, c.Name)
					}
				}
			}

			// Display Agents sub-tree
			if hasAgents {
				categoryPrefix := "└── "
				categoryChildPrefix := "    "
				fmt.Printf("%s%sAgents\n", childPrefix, categoryPrefix)

				for ai, a := range agents {
					isLastAgent := ai == len(agents)-1
					itemPrefix := "├── "
					if isLastAgent {
						itemPrefix = "└── "
					}
					if a.Description != "" {
						fmt.Printf("%s%s%s%s - %s\n", childPrefix, categoryChildPrefix, itemPrefix, a.Name, a.Description)
					} else {
						fmt.Printf("%s%s%s%s\n", childPrefix, categoryChildPrefix, itemPrefix, a.Name)
					}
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
			// List skills
			skills := resolvePluginSkills(repo, p)
			for _, s := range skills {
				parts := []string{repo.Name, p.Name, "skill", s.Name, s.Description}
				fmt.Println(strings.Join(parts, "\t"))
			}

			// List commands
			commands := resolvePluginCommands(repo, p)
			for _, c := range commands {
				parts := []string{repo.Name, p.Name, "command", c.Name, c.Description}
				fmt.Println(strings.Join(parts, "\t"))
			}

			// List agents
			agents := resolvePluginAgents(repo, p)
			for _, a := range agents {
				parts := []string{repo.Name, p.Name, "agent", a.Name, a.Description}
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

func resolvePluginCommands(repo plugin.Repository, p plugin.Plugin) []plugin.Command {
	allCommands := plugin.ResolveCommands(repo)
	var filtered []plugin.Command
	for _, c := range allCommands {
		if c.PluginName == p.Name {
			filtered = append(filtered, c)
		}
	}
	return filtered
}

func resolvePluginAgents(repo plugin.Repository, p plugin.Plugin) []plugin.Agent {
	var filtered []plugin.Agent
	for _, a := range repo.Agents {
		if a.PluginName == p.Name {
			filtered = append(filtered, a)
		}
	}
	return filtered
}
