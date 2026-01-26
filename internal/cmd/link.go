package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/hooks"
	"github.com/geowa4/skill-keeper/internal/lsp"
	"github.com/geowa4/skill-keeper/internal/mcp"
	"github.com/geowa4/skill-keeper/internal/output"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/geowa4/skill-keeper/internal/symlink"
	"github.com/geowa4/skill-keeper/internal/tui"
	"github.com/spf13/cobra"
)

var linkCmd = &cobra.Command{
	Use:   "link",
	Short: "Link skills to project directory",
	Long:  "Create symlinks to skills in the link directory. When run interactively without flags, displays a tree selection UI.",
	Example: `  skill-keeper link
  skill-keeper link --skill pdf --skill custom-skill --command review
  skill-keeper link --agent researcher --agent coder
  skill-keeper link --hooks my-hooks-repo
  skill-keeper link --hooks my-hooks-repo --hooks-scope shared
  skill-keeper link --mcp github-tools --mcp slack-bot
  skill-keeper link --lsp go --lsp typescript
  skill-keeper link --bundle my-bundle --bundle another-bundle
  skill-keeper link --target-dir ./my-project/.claude
  skill-keeper link --dry-run`,
	RunE: runLinkInteractive,
}

func init() {
	linkCmd.Flags().String("target-dir", "", "Override target directory (default: .claude)")
	linkCmd.Flags().Bool("dry-run", false, "Show what would be linked without creating symlinks")
	linkCmd.Flags().StringSlice("skill", nil, "Link specific skill(s) by name (can be repeated)")
	linkCmd.Flags().StringSlice("command", nil, "Link specific command(s) by name (can be repeated)")
	linkCmd.Flags().StringSlice("agent", nil, "Link specific agent(s) by name (can be repeated)")
	linkCmd.Flags().StringSlice("hooks", nil, "Link hooks from repository by name (can be repeated)")
	linkCmd.Flags().String("hooks-scope", "local", "Scope for hooks: 'local' (settings.local.json, gitignored) or 'shared' (settings.json, committed)")
	linkCmd.Flags().StringSlice("mcp", nil, "Link MCP server(s) by name to .mcp.json (can be repeated)")
	linkCmd.Flags().StringSlice("lsp", nil, "Link LSP server(s) by name to .lsp.json (can be repeated)")
	linkCmd.Flags().StringSlice("bundle", nil, "Link all skills/commands/agents from bundle(s) (can be repeated)")
	linkCmd.Flags().String("plugin", "", "Link all skills, commands, and agents from a plugin")
	linkCmd.Flags().String("repo", "", "Disambiguate by specifying repository")
	rootCmd.AddCommand(linkCmd)
}

