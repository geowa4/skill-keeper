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

var linkCommandCmd = &cobra.Command{
	Use:   "command <command-name>",
	Short: "Link a specific command by name",
	Long:  "Search all repositories for a command matching the given name and create a symlink.",
	Example: `  skill-keeper link command review
  skill-keeper link command my-command --repo my-custom-commands
  skill-keeper link command review --commands-dir ./other-project/.claude/commands`,
	Args: cobra.ExactArgs(1),
	RunE: runLinkCommand,
}

func init() {
	linkCommandCmd.Flags().String("repo", "", "Disambiguate by specifying repository")
	linkCommandCmd.Flags().String("commands-dir", "", "Override commands link directory")
	linkCmd.AddCommand(linkCommandCmd)
}

func runLinkCommand(cmd *cobra.Command, args []string) error {
	commandName := args[0]
	pluginsDir := config.PluginsDir()
	commandsLinkDir := config.CommandsLinkDir()

	if dir, _ := cmd.Flags().GetString("commands-dir"); dir != "" {
		commandsLinkDir = dir
	}
	repoFilter, _ := cmd.Flags().GetString("repo")

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return err
	}

	matches := findCommandMatches(repos, commandName, repoFilter)

	switch len(matches) {
	case 0:
		return fmt.Errorf("command '%s' not found", commandName)
	case 1:
		return linkSingleCommand(matches[0], commandsLinkDir)
	default:
		return ambiguousCommandError(commandName, matches)
	}
}

func linkSingleCommand(command plugin.Command, commandsLinkDir string) error {
	// Commands need .md extension when linking
	linkPath := filepath.Join(commandsLinkDir, command.Name+".md")
	if err := symlink.Create(linkPath, command.Path); err != nil {
		return fmt.Errorf("linking command: %w", err)
	}

	if output.IsInteractive() {
		fmt.Printf("Linked %s -> %s\n", command.Name, command.Path)
	} else {
		fmt.Println(command.Name)
	}
	return nil
}

