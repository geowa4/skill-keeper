package bundle

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/geowa4/skill-keeper/internal/plugin"
	"gopkg.in/yaml.v3"
)

// Load reads a bundle definition from the given directory by name.
func Load(bundlesDir, name string) (Bundle, error) {
	path := filepath.Join(bundlesDir, name+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return Bundle{}, fmt.Errorf("loading bundle '%s': %w", name, err)
	}

	var b Bundle
	if err := yaml.Unmarshal(data, &b); err != nil {
		return Bundle{}, fmt.Errorf("parsing bundle '%s': %w", name, err)
	}
	return b, nil
}

// List returns all bundle definitions found in the bundles directory.
func List(bundlesDir string) ([]Bundle, error) {
	entries, err := os.ReadDir(bundlesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading bundles directory: %w", err)
	}

	var bundles []Bundle
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".yaml")
		b, err := Load(bundlesDir, name)
		if err != nil {
			continue
		}
		bundles = append(bundles, b)
	}
	return bundles, nil
}

// Save writes a bundle definition to the bundles directory.
func Save(bundlesDir string, b Bundle) error {
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		return fmt.Errorf("creating bundles directory: %w", err)
	}

	data, err := yaml.Marshal(b)
	if err != nil {
		return fmt.Errorf("marshaling bundle: %w", err)
	}

	path := filepath.Join(bundlesDir, b.Name+".yaml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing bundle file: %w", err)
	}
	return nil
}

// ResolveSkillPaths takes the bundle's skill references and resolves them
// to absolute paths within the plugins directory.
// Skill references are in the format "repo-name/path/to/skill".
func ResolveSkillPaths(b Bundle, pluginsDir string) []string {
	var paths []string
	for _, ref := range b.Skills {
		paths = append(paths, filepath.Join(pluginsDir, ref))
	}
	return paths
}

// SkillName extracts the skill directory name from a bundle skill reference.
// For example, "anthropics-skills/skills/pdf" returns "pdf".
func SkillName(ref string) string {
	return filepath.Base(ref)
}

// ResolveCommandPaths takes the bundle's command references and resolves them
// to absolute paths within the plugins directory.
// Command references are in the format "repo-name/path/to/command.md".
func ResolveCommandPaths(b Bundle, pluginsDir string) []string {
	var paths []string
	for _, ref := range b.Commands {
		paths = append(paths, filepath.Join(pluginsDir, ref))
	}
	return paths
}

// CommandName extracts the command filename (without .md extension) from a bundle command reference.
// For example, "anthropics-skills/commands/review.md" returns "review".
func CommandName(ref string) string {
	base := filepath.Base(ref)
	return strings.TrimSuffix(base, ".md")
}

// ResolveMCPServers takes a bundle and all available MCP servers and returns
// the servers that match the bundle's MCPServers names.
func ResolveMCPServers(b Bundle, allServers []plugin.MCPServer) []plugin.MCPServer {
	if len(b.MCPServers) == 0 {
		return nil
	}

	// Build a lookup map for efficient matching
	serverMap := make(map[string]plugin.MCPServer)
	for _, server := range allServers {
		serverMap[server.Name] = server
	}

	var result []plugin.MCPServer
	for _, name := range b.MCPServers {
		if server, ok := serverMap[name]; ok {
			result = append(result, server)
		}
	}
	return result
}

// ResolveAgentPaths takes the bundle's agent references and resolves them
// to absolute paths within the plugins directory.
// Agent references are in the format "repo-name/path/to/agent.md".
func ResolveAgentPaths(b Bundle, pluginsDir string) []string {
	var paths []string
	for _, ref := range b.Agents {
		paths = append(paths, filepath.Join(pluginsDir, ref))
	}
	return paths
}

// AgentName extracts the agent filename (without .md extension) from a bundle agent reference.
// For example, "anthropics-skills/agents/researcher.md" returns "researcher".
func AgentName(ref string) string {
	base := filepath.Base(ref)
	return strings.TrimSuffix(base, ".md")
}

// ResolveHooks takes a bundle and all available hooks and returns
// the hooks that match the bundle's Hooks repository references.
func ResolveHooks(b Bundle, allHooks []plugin.Hook) []plugin.Hook {
	if len(b.Hooks) == 0 {
		return nil
	}

	// Build a set of repo names we want
	repoSet := make(map[string]bool)
	for _, repoName := range b.Hooks {
		repoSet[repoName] = true
	}

	var result []plugin.Hook
	for _, hook := range allHooks {
		if repoSet[hook.RepoName] {
			result = append(result, hook)
		}
	}
	return result
}

// ResolveLSPServers takes a bundle and all available LSP servers and returns
// the servers that match the bundle's LSPServers names.
func ResolveLSPServers(b Bundle, allServers []plugin.LSPServer) []plugin.LSPServer {
	if len(b.LSPServers) == 0 {
		return nil
	}

	// Build a lookup map for efficient matching
	serverMap := make(map[string]plugin.LSPServer)
	for _, server := range allServers {
		serverMap[server.Name] = server
	}

	var result []plugin.LSPServer
	for _, name := range b.LSPServers {
		if server, ok := serverMap[name]; ok {
			result = append(result, server)
		}
	}
	return result
}
