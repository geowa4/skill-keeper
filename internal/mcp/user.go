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