func runLinkInteractive(cmd *cobra.Command, args []string) error {
	pluginsDir := config.PluginsDir()
	linkDir := config.LinkDir()
	commandsLinkDir := config.CommandsLinkDir()
	agentsLinkDir := config.AgentsLinkDir()
	if targetDir, _ := cmd.Flags().GetString("target-dir"); targetDir != "" {
		linkDir = filepath.Join(targetDir, "skills")
		commandsLinkDir = filepath.Join(targetDir, "commands")
		agentsLinkDir = filepath.Join(targetDir, "agents")
	}
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	// Check for non-interactive flag usage
	skillNames, _ := cmd.Flags().GetStringSlice("skill")
	commandNames, _ := cmd.Flags().GetStringSlice("command")
	mcpNames, _ := cmd.Flags().GetStringSlice("mcp")
	lspNames, _ := cmd.Flags().GetStringSlice("lsp")
	bundleNames, _ := cmd.Flags().GetStringSlice("bundle")
	agentNames, _ := cmd.Flags().GetStringSlice("agent")
	hookRepoNames, _ := cmd.Flags().GetStringSlice("hooks")
	hooksScope, _ := cmd.Flags().GetString("hooks-scope")
	pluginName, _ := cmd.Flags().GetString("plugin")
	repoFilter, _ := cmd.Flags().GetString("repo")

	// Determine target directory for .mcp.json, .lsp.json, and hooks settings
	mcpTargetDir := "."
	lspTargetDir := "."
	hooksTargetDir := ".claude"
	if targetDir, _ := cmd.Flags().GetString("target-dir"); targetDir != "" {
		mcpTargetDir = filepath.Dir(targetDir)
		lspTargetDir = filepath.Dir(targetDir)
		hooksTargetDir = targetDir
	}

	// If any non-interactive flags are provided, handle them
	if len(skillNames) > 0 || len(commandNames) > 0 || len(mcpNames) > 0 || len(lspNames) > 0 || len(bundleNames) > 0 || len(agentNames) > 0 || len(hookRepoNames) > 0 || pluginName != "" {
		return runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, skillNames, commandNames, agentNames, hookRepoNames, mcpNames, lspNames, bundleNames, pluginName, repoFilter, hooksScope, dryRun)
	}

	// Otherwise, require interactive mode
	if !output.IsInteractive() {
		return fmt.Errorf("interactive mode required; use --skill, --command, or --bundle flags for non-interactive usage")
	}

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

	items := result.SelectedItems()
	totalCount := len(items.Skills) + len(items.Commands) + len(items.Agents)
	if totalCount == 0 {
		fmt.Println("No skills, commands, or agents selected.")
		return nil
	}

	if dryRun {
		if len(items.Skills) > 0 {
			fmt.Printf("Would link %d skill%s to %s:\n", len(items.Skills), pluralS(len(items.Skills)), linkDir)
			for _, s := range items.Skills {
				fmt.Printf("  %s -> %s\n", s.Name, s.ItemPath)
			}
		}
		if len(items.Commands) > 0 {
			fmt.Printf("Would link %d command%s to %s:\n", len(items.Commands), pluralS(len(items.Commands)), commandsLinkDir)
			for _, c := range items.Commands {
				fmt.Printf("  %s -> %s\n", c.Name, c.ItemPath)
			}
		}
		if len(items.Agents) > 0 {
			fmt.Printf("Would link %d agent%s to %s:\n", len(items.Agents), pluralS(len(items.Agents)), agentsLinkDir)
			for _, a := range items.Agents {
				fmt.Printf("  %s -> %s\n", a.Name, a.ItemPath)
			}
		}
		return nil
	}

	// Link skills
	for _, s := range items.Skills {
		linkPath := filepath.Join(linkDir, s.Name)
		if err := symlink.Create(linkPath, s.ItemPath); err != nil {
			return fmt.Errorf("linking skill %s: %w", s.Name, err)
		}
	}

	// Link commands
	for _, c := range items.Commands {
		linkPath := filepath.Join(commandsLinkDir, c.Name+".md")
		if err := symlink.Create(linkPath, c.ItemPath); err != nil {
			return fmt.Errorf("linking command %s: %w", c.Name, err)
		}
	}

	// Link agents
	for _, a := range items.Agents {
		linkPath := filepath.Join(agentsLinkDir, a.Name+".md")
		if err := symlink.Create(linkPath, a.ItemPath); err != nil {
			return fmt.Errorf("linking agent %s: %w", a.Name, err)
		}
	}

	// Print success messages
	if len(items.Skills) > 0 {
		fmt.Printf("Linked %d skill%s to %s/:\n", len(items.Skills), pluralS(len(items.Skills)), linkDir)
		for _, s := range items.Skills {
			fmt.Printf("  %s -> %s\n", s.Name, s.ItemPath)
		}
	}
	if len(items.Commands) > 0 {
		fmt.Printf("Linked %d command%s to %s/:\n", len(items.Commands), pluralS(len(items.Commands)), commandsLinkDir)
		for _, c := range items.Commands {
			fmt.Printf("  %s -> %s\n", c.Name, c.ItemPath)
		}
	}
	if len(items.Agents) > 0 {
		fmt.Printf("Linked %d agent%s to %s/:\n", len(items.Agents), pluralS(len(items.Agents)), agentsLinkDir)
		for _, a := range items.Agents {
			fmt.Printf("  %s -> %s\n", a.Name, a.ItemPath)
		}
	}
	return nil
}

func runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir string, skillNames, commandNames, agentNames, hookRepoNames, mcpNames, lspNames, bundleNames []string, pluginName, repoFilter, hooksScope string, dryRun bool) error {
	bundlesDir := config.BundlesDir()

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		return err
	}
	if len(repos) == 0 && len(bundleNames) == 0 && len(mcpNames) == 0 && len(lspNames) == 0 && len(hookRepoNames) == 0 {
		return fmt.Errorf("no repositories found in %s; run 'skill-keeper clone <url>' first", pluginsDir)
	}

	var skillsToLink []plugin.Skill
	var commandsToLink []plugin.Command
	var agentsToLink []plugin.Agent
	var mcpServersToLink []plugin.MCPServer
	var lspServersToLink []plugin.LSPServer
	var hooksToLink []plugin.Hook

	// Track bundle-resolved paths separately (they use full paths, not plugin.Skill/Command)
	var bundleSkillPaths []string
	var bundleSkillNames []string
	var bundleCommandPaths []string
	var bundleCommandNames []string
	var bundleAgentPaths []string
	var bundleAgentNames []string

	// Track bundle MCP server names (to resolve later with all available servers)
	var bundleMCPServerNames []string

	// Track bundle LSP server names (to resolve later)
	var bundleLSPServerNames []string

	// Track bundle hook repo names (to resolve later)
	var bundleHookRepoNames []string

	// Handle --bundle flags
	for _, bundleName := range bundleNames {
		b, err := bundle.Load(bundlesDir, bundleName)
		if err != nil {
			return fmt.Errorf("bundle '%s' not found", bundleName)
		}

		if len(b.Skills) == 0 && len(b.Commands) == 0 && len(b.MCPServers) == 0 && len(b.LSPServers) == 0 && len(b.Agents) == 0 && len(b.Hooks) == 0 {
			return fmt.Errorf("bundle '%s' has no skills, commands, agents, hooks, MCP servers, or LSP servers defined", bundleName)
		}

		// Verify all skills exist before linking any
		skillPaths := bundle.ResolveSkillPaths(b, pluginsDir)
		for i, path := range skillPaths {
			if _, err := os.Stat(path); os.IsNotExist(err) {
				return fmt.Errorf("skill path not found: %s (from bundle reference '%s')", path, b.Skills[i])
			}
			bundleSkillPaths = append(bundleSkillPaths, path)
			bundleSkillNames = append(bundleSkillNames, bundle.SkillName(b.Skills[i]))
		}

		// Verify all commands exist before linking any
		commandPaths := bundle.ResolveCommandPaths(b, pluginsDir)
		for i, path := range commandPaths {
			if _, err := os.Stat(path); os.IsNotExist(err) {
				return fmt.Errorf("command path not found: %s (from bundle reference '%s')", path, b.Commands[i])
			}
			bundleCommandPaths = append(bundleCommandPaths, path)
			bundleCommandNames = append(bundleCommandNames, bundle.CommandName(b.Commands[i]))
		}

		// Verify all agents exist before linking any
		agentPaths := bundle.ResolveAgentPaths(b, pluginsDir)
		for i, path := range agentPaths {
			if _, err := os.Stat(path); os.IsNotExist(err) {
				return fmt.Errorf("agent path not found: %s (from bundle reference '%s')", path, b.Agents[i])
			}
			bundleAgentPaths = append(bundleAgentPaths, path)
			bundleAgentNames = append(bundleAgentNames, bundle.AgentName(b.Agents[i]))
		}

		// Collect MCP server names from bundle (resolve later with all available servers)
		bundleMCPServerNames = append(bundleMCPServerNames, b.MCPServers...)

		// Collect LSP server names from bundle (resolve later with all available servers)
		bundleLSPServerNames = append(bundleLSPServerNames, b.LSPServers...)

		// Collect hook repo names from bundle
		bundleHookRepoNames = append(bundleHookRepoNames, b.Hooks...)
	}

	// Handle --plugin flag
	if pluginName != "" {
		for _, repo := range repos {
			if repoFilter != "" && repo.Name != repoFilter {
				continue
			}
			// Check if this plugin exists in this repo
			hasPlugin := false
			for _, p := range repo.Marketplace.Plugins {
				if p.Name == pluginName {
					hasPlugin = true
					break
				}
			}
			if !hasPlugin {
				continue
			}

			// Resolve all skills for this plugin
			skills := plugin.ResolveSkills(repo)
			for _, s := range skills {
				if s.PluginName == pluginName {
					skillsToLink = append(skillsToLink, s)
				}
			}

			// Resolve all commands for this plugin
			commands := plugin.ResolveCommands(repo)
			for _, c := range commands {
				if c.PluginName == pluginName {
					commandsToLink = append(commandsToLink, c)
				}
			}

			// Resolve all agents for this plugin
			for _, a := range repo.Agents {
				if a.PluginName == pluginName {
					agentsToLink = append(agentsToLink, a)
				}
			}
		}

		if len(skillsToLink) == 0 && len(commandsToLink) == 0 && len(agentsToLink) == 0 {
			if repoFilter != "" {
				return fmt.Errorf("plugin '%s' not found in repository '%s'", pluginName, repoFilter)
			}
			return fmt.Errorf("plugin '%s' not found", pluginName)
		}
	}

	// Handle --skill flags
	for _, skillName := range skillNames {
		matches := findSkillMatches(repos, skillName, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("skill '%s' not found", skillName)
		case 1:
			skillsToLink = append(skillsToLink, matches[0])
		default:
			return ambiguousSkillError(skillName, matches)
		}
	}

	// Handle --command flags
	for _, commandName := range commandNames {
		matches := findCommandMatches(repos, commandName, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("command '%s' not found", commandName)
		case 1:
			commandsToLink = append(commandsToLink, matches[0])
		default:
			return ambiguousCommandError(commandName, matches)
		}
	}

	// Handle --agent flags
	for _, agentName := range agentNames {
		matches := findAgentMatches(repos, agentName, repoFilter)
		switch len(matches) {
		case 0:
			return fmt.Errorf("agent '%s' not found", agentName)
		case 1:
			agentsToLink = append(agentsToLink, matches[0])
		default:
			return ambiguousAgentError(agentName, matches)
		}
	}

	// Handle --hooks flags and bundle hook repo names
	if len(hookRepoNames) > 0 || len(bundleHookRepoNames) > 0 {
		// Combine all hook repo names (from flags and bundles)
		allHookRepoNames := make(map[string]bool)
		for _, name := range hookRepoNames {
			allHookRepoNames[name] = true
		}
		for _, name := range bundleHookRepoNames {
			allHookRepoNames[name] = true
		}

		// Resolve hooks from each requested repo
		for repoName := range allHookRepoNames {
			found := false
			for _, repo := range repos {
				if repo.Name == repoName {
					hooksToLink = append(hooksToLink, repo.Hooks...)
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("hooks repository '%s' not found", repoName)
			}
		}
	}

	// Handle --mcp flags and bundle MCP servers
	if len(mcpNames) > 0 || len(bundleMCPServerNames) > 0 {
		// Load all MCP servers from plugins and user config
		allServers, conflicts, err := mcp.LoadAllServers(pluginsDir)
		if err != nil {
			return fmt.Errorf("loading MCP servers: %w", err)
		}

		// Print any conflicts as warnings (non-fatal)
		for _, c := range conflicts {
			fmt.Printf("Warning: MCP server '%s' from %s overrides %s\n",
				c.Name, c.NewServer.Source, c.OldServer.Source)
		}

		// Resolve each requested MCP server name from --mcp flags
		for _, mcpName := range mcpNames {
			server, found := findMCPServerByName(allServers, mcpName)
			if !found {
				return fmt.Errorf("MCP server '%s' not found", mcpName)
			}
			mcpServersToLink = append(mcpServersToLink, server)
		}

		// Resolve MCP servers from bundles
		for _, mcpName := range bundleMCPServerNames {
			server, found := findMCPServerByName(allServers, mcpName)
			if !found {
				return fmt.Errorf("MCP server '%s' not found (from bundle)", mcpName)
			}
			// Avoid duplicates if same server specified in both --mcp and bundle
			alreadyAdded := false
			for _, existing := range mcpServersToLink {
				if existing.Name == server.Name {
					alreadyAdded = true
					break
				}
			}
			if !alreadyAdded {
				mcpServersToLink = append(mcpServersToLink, server)
			}
		}
	}

	// Handle --lsp flags and bundle LSP servers
	if len(lspNames) > 0 || len(bundleLSPServerNames) > 0 {
		// Load all LSP servers from plugins
		allLSPServers, conflicts, err := lsp.LoadAllServers(pluginsDir)
		if err != nil {
			return fmt.Errorf("loading LSP servers: %w", err)
		}

		// Print any conflicts as warnings (non-fatal)
		for _, c := range conflicts {
			fmt.Printf("Warning: LSP server '%s' from %s overrides %s\n",
				c.Name, c.NewServer.Source, c.OldServer.Source)
		}

		// Resolve each requested LSP server name from --lsp flags
		for _, lspName := range lspNames {
			server, found := findLSPServerByName(allLSPServers, lspName)
			if !found {
				return fmt.Errorf("LSP server '%s' not found", lspName)
			}
			lspServersToLink = append(lspServersToLink, server)
		}

		// Resolve LSP servers from bundles
		for _, lspName := range bundleLSPServerNames {
			server, found := findLSPServerByName(allLSPServers, lspName)
			if !found {
				return fmt.Errorf("LSP server '%s' not found (from bundle)", lspName)
			}
			// Avoid duplicates if same server specified in both --lsp and bundle
			alreadyAdded := false
			for _, existing := range lspServersToLink {
				if existing.Name == server.Name {
					alreadyAdded = true
					break
				}
			}
			if !alreadyAdded {
				lspServersToLink = append(lspServersToLink, server)
			}
		}
	}

	// Validate we have something to link
	totalSkills := len(skillsToLink) + len(bundleSkillPaths)
	totalCommands := len(commandsToLink) + len(bundleCommandPaths)
	totalAgents := len(agentsToLink) + len(bundleAgentPaths)
	totalMCPServers := len(mcpServersToLink)
	totalLSPServers := len(lspServersToLink)
	totalHooks := len(hooksToLink)
	if totalSkills == 0 && totalCommands == 0 && totalAgents == 0 && totalMCPServers == 0 && totalLSPServers == 0 && totalHooks == 0 {
		return fmt.Errorf("no skills, commands, agents, hooks, MCP servers, or LSP servers specified to link")
	}

	// Dry-run output
	if dryRun {
		if len(skillsToLink) > 0 {
			fmt.Printf("Would link %d skill%s to %s:\n", len(skillsToLink), pluralS(len(skillsToLink)), linkDir)
			for _, s := range skillsToLink {
				fmt.Printf("  %s -> %s\n", s.Name, s.Path)
			}
		}
		if len(bundleSkillPaths) > 0 {
			fmt.Printf("Would link %d skill%s from bundles to %s:\n", len(bundleSkillPaths), pluralS(len(bundleSkillPaths)), linkDir)
			for i, path := range bundleSkillPaths {
				fmt.Printf("  %s -> %s\n", bundleSkillNames[i], path)
			}
		}
		if len(commandsToLink) > 0 {
			fmt.Printf("Would link %d command%s to %s:\n", len(commandsToLink), pluralS(len(commandsToLink)), commandsLinkDir)
			for _, c := range commandsToLink {
				fmt.Printf("  %s -> %s\n", c.Name, c.Path)
			}
		}
		if len(bundleCommandPaths) > 0 {
			fmt.Printf("Would link %d command%s from bundles to %s:\n", len(bundleCommandPaths), pluralS(len(bundleCommandPaths)), commandsLinkDir)
			for i, path := range bundleCommandPaths {
				fmt.Printf("  %s -> %s\n", bundleCommandNames[i], path)
			}
		}
		if len(agentsToLink) > 0 {
			fmt.Printf("Would link %d agent%s to %s:\n", len(agentsToLink), pluralS(len(agentsToLink)), agentsLinkDir)
			for _, a := range agentsToLink {
				fmt.Printf("  %s -> %s\n", a.Name, a.Path)
			}
		}
		if len(bundleAgentPaths) > 0 {
			fmt.Printf("Would link %d agent%s from bundles to %s:\n", len(bundleAgentPaths), pluralS(len(bundleAgentPaths)), agentsLinkDir)
			for i, path := range bundleAgentPaths {
				fmt.Printf("  %s -> %s\n", bundleAgentNames[i], path)
			}
		}
		if len(hooksToLink) > 0 {
			settingsFile := "settings.local.json"
			if hooksScope == "shared" {
				settingsFile = "settings.json"
			}
			hooksPath := filepath.Join(hooksTargetDir, settingsFile)
			fmt.Printf("Would link %d hook%s to %s:\n", len(hooksToLink), pluralS(len(hooksToLink)), hooksPath)
			for _, h := range hooksToLink {
				matcher := h.Matcher
				if matcher == "" {
					matcher = "*"
				}
				fmt.Printf("  %s [%s] (%s)\n", h.Event, matcher, h.RepoName)
			}
		}
		if len(mcpServersToLink) > 0 {
			mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
			fmt.Printf("Would link %d MCP server%s to %s:\n", len(mcpServersToLink), pluralS(len(mcpServersToLink)), mcpPath)
			for _, s := range mcpServersToLink {
				fmt.Printf("  %s (%s from %s)\n", s.Name, s.Type, s.Source)
			}
		}
		if len(lspServersToLink) > 0 {
			lspPath := filepath.Join(lspTargetDir, ".lsp.json")
			fmt.Printf("Would link %d LSP server%s to %s:\n", len(lspServersToLink), pluralS(len(lspServersToLink)), lspPath)
			for _, s := range lspServersToLink {
				fmt.Printf("  %s (command: %s from %s)\n", s.Name, s.Command, s.Source)
			}
		}
		return nil
	}

	// Actually link skills
	for _, s := range skillsToLink {
		linkPath := filepath.Join(linkDir, s.Name)
		if err := symlink.Create(linkPath, s.Path); err != nil {
			return fmt.Errorf("linking skill %s: %w", s.Name, err)
		}
	}

	// Link bundle skills
	for i, path := range bundleSkillPaths {
		linkPath := filepath.Join(linkDir, bundleSkillNames[i])
		if err := symlink.Create(linkPath, path); err != nil {
			return fmt.Errorf("linking skill %s: %w", bundleSkillNames[i], err)
		}
	}

	// Actually link commands
	for _, c := range commandsToLink {
		linkPath := filepath.Join(commandsLinkDir, c.Name+".md")
		if err := symlink.Create(linkPath, c.Path); err != nil {
			return fmt.Errorf("linking command %s: %w", c.Name, err)
		}
	}

	// Link bundle commands
	for i, path := range bundleCommandPaths {
		linkPath := filepath.Join(commandsLinkDir, bundleCommandNames[i]+".md")
		if err := symlink.Create(linkPath, path); err != nil {
			return fmt.Errorf("linking command %s: %w", bundleCommandNames[i], err)
		}
	}

	// Actually link agents
	for _, a := range agentsToLink {
		linkPath := filepath.Join(agentsLinkDir, a.Name+".md")
		if err := symlink.Create(linkPath, a.Path); err != nil {
			return fmt.Errorf("linking agent %s: %w", a.Name, err)
		}
	}

	// Link bundle agents
	for i, path := range bundleAgentPaths {
		linkPath := filepath.Join(agentsLinkDir, bundleAgentNames[i]+".md")
		if err := symlink.Create(linkPath, path); err != nil {
			return fmt.Errorf("linking agent %s: %w", bundleAgentNames[i], err)
		}
	}

	// Link hooks to settings file
	var hookConflicts []hooks.Conflict
	if len(hooksToLink) > 0 {
		settingsFile := "settings.local.json"
		if hooksScope == "shared" {
			settingsFile = "settings.json"
		}
		hooksPath := filepath.Join(hooksTargetDir, settingsFile)
		// Ensure the target directory exists
		if err := os.MkdirAll(hooksTargetDir, 0o755); err != nil {
			return fmt.Errorf("creating hooks target directory: %w", err)
		}
		conflicts, err := hooks.MergeInto(hooksPath, hooksToLink)
		if err != nil {
			return fmt.Errorf("linking hooks: %w", err)
		}
		hookConflicts = conflicts
	}

	// Link MCP servers to .mcp.json
	var mcpConflicts []mcp.Conflict
	if len(mcpServersToLink) > 0 {
		mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
		conflicts, err := mcp.MergeInto(mcpPath, mcpServersToLink)
		if err != nil {
			return fmt.Errorf("linking MCP servers: %w", err)
		}
		mcpConflicts = conflicts
	}

	// Link LSP servers to .lsp.json
	var lspConflicts []lsp.Conflict
	if len(lspServersToLink) > 0 {
		lspPath := filepath.Join(lspTargetDir, ".lsp.json")
		conflicts, err := lsp.MergeInto(lspPath, lspServersToLink)
		if err != nil {
			return fmt.Errorf("linking LSP servers: %w", err)
		}
		lspConflicts = conflicts
	}

	// Print success messages
	allSkillNames := make([]string, 0, totalSkills)
	allSkillPaths := make([]string, 0, totalSkills)
	for _, s := range skillsToLink {
		allSkillNames = append(allSkillNames, s.Name)
		allSkillPaths = append(allSkillPaths, s.Path)
	}
	allSkillNames = append(allSkillNames, bundleSkillNames...)
	allSkillPaths = append(allSkillPaths, bundleSkillPaths...)

	allCommandNames := make([]string, 0, totalCommands)
	allCommandPaths := make([]string, 0, totalCommands)
	for _, c := range commandsToLink {
		allCommandNames = append(allCommandNames, c.Name)
		allCommandPaths = append(allCommandPaths, c.Path)
	}
	allCommandNames = append(allCommandNames, bundleCommandNames...)
	allCommandPaths = append(allCommandPaths, bundleCommandPaths...)

	if len(allSkillNames) > 0 {
		if output.IsInteractive() {
			fmt.Printf("Linked %d skill%s to %s/:\n", len(allSkillNames), pluralS(len(allSkillNames)), linkDir)
			for i, name := range allSkillNames {
				fmt.Printf("  %s -> %s\n", name, allSkillPaths[i])
			}
		} else {
			for _, name := range allSkillNames {
				fmt.Println(name)
			}
		}
	}
	if len(allCommandNames) > 0 {
		if output.IsInteractive() {
			fmt.Printf("Linked %d command%s to %s/:\n", len(allCommandNames), pluralS(len(allCommandNames)), commandsLinkDir)
			for i, name := range allCommandNames {
				fmt.Printf("  %s -> %s\n", name, allCommandPaths[i])
			}
		} else {
			for _, name := range allCommandNames {
				fmt.Println(name)
			}
		}
	}

	allAgentNames := make([]string, 0, totalAgents)
	allAgentPaths := make([]string, 0, totalAgents)
	for _, a := range agentsToLink {
		allAgentNames = append(allAgentNames, a.Name)
		allAgentPaths = append(allAgentPaths, a.Path)
	}
	allAgentNames = append(allAgentNames, bundleAgentNames...)
	allAgentPaths = append(allAgentPaths, bundleAgentPaths...)

	if len(allAgentNames) > 0 {
		if output.IsInteractive() {
			fmt.Printf("Linked %d agent%s to %s/:\n", len(allAgentNames), pluralS(len(allAgentNames)), agentsLinkDir)
			for i, name := range allAgentNames {
				fmt.Printf("  %s -> %s\n", name, allAgentPaths[i])
			}
		} else {
			for _, name := range allAgentNames {
				fmt.Println(name)
			}
		}
	}

	if len(hooksToLink) > 0 {
		settingsFile := "settings.local.json"
		if hooksScope == "shared" {
			settingsFile = "settings.json"
		}
		hooksPath := filepath.Join(hooksTargetDir, settingsFile)
		// Print conflict warnings
		for _, c := range hookConflicts {
			fmt.Printf("Warning: hook '%s [%s]' overwrote existing config in %s\n", c.Event, c.Matcher, settingsFile)
		}
		if output.IsInteractive() {
			fmt.Printf("Linked %d hook%s to %s:\n", len(hooksToLink), pluralS(len(hooksToLink)), hooksPath)
			for _, h := range hooksToLink {
				matcher := h.Matcher
				if matcher == "" {
					matcher = "*"
				}
				fmt.Printf("  %s [%s] (%s)\n", h.Event, matcher, h.RepoName)
			}
		} else {
			for _, h := range hooksToLink {
				fmt.Printf("%s:%s\n", h.Event, h.Matcher)
			}
		}
	}

	if len(mcpServersToLink) > 0 {
		mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
		// Print conflict warnings
		for _, c := range mcpConflicts {
			fmt.Printf("Warning: MCP server '%s' overwrote existing config in .mcp.json\n", c.Name)
		}
		if output.IsInteractive() {
			fmt.Printf("Linked %d MCP server%s to %s:\n", len(mcpServersToLink), pluralS(len(mcpServersToLink)), mcpPath)
			for _, s := range mcpServersToLink {
				fmt.Printf("  %s (%s from %s)\n", s.Name, s.Type, s.Source)
			}
		} else {
			for _, s := range mcpServersToLink {
				fmt.Println(s.Name)
			}
		}
	}

	if len(lspServersToLink) > 0 {
		lspPath := filepath.Join(lspTargetDir, ".lsp.json")
		// Print conflict warnings
		for _, c := range lspConflicts {
			fmt.Printf("Warning: LSP server '%s' overwrote existing config in .lsp.json\n", c.Name)
		}
		if output.IsInteractive() {
			fmt.Printf("Linked %d LSP server%s to %s:\n", len(lspServersToLink), pluralS(len(lspServersToLink)), lspPath)
			for _, s := range lspServersToLink {
				fmt.Printf("  %s (command: %s from %s)\n", s.Name, s.Command, s.Source)
			}
		} else {
			for _, s := range lspServersToLink {
				fmt.Println(s.Name)
			}
		}
	}

	return nil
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

func ambiguousSkillError(skillName string, matches []plugin.Skill) error {
	msg := fmt.Sprintf("Multiple skills named '%s' found:", skillName)
	for _, m := range matches {
		msg += fmt.Sprintf("\n  - %s/%s", m.RepoName, filepath.Base(filepath.Dir(m.Path))+"/"+m.Name)
	}
	msg += "\nUse --repo to specify which repository."
	return fmt.Errorf("%s", msg)
}

func findCommandMatches(repos []plugin.Repository, commandName, repoFilter string) []plugin.Command {
	var matches []plugin.Command
	for _, repo := range repos {
		if repoFilter != "" && repo.Name != repoFilter {
			continue
		}
		commands := plugin.ResolveCommands(repo)
		for _, c := range commands {
			if c.Name == commandName {
				matches = append(matches, c)
			}
		}
	}
	return matches
}

func ambiguousCommandError(commandName string, matches []plugin.Command) error {
	msg := fmt.Sprintf("Multiple commands named '%s' found:", commandName)
	for _, m := range matches {
		msg += fmt.Sprintf("\n  - %s/%s", m.RepoName, filepath.Base(filepath.Dir(m.Path))+"/"+m.Name)
	}
	msg += "\nUse --repo to specify which repository."
	return fmt.Errorf("%s", msg)
}

func findAgentMatches(repos []plugin.Repository, agentName, repoFilter string) []plugin.Agent {
	var matches []plugin.Agent
	for _, repo := range repos {
		if repoFilter != "" && repo.Name != repoFilter {
			continue
		}
		for _, a := range repo.Agents {
			if a.Name == agentName {
				matches = append(matches, a)
			}
		}
	}
	return matches
}

func ambiguousAgentError(agentName string, matches []plugin.Agent) error {
	msg := fmt.Sprintf("Multiple agents named '%s' found:", agentName)
	for _, m := range matches {
		msg += fmt.Sprintf("\n  - %s/%s", m.RepoName, filepath.Base(filepath.Dir(m.Path))+"/"+m.Name)
	}
	msg += "\nUse --repo to specify which repository."
	return fmt.Errorf("%s", msg)
}

func buildTreeFromRepos(repos []plugin.Repository) []*tui.TreeNode {
	return buildTreeFromReposWithServers(repos, nil, nil)
}

func buildTreeFromReposWithServers(repos []plugin.Repository, mcpServers []plugin.MCPServer, lspServers []plugin.LSPServer) []*tui.TreeNode {
	var roots []*tui.TreeNode
	for _, repo := range repos {
		repoNode := &tui.TreeNode{
			Name:     repo.Name,
			NodeType: tui.NodeTypeRepo,
			Expanded: true,
		}
		for _, p := range repo.Marketplace.Plugins {
			pluginNode := &tui.TreeNode{
				Name:     p.Name,
				NodeType: tui.NodeTypePlugin,
			}

			// Resolve skills and commands for this plugin
			skills := plugin.ResolveSkills(repo)
			commands := plugin.ResolveCommands(repo)

			// Filter skills for this plugin
			var pluginSkills []plugin.Skill
			for _, s := range skills {
				if s.PluginName == p.Name {
					pluginSkills = append(pluginSkills, s)
				}
			}

			// Filter commands for this plugin
			var pluginCommands []plugin.Command
			for _, c := range commands {
				if c.PluginName == p.Name {
					pluginCommands = append(pluginCommands, c)
				}
			}

			// Filter agents for this plugin (agents are already resolved on repo)
			var pluginAgents []plugin.Agent
			for _, a := range repo.Agents {
				if a.PluginName == p.Name {
					pluginAgents = append(pluginAgents, a)
				}
			}

			// Create Skills category node if there are skills
			if len(pluginSkills) > 0 {
				skillsCategoryNode := &tui.TreeNode{
					Name:     "Skills",
					NodeType: tui.NodeTypeCategory,
					Expanded: true,
				}
				for _, s := range pluginSkills {
					skillNode := &tui.TreeNode{
						Name:       s.Name,
						NodeType:   tui.NodeTypeSkill,
						ItemPath:   s.Path,
						RepoName:   s.RepoName,
						PluginName: s.PluginName,
					}
					skillsCategoryNode.Children = append(skillsCategoryNode.Children, skillNode)
				}
				pluginNode.Children = append(pluginNode.Children, skillsCategoryNode)
			}

			// Create Commands category node if there are commands
			if len(pluginCommands) > 0 {
				commandsCategoryNode := &tui.TreeNode{
					Name:     "Commands",
					NodeType: tui.NodeTypeCategory,
					Expanded: true,
				}
				for _, c := range pluginCommands {
					commandNode := &tui.TreeNode{
						Name:       c.Name,
						NodeType:   tui.NodeTypeCommand,
						ItemPath:   c.Path,
						RepoName:   c.RepoName,
						PluginName: c.PluginName,
					}
					commandsCategoryNode.Children = append(commandsCategoryNode.Children, commandNode)
				}
				pluginNode.Children = append(pluginNode.Children, commandsCategoryNode)
			}

			// Create Agents category node if there are agents
			if len(pluginAgents) > 0 {
				agentsCategoryNode := &tui.TreeNode{
					Name:     "Agents",
					NodeType: tui.NodeTypeCategory,
					Expanded: true,
				}
				for _, a := range pluginAgents {
					agentNode := &tui.TreeNode{
						Name:       a.Name,
						NodeType:   tui.NodeTypeAgent,
						ItemPath:   a.Path,
						RepoName:   a.RepoName,
						PluginName: a.PluginName,
					}
					agentsCategoryNode.Children = append(agentsCategoryNode.Children, agentNode)
				}
				pluginNode.Children = append(pluginNode.Children, agentsCategoryNode)
			}

			// Only add plugin node if it has skills, commands, or agents
			if len(pluginNode.Children) > 0 {
				repoNode.Children = append(repoNode.Children, pluginNode)
			}
		}

		// Add Hooks category node at repo level if there are hooks
		if len(repo.Hooks) > 0 {
			hooksCategoryNode := &tui.TreeNode{
				Name:     "Hooks",
				NodeType: tui.NodeTypeCategory,
				Expanded: true,
			}
			// Group hooks by event name for better display
			hooksByEvent := make(map[string][]plugin.Hook)
			for _, h := range repo.Hooks {
				hooksByEvent[h.Event] = append(hooksByEvent[h.Event], h)
			}
			for eventName, eventHooks := range hooksByEvent {
				for i, h := range eventHooks {
					// Create a unique name for each hook
					hookName := eventName
					if h.Matcher != "" {
						hookName = fmt.Sprintf("%s [%s]", eventName, h.Matcher)
					}
					if len(eventHooks) > 1 {
						hookName = fmt.Sprintf("%s #%d", hookName, i+1)
					}
					hookNode := &tui.TreeNode{
						Name:       hookName,
						NodeType:   tui.NodeTypeHook,
						ItemPath:   h.SourcePath,
						RepoName:   h.RepoName,
						PluginName: h.PluginName,
					}
					hooksCategoryNode.Children = append(hooksCategoryNode.Children, hookNode)
				}
			}
			repoNode.Children = append(repoNode.Children, hooksCategoryNode)
		}

		if len(repoNode.Children) > 0 {
			roots = append(roots, repoNode)
		}
	}

	// Add MCP Servers as a separate top-level node if there are any
	if len(mcpServers) > 0 {
		mcpRootNode := &tui.TreeNode{
			Name:     "MCP Servers",
			NodeType: tui.NodeTypeCategory,
			Expanded: true,
		}
		for _, s := range mcpServers {
			serverNode := &tui.TreeNode{
				Name:     s.Name,
				NodeType: tui.NodeTypeMCPServer,
			}
			mcpRootNode.Children = append(mcpRootNode.Children, serverNode)
		}
		roots = append(roots, mcpRootNode)
	}

	// Add LSP Servers as a separate top-level node if there are any
	if len(lspServers) > 0 {
		lspRootNode := &tui.TreeNode{
			Name:     "LSP Servers",
			NodeType: tui.NodeTypeCategory,
			Expanded: true,
		}
		for _, s := range lspServers {
			serverNode := &tui.TreeNode{
				Name:     s.Name,
				NodeType: tui.NodeTypeLSPServer,
			}
			lspRootNode.Children = append(lspRootNode.Children, serverNode)
		}
		roots = append(roots, lspRootNode)
	}

	return roots
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// findMCPServerByName searches for an MCP server by name in the given slice.
func findMCPServerByName(servers []plugin.MCPServer, name string) (plugin.MCPServer, bool) {
	for _, s := range servers {
		if s.Name == name {
			return s, true
		}
	}
	return plugin.MCPServer{}, false
}

// findLSPServerByName searches for an LSP server by name in the given slice.
func findLSPServerByName(servers []plugin.LSPServer, name string) (plugin.LSPServer, bool) {
	for _, s := range servers {
		if s.Name == name {
			return s, true
		}
	}
	return plugin.LSPServer{}, false
}
