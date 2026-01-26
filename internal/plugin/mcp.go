package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const mcpServersPath = ".claude-plugin/mcp-servers.json"

// mcpServerJSON represents the JSON structure of an MCP server in mcp-servers.json.
// This matches the Claude Code .mcp.json format.
type mcpServerJSON struct {
	Type    string            `json:"type,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// mcpServersFile represents the structure of .claude-plugin/mcp-servers.json.
type mcpServersFile struct {
	MCPServers map[string]mcpServerJSON `json:"mcpServers"`
}

// pluginFile represents the structure of .claude-plugin/plugin.json
// for extracting MCP and LSP server definitions.
type pluginFile struct {
	MCPServers map[string]mcpServerJSON `json:"mcpServers"`
}

// ParseMCPServers reads and parses MCP servers from a repository path.
// It checks multiple locations in order of precedence (lowest to highest):
// 1. Per-plugin .mcp.json files (per Claude plugins spec)
// 2. Repo-root .claude-plugin/plugin.json (legacy/backward compat)
// 3. Repo-root .claude-plugin/mcp-servers.json (legacy/backward compat)
// Returns an empty slice if no servers are defined.
func ParseMCPServers(repoPath string) ([]MCPServer, error) {
	repoName := filepath.Base(repoPath)
	serverMap := make(map[string]MCPServer)

	// 1. Check .mcp.json in each plugin directory (lowest precedence, per Claude plugins spec)
	// Per spec: .mcp.json is at the plugin root level, not the repo root
	// Supports both wrapper format {"mcpServers": {...}} and flat format {"name": {...}}
	marketplace, err := ParseMarketplace(repoPath)
	if err == nil {
		for _, p := range marketplace.Plugins {
			mcpPath := filepath.Join(repoPath, p.Source, ".mcp.json")
			if data, err := os.ReadFile(mcpPath); err == nil {
				// Try wrapper format first (Claude Code format)
				var file mcpServersFile
				if json.Unmarshal(data, &file) == nil && file.MCPServers != nil {
					for name, serverJSON := range file.MCPServers {
						serverMap[name] = MCPServer{
							Name:     name,
							Type:     inferServerType(serverJSON),
							URL:      serverJSON.URL,
							Headers:  serverJSON.Headers,
							Command:  serverJSON.Command,
							Args:     serverJSON.Args,
							Env:      serverJSON.Env,
							RepoName: repoName,
							Source:   fmt.Sprintf("plugin:%s", repoName),
						}
					}
				} else {
					// Fall back to flat format
					var servers map[string]mcpServerJSON
					if json.Unmarshal(data, &servers) == nil {
						for name, serverJSON := range servers {
							serverMap[name] = MCPServer{
								Name:     name,
								Type:     inferServerType(serverJSON),
								URL:      serverJSON.URL,
								Headers:  serverJSON.Headers,
								Command:  serverJSON.Command,
								Args:     serverJSON.Args,
								Env:      serverJSON.Env,
								RepoName: repoName,
								Source:   fmt.Sprintf("plugin:%s", repoName),
							}
						}
					}
				}
			}
		}
	}

	// 2. Check repo-root plugin.json (medium precedence, legacy/backward compat)
	pluginPath := filepath.Join(repoPath, ".claude-plugin", "plugin.json")
	if data, err := os.ReadFile(pluginPath); err == nil {
		var pf pluginFile
		if json.Unmarshal(data, &pf) == nil && pf.MCPServers != nil {
			for name, serverJSON := range pf.MCPServers {
				serverMap[name] = MCPServer{
					Name:     name,
					Type:     inferServerType(serverJSON),
					URL:      serverJSON.URL,
					Headers:  serverJSON.Headers,
					Command:  serverJSON.Command,
					Args:     serverJSON.Args,
					Env:      serverJSON.Env,
					RepoName: repoName,
					Source:   fmt.Sprintf("plugin:%s", repoName),
				}
			}
		}
	}

	// 3. Check dedicated mcp-servers.json (highest precedence, legacy/backward compat)
	mcpPath := filepath.Join(repoPath, mcpServersPath)
	if data, err := os.ReadFile(mcpPath); err == nil {
		var file mcpServersFile
		if err := json.Unmarshal(data, &file); err != nil {
			return nil, fmt.Errorf("parsing mcp-servers.json: %w", err)
		}
		for name, serverJSON := range file.MCPServers {
			serverMap[name] = MCPServer{
				Name:     name,
				Type:     inferServerType(serverJSON),
				URL:      serverJSON.URL,
				Headers:  serverJSON.Headers,
				Command:  serverJSON.Command,
				Args:     serverJSON.Args,
				Env:      serverJSON.Env,
				RepoName: repoName,
				Source:   fmt.Sprintf("plugin:%s", repoName),
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("reading mcp-servers.json: %w", err)
	}

	// Return nil if no servers found (preserves original behavior)
	if len(serverMap) == 0 {
		return nil, nil
	}

	var servers []MCPServer
	for _, server := range serverMap {
		servers = append(servers, server)
	}

	return servers, nil
}

// inferServerType determines the MCP server type from its configuration.
// If type is explicitly set, uses that. Otherwise infers from fields.
func inferServerType(s mcpServerJSON) MCPServerType {
	if s.Type != "" {
		return MCPServerType(s.Type)
	}
	// Infer from fields: if has Command, it's stdio; if has URL, it's http (default for URL-based)
	if s.Command != "" {
		return MCPServerTypeStdio
	}
	if s.URL != "" {
		return MCPServerTypeHTTP
	}
	// Default to stdio if neither is set
	return MCPServerTypeStdio
}

// HasMCPServers checks whether a repository path contains an mcp-servers.json file.
func HasMCPServers(repoPath string) bool {
	path := filepath.Join(repoPath, mcpServersPath)
	_, err := os.Stat(path)
	return err == nil
}

// DiscoverMCPServers walks the plugins directory and returns all MCP servers
// found across all repositories.
func DiscoverMCPServers(pluginsDir string) ([]MCPServer, error) {
	repoPaths, err := ListRepositories(pluginsDir)
	if err != nil {
		return nil, err
	}

	var allServers []MCPServer
	for _, repoPath := range repoPaths {
		servers, err := ParseMCPServers(repoPath)
		if err != nil {
			// Skip repos with parse errors but log could be added here
			continue
		}
		allServers = append(allServers, servers...)
	}

	return allServers, nil
}

// ResolveMCPServers returns all MCPServer structs for a given repository.
// This is analogous to ResolveSkills and ResolveCommands.
func ResolveMCPServers(repo Repository) []MCPServer {
	servers, err := ParseMCPServers(repo.Path)
	if err != nil {
		return nil
	}
	return servers
}
