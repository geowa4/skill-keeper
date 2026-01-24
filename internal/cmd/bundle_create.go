package cmd

import (
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/geowa4/skill-keeper/internal/tui"
	"github.com/spf13/cobra"
)

var bundleCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new skill bundle",
	Long:  "Interactively create a named bundle by selecting skills from available repositories.",
	Example: `  skill-keeper bundle create
  skill-keeper bundle create --name my-bundle --description "My skills"`,
	RunE: runBundleCreate,
}

func init() {
	bundleCreateCmd.Flags().String("name", "", "Bundle name (skip prompt)")
	bundleCreateCmd.Flags().String("description", "", "Bundle description (skip prompt)")
	bundleCmd.AddCommand(bundleCreateCmd)
}

func runBundleCreate(cmd *cobra.Command, args []string) error {
	if !output.IsInteractive() {
		return fmt.Errorf("interactive mode required for bundle creation")
	}

	nameFlag, _ := cmd.Flags().GetString("name")
	descFlag, _ := cmd.Flags().GetString("description")

	name := nameFlag
	description := descFlag

	// Prompt for name and description if not provided via flags
	if name == "" || description == "" {
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Bundle name").
					Placeholder("my-bundle").
					Value(&name).
					Validate(func(s string) error {
						if s == "" {
							return fmt.Errorf("bundle name is required")
						}
						return nil
					}),
				huh.NewInput().
					Title("Description").
					Placeholder("A collection of useful skills").
					Value(&description),
			).Title("Create New Bundle"),
		)

		if err := form.Run(); err != nil {
			if err == huh.ErrUserAborted {
				return nil
			}
			return fmt.Errorf("form error: %w", err)
		}

		if name == "" {
			return fmt.Errorf("bundle name is required")
		}
	}

	// Discover available skills for tree selection
	pluginsDir := config.PluginsDir()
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
		fmt.Println("No skills selected. Bundle not created.")
		return nil
	}

	// Build skill references in "repo-name/path/to/skill" format
	var skillRefs []string
	for _, s := range selected {
		// Compute relative path from plugins directory
		relPath, err := filepath.Rel(pluginsDir, s.SkillPath)
		if err != nil {
			relPath = filepath.Join(s.RepoName, s.Name)
		}
		skillRefs = append(skillRefs, relPath)
	}

	b := bundle.Bundle{
		Name:        name,
		Description: description,
		Skills:      skillRefs,
	}

	bundlesDir := config.BundlesDir()
	if err := bundle.Save(bundlesDir, b); err != nil {
		return fmt.Errorf("saving bundle: %w", err)
	}

	fmt.Printf("Bundle '%s' created with %d skill%s.\n", name, len(skillRefs), pluralS(len(skillRefs)))
	fmt.Printf("Saved to %s\n", filepath.Join(bundlesDir, name+".yaml"))
	return nil
}
