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

// ParseMCPServers reads and parses MCP servers from a repository path.
// Returns an empty slice if the file doesn't exist.
func ParseMCPServers(repoPath string) ([]MCPServer, error) {
	path := filepath.Join(repoPath, mcpServersPath)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading mcp-servers.json: %w", err)
	}

	var file mcpServersFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing mcp-servers.json: %w", err)
	}

	repoName := filepath.Base(repoPath)
	var servers []MCPServer

	for name, serverJSON := range file.MCPServers {
		server := MCPServer{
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
