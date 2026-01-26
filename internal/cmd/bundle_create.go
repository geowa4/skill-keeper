package cmd

import (
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/lsp"
	"github.com/geowa4/skill-keeper/internal/mcp"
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

	// Load all MCP servers (from plugins and user config)
	allMCPServers, _, err := mcp.LoadAllServers(pluginsDir)
	if err != nil {
		return err
	}

	// Load all LSP servers (from plugins)
	allLSPServers, _, err := lsp.LoadAllServers(pluginsDir)
	if err != nil {
		return err
	}

	if len(repos) == 0 && len(allMCPServers) == 0 && len(allLSPServers) == 0 {
		return fmt.Errorf("no repositories, MCP servers, or LSP servers found; run 'skill-keeper clone <url>' or 'skill-keeper mcp add' first")
	}

	roots := buildTreeFromReposWithServers(repos, allMCPServers, allLSPServers)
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

	selected := result.SelectedItems()
	if len(selected.Skills) == 0 && len(selected.Commands) == 0 && len(selected.MCPServers) == 0 && len(selected.Agents) == 0 && len(selected.Hooks) == 0 && len(selected.LSPServers) == 0 {
		fmt.Println("No items selected. Bundle not created.")
		return nil
	}

	// Build skill references in "repo-name/path/to/skill" format
	var skillRefs []string
	for _, s := range selected.Skills {
		// Compute relative path from plugins directory
		relPath, err := filepath.Rel(pluginsDir, s.ItemPath)
		if err != nil {
			relPath = filepath.Join(s.RepoName, s.Name)
		}
		skillRefs = append(skillRefs, relPath)
	}

	// Build command references in "repo-name/path/to/command.md" format
	var commandRefs []string
	for _, c := range selected.Commands {
		// Compute relative path from plugins directory
		relPath, err := filepath.Rel(pluginsDir, c.ItemPath)
		if err != nil {
			relPath = filepath.Join(c.RepoName, c.Name+".md")
		}
		commandRefs = append(commandRefs, relPath)
	}

	// Collect MCP server names
	var mcpServerNames []string
	for _, s := range selected.MCPServers {
		mcpServerNames = append(mcpServerNames, s.Name)
	}

	// Build agent references in "repo-name/path/to/agent.md" format
	var agentRefs []string
	for _, a := range selected.Agents {
		// Compute relative path from plugins directory
		relPath, err := filepath.Rel(pluginsDir, a.ItemPath)
		if err != nil {
			relPath = filepath.Join(a.RepoName, a.Name+".md")
		}
		agentRefs = append(agentRefs, relPath)
	}

	// Collect unique repo names for selected hooks
	// Hooks are stored by repo name in bundles
	hookRepoSet := make(map[string]bool)
	for _, h := range selected.Hooks {
		hookRepoSet[h.RepoName] = true
	}
	var hookRepoRefs []string
	for repoName := range hookRepoSet {
		hookRepoRefs = append(hookRepoRefs, repoName)
	}

	// Collect LSP server names
	var lspServerNames []string
	for _, s := range selected.LSPServers {
		lspServerNames = append(lspServerNames, s.Name)
	}

	b := bundle.Bundle{
		Name:        name,
		Description: description,
		Skills:      skillRefs,
		Commands:    commandRefs,
		MCPServers:  mcpServerNames,
		Agents:      agentRefs,
		Hooks:       hookRepoRefs,
		LSPServers:  lspServerNames,
	}

	bundlesDir := config.BundlesDir()
	if err := bundle.Save(bundlesDir, b); err != nil {
		return fmt.Errorf("saving bundle: %w", err)
	}

	totalItems := len(skillRefs) + len(commandRefs) + len(mcpServerNames) + len(agentRefs) + len(hookRepoRefs) + len(lspServerNames)
	fmt.Printf("Bundle '%s' created with %d item%s", name, totalItems, pluralS(totalItems))
	var breakdown []string
	if len(skillRefs) > 0 {
		breakdown = append(breakdown, fmt.Sprintf("%d skill%s", len(skillRefs), pluralS(len(skillRefs))))
	}
	if len(commandRefs) > 0 {
		breakdown = append(breakdown, fmt.Sprintf("%d command%s", len(commandRefs), pluralS(len(commandRefs))))
	}
	if len(agentRefs) > 0 {
		breakdown = append(breakdown, fmt.Sprintf("%d agent%s", len(agentRefs), pluralS(len(agentRefs))))
	}
	if len(hookRepoRefs) > 0 {
		breakdown = append(breakdown, fmt.Sprintf("%d hook repo%s", len(hookRepoRefs), pluralS(len(hookRepoRefs))))
	}
	if len(mcpServerNames) > 0 {
		breakdown = append(breakdown, fmt.Sprintf("%d MCP server%s", len(mcpServerNames), pluralS(len(mcpServerNames))))
	}
	if len(lspServerNames) > 0 {
		breakdown = append(breakdown, fmt.Sprintf("%d LSP server%s", len(lspServerNames), pluralS(len(lspServerNames))))
	}
	if len(breakdown) > 0 {
		fmt.Printf(" (")
		for i, part := range breakdown {
			if i > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%s", part)
		}
		fmt.Printf(")")
	}
	fmt.Println(".")
	fmt.Printf("Saved to %s\n", filepath.Join(bundlesDir, name+".yaml"))
	return nil
}
