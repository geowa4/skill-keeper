package mcp

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"gopkg.in/yaml.v3"
)

const userMCPServersFilename = "mcp-servers.yaml"

// userMCPServerYAML represents the YAML structure of a user-defined MCP server.
type userMCPServerYAML struct {
	Type    string            `yaml:"type,omitempty"`
	URL     string            `yaml:"url,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty"`
	Command string            `yaml:"command,omitempty"`
	Args    []string          `yaml:"args,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
}

// userMCPServersFile represents the structure of mcp-servers.yaml.
type userMCPServersFile struct {
	MCPServers map[string]userMCPServerYAML `yaml:"mcpServers"`
}

// UserMCPServersPath returns the path to the user-defined MCP servers file.
func UserMCPServersPath() string {
	return filepath.Join(config.ConfigDir(), userMCPServersFilename)
}

// LoadUserMCPServers reads and parses user-defined MCP servers from the config directory.
// Returns an empty slice if the file doesn't exist.
func LoadUserMCPServers() ([]plugin.MCPServer, error) {
	return LoadUserMCPServersFrom(UserMCPServersPath())
}

// LoadUserMCPServersFrom reads and parses user-defined MCP servers from a specific path.
// Returns an empty slice if the file doesn't exist.
func LoadUserMCPServersFrom(path string) ([]plugin.MCPServer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading user mcp-servers.yaml: %w", err)
	}

	var file userMCPServersFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing user mcp-servers.yaml: %w", err)
	}

	var servers []plugin.MCPServer
	for name, serverYAML := range file.MCPServers {
		server := plugin.MCPServer{
			Name:    name,
			Type:    inferUserServerType(serverYAML),
			URL:     serverYAML.URL,
			Headers: serverYAML.Headers,
			Command: serverYAML.Command,
			Args:    serverYAML.Args,
			Env:     serverYAML.Env,
			Source:  "user",
		}
		servers = append(servers, server)
	}

	return servers, nil
}

// inferUserServerType determines the MCP server type from its configuration.
// If type is explicitly set, uses that. Otherwise infers from fields.
func inferUserServerType(s userMCPServerYAML) plugin.MCPServerType {
	if s.Type != "" {
		return plugin.MCPServerType(s.Type)
	}
	// Infer from fields: if has Command, it's stdio; if has URL, it's http (default for URL-based)
	if s.Command != "" {
		return plugin.MCPServerTypeStdio
	}
	if s.URL != "" {
		return plugin.MCPServerTypeHTTP
	}
	// Default to stdio if neither is set
	return plugin.MCPServerTypeStdio
}

// AddUserMCPServer adds or updates a single MCP server in the user config.
// Returns true if a server was replaced.
func AddUserMCPServer(server plugin.MCPServer) (replaced bool, err error) {
	return AddUserMCPServerTo(UserMCPServersPath(), server)
}

// AddUserMCPServerTo adds or updates a single MCP server at a specific path (for testing).
// Returns true if a server was replaced.
func AddUserMCPServerTo(path string, server plugin.MCPServer) (replaced bool, err error) {
	// Load existing servers
	existingServers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		return false, err
	}

	// Check if server name exists
	for _, s := range existingServers {
		if s.Name == server.Name {
			replaced = true
			break
		}
	}

	// Build the map structure
	serversMap := make(map[string]userMCPServerYAML)
	for _, s := range existingServers {
		if s.Name == server.Name {
			continue // Skip the old one, we'll add the new one
		}
		serversMap[s.Name] = serverToYAML(s)
	}

	// Add the new/updated server
	serversMap[server.Name] = serverToYAML(server)

	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, fmt.Errorf("creating config directory: %w", err)
	}

	// Marshal to YAML and write file
	file := userMCPServersFile{MCPServers: serversMap}
	data, err := yaml.Marshal(&file)
	if err != nil {
		return false, fmt.Errorf("marshaling mcp-servers.yaml: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return false, fmt.Errorf("writing mcp-servers.yaml: %w", err)
	}

	return replaced, nil
}

// serverToYAML converts an MCPServer to the YAML structure.
func serverToYAML(s plugin.MCPServer) userMCPServerYAML {
	y := userMCPServerYAML{
		Env: s.Env,
	}

	switch s.Type {
	case plugin.MCPServerTypeHTTP, plugin.MCPServerTypeSSE:
		y.Type = string(s.Type)
		y.URL = s.URL
		y.Headers = s.Headers
	case plugin.MCPServerTypeStdio:
		// Omit type for stdio (it's the default)
		y.Command = s.Command
		y.Args = s.Args
	}

	return y
}
