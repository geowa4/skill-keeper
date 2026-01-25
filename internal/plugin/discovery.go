package plugin

import (
	"bufio"
	"os"
	"path/filepath"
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

		repo := Repository{
			Name:        filepath.Base(repoPath),
			Path:        repoPath,
			Marketplace: marketplace,
			MCPServers:  mcpServers,
		}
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

// parseSkillDescription reads a SKILL.md file and extracts a description.
// It looks for the first non-empty, non-heading line as a short description.
func parseSkillDescription(skillDir string) string {
	path := filepath.Join(skillDir, "SKILL.md")
	f, err := os.Open(path)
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
