package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// mcpServerJSON represents the JSON structure of an MCP server in .mcp.json.
// This matches the Claude Code .mcp.json format.
type mcpServerJSON struct {
	Type    string            `json:"type,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// mcpServersFile represents the structure of .mcp.json with wrapper format.
type mcpServersFile struct {
	MCPServers map[string]mcpServerJSON `json:"mcpServers"`
}

// pluginFile represents the structure of .claude-plugin/plugin.json
// for extracting MCP and LSP server definitions.
type pluginFile struct {
	MCPServers map[string]mcpServerJSON `json:"mcpServers"`
}

// ParseMCPServers reads and parses MCP servers from a repository path.
// It checks locations per the official Claude Code plugin spec (lowest to highest precedence):
// 1. Per-plugin .mcp.json files (at plugin source directory)
// 2. Inline mcpServers in .claude-plugin/plugin.json (higher precedence)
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

	// 2. Check repo-root plugin.json (higher precedence, per Claude plugins spec)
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

// HasMCPServers checks whether a repository path contains any MCP server configuration.
// It checks per-plugin .mcp.json files and inline mcpServers in plugin.json.
func HasMCPServers(repoPath string) bool {
	// Check inline mcpServers in plugin.json
	pluginPath := filepath.Join(repoPath, ".claude-plugin", "plugin.json")
	if data, err := os.ReadFile(pluginPath); err == nil {
		var pf pluginFile
		if json.Unmarshal(data, &pf) == nil && len(pf.MCPServers) > 0 {
			return true
		}
	}

	// Check per-plugin .mcp.json files
	marketplace, err := ParseMarketplace(repoPath)
	if err == nil {
		for _, p := range marketplace.Plugins {
			mcpPath := filepath.Join(repoPath, p.Source, ".mcp.json")
			if _, err := os.Stat(mcpPath); err == nil {
				return true
			}
		}
	}

	return false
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
