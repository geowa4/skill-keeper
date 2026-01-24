package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update [repo-name]",
	Short: "Update plugin repositories by pulling latest changes",
	Long:  "Update plugin repositories by pulling latest changes. If no repository is specified, updates all.",
	Example: `  skill-keeper update
  skill-keeper update anthropics-skills`,
	Args: cobra.MaximumNArgs(1),
	RunE: runUpdate,
}

func init() {
	updateCmd.Flags().Bool("all", false, "Explicitly update all repositories (same as no argument)")
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()

	repos, err := plugin.ListRepositories(pluginsDir)
	if err != nil {
		return err
	}

	if len(repos) == 0 {
		return fmt.Errorf("no repositories found in %s", pluginsDir)
	}

	// If a specific repo is requested, filter to just that one
	if len(args) == 1 {
		repoName := args[0]
		target := filepath.Join(pluginsDir, repoName)
		found := false
		for _, r := range repos {
			if r == target {
				found = true
				repos = []string{r}
				break
			}
		}
		if !found {
			return fmt.Errorf("repository '%s' not found", repoName)
		}
	}

	for _, repoPath := range repos {
		name := filepath.Base(repoPath)
		result, err := plugin.Update(repoPath)
		if err != nil {
			if output.IsInteractive() {
				fmt.Printf("Updating %s... error: %v\n", name, err)
			} else {
				fmt.Printf("%s:error\n", name)
			}
			continue
		}

		if output.IsInteractive() {
			if strings.Contains(result, "Already up to date") {
				fmt.Printf("Updating %s... already up to date\n", name)
			} else {
				fmt.Printf("Updating %s... done\n", name)
			}
		} else {
			if strings.Contains(result, "Already up to date") {
				fmt.Printf("%s:current\n", name)
			} else {
				fmt.Printf("%s:updated\n", name)
			}
		}
	}

	return nil
}
