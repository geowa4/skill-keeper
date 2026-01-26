package plugin

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DiscoverSkills walks the plugins directory and returns all skills found
// across all repositories and plugins.
func DiscoverSkills(pluginsDir string) ([]Repository, error) {
	repoPaths, err := ListRepositories(pluginsDir)
	if err != nil {
		return nil, err
	}

	var repos []Repository
	for _, repoPath := range repoPaths {
		if !HasMarketplace(repoPath) {
			continue
		}

		marketplace, err := ParseMarketplace(repoPath)
		if err != nil {
			continue
		}

		// Parse MCP servers (optional, may not exist)
		mcpServers, _ := ParseMCPServers(repoPath)
		// Parse LSP servers (optional, may not exist)
		lspServers, _ := ParseLSPServers(repoPath)

		repo := Repository{
			Name:        filepath.Base(repoPath),
			Path:        repoPath,
			Marketplace: marketplace,
			MCPServers:  mcpServers,
			LSPServers:  lspServers,
		}
		// Resolve agents for this repository
		repo.Agents = ResolveAgents(repo)
		// Resolve hooks for this repository
		repo.Hooks = ResolveHooks(repo)
		repos = append(repos, repo)
	}

	return repos, nil
}

// ResolveSkills returns all Skill structs for a given repository,
// populating descriptions from SKILL.md files.
func ResolveSkills(repo Repository) []Skill {
	var skills []Skill
	for _, p := range repo.Marketplace.Plugins {
		for _, skillRef := range p.Skills {
			skillPath := p.ResolveSkillPath(repo.Path, skillRef)
			skillName := filepath.Base(skillRef)
			desc := parseSkillDescription(skillPath)

			skills = append(skills, Skill{
				Name:        skillName,
				Description: desc,
				Path:        skillPath,
				RepoName:    repo.Name,
				PluginName:  p.Name,
			})
		}
	}
	return skills
}

// ResolveCommands returns all Command structs for a given repository,
// autodiscovering .md files from commands/ directories and populating descriptions.
func ResolveCommands(repo Repository) []Command {
	var commands []Command
	for _, p := range repo.Marketplace.Plugins {
		commandsDir := filepath.Join(repo.Path, p.Source, "commands")

		// Check if commands directory exists
		if _, err := os.Stat(commandsDir); os.IsNotExist(err) {
			continue
		}

		// Walk the commands directory to find .md files
		entries, err := os.ReadDir(commandsDir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}

			// Extract command name (filename without .md)
			commandName := strings.TrimSuffix(entry.Name(), ".md")
			commandPath := filepath.Join(commandsDir, entry.Name())
			desc := parseCommandDescription(commandPath)

			commands = append(commands, Command{
				Name:        commandName,
				Description: desc,
				Path:        commandPath,
				RepoName:    repo.Name,
				PluginName:  p.Name,
			})
		}
	}
	return commands
}

// ResolveAgents returns all Agent structs for a given repository,
// autodiscovering .md files from agents/ directories and parsing descriptions from YAML frontmatter.
func ResolveAgents(repo Repository) []Agent {
	var agents []Agent
	for _, p := range repo.Marketplace.Plugins {
		agentsDir := filepath.Join(repo.Path, p.Source, "agents")

		// Check if agents directory exists
		if _, err := os.Stat(agentsDir); os.IsNotExist(err) {
			continue
		}

		// Walk the agents directory to find .md files
		entries, err := os.ReadDir(agentsDir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}

			// Extract agent name (filename without .md)
			agentName := strings.TrimSuffix(entry.Name(), ".md")
			agentPath := filepath.Join(agentsDir, entry.Name())
			desc := parseAgentDescription(agentPath)

			agents = append(agents, Agent{
				Name:        agentName,
				Description: desc,
				Path:        agentPath,
				RepoName:    repo.Name,
				PluginName:  p.Name,
			})
		}
	}
	return agents
}

// parseAgentDescription reads an agent markdown file and extracts the description
// from YAML frontmatter. It looks for a `description:` field in the frontmatter.
func parseAgentDescription(agentPath string) string {
	f, err := os.Open(agentPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	// Check for YAML frontmatter (starts with ---)
	if !scanner.Scan() {
		return ""
	}
	firstLine := strings.TrimSpace(scanner.Text())
	if firstLine != "---" {
		// No frontmatter, fall back to first non-heading line
		return parseDescriptionFromContent(firstLine, scanner)
	}

	// Parse frontmatter looking for description field
	descRegex := regexp.MustCompile(`^description:\s*(.+)$`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "---" {
			// End of frontmatter
			break
		}
		if matches := descRegex.FindStringSubmatch(line); len(matches) == 2 {
			desc := strings.Trim(matches[1], `"'`)
			if len(desc) > 80 {
				return strings.TrimRight(desc[:77], " ") + "..."
			}
			return desc
		}
	}
	return ""
}

// parseDescriptionFromContent parses description from markdown content (non-frontmatter).
func parseDescriptionFromContent(firstLine string, scanner *bufio.Scanner) string {
	// Check first line
	if firstLine != "" && !strings.HasPrefix(firstLine, "#") {
		if len(firstLine) > 80 {
			return strings.TrimRight(firstLine[:77], " ") + "..."
		}
		return firstLine
	}

	// Continue scanning for first non-empty, non-heading line
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if len(line) > 80 {
			return strings.TrimRight(line[:77], " ") + "..."
		}
		return line
	}
	return ""
}

// parseSkillDescription reads a SKILL.md file and extracts a description.
// It first checks for YAML frontmatter with a `description:` field,
// falling back to the first non-empty, non-heading line.
func parseSkillDescription(skillDir string) string {
	path := filepath.Join(skillDir, "SKILL.md")
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	// Check for YAML frontmatter (starts with ---)
	if !scanner.Scan() {
		return ""
	}
	firstLine := strings.TrimSpace(scanner.Text())
	if firstLine != "---" {
		// No frontmatter, fall back to first non-heading line
		return parseDescriptionFromContent(firstLine, scanner)
	}

	// Parse frontmatter looking for description field
	descRegex := regexp.MustCompile(`^description:\s*(.+)$`)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "---" {
			// End of frontmatter, no description found
			break
		}
		if matches := descRegex.FindStringSubmatch(line); len(matches) == 2 {
			desc := strings.Trim(matches[1], `"'`)
			if len(desc) > 80 {
				return strings.TrimRight(desc[:77], " ") + "..."
			}
			return desc
		}
	}
	return ""
}

// parseCommandDescription reads a command markdown file and extracts a description.
// It looks for the first non-empty, non-heading line as a short description.
func parseCommandDescription(commandPath string) string {
	f, err := os.Open(commandPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		// Return first content line as description
		if len(line) > 80 {
			return strings.TrimRight(line[:77], " ") + "..."
		}
		return line
	}
	return ""
}
