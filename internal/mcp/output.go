package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// mcpJSONFile represents the structure of a .mcp.json file.
type mcpJSONFile struct {
	MCPServers map[string]mcpJSONServer `json:"mcpServers"`
}

// mcpJSONServer represents a single MCP server entry in .mcp.json.
type mcpJSONServer struct {
	Type    string            `json:"type,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// ReadFile reads and parses an existing .mcp.json file.
// Returns an empty slice if the file doesn't exist.
func ReadFile(path string) ([]plugin.MCPServer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading .mcp.json: %w", err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing .mcp.json: %w", err)
	}

	var servers []plugin.MCPServer
	for name, serverJSON := range file.MCPServers {
		server := plugin.MCPServer{
			Name:    name,
			Type:    inferJSONServerType(serverJSON),
			URL:     serverJSON.URL,
			Headers: serverJSON.Headers,
			Command: serverJSON.Command,
			Args:    serverJSON.Args,
			Env:     serverJSON.Env,
			Source:  "file",
		}
		servers = append(servers, server)
	}

	return servers, nil
}

// WriteFile writes MCP servers to a .mcp.json file.
// Creates or overwrites the file at the given path.
func WriteFile(path string, servers []plugin.MCPServer) error {
	file := mcpJSONFile{
		MCPServers: make(map[string]mcpJSONServer),
	}

	for _, server := range servers {
		file.MCPServers[server.Name] = serverToJSON(server)
	}

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling .mcp.json: %w", err)
	}

	// Add trailing newline for Unix conventions
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing .mcp.json: %w", err)
	}

	return nil
}

// MergeInto merges new servers into an existing .mcp.json file.
// Preserves existing entries, updates entries with the same name.
// Creates the file if it doesn't exist.
// Returns conflicts when server names collide with different configs.
func MergeInto(path string, newServers []plugin.MCPServer) ([]Conflict, error) {
	existing, err := ReadFile(path)
	if err != nil {
		return nil, err
	}

	var conflicts []Conflict

	// Build a map of existing servers
	serverMap := make(map[string]plugin.MCPServer)
	for _, server := range existing {
		serverMap[server.Name] = server
	}

	// Merge in new servers
	for _, server := range newServers {
		if existingServer, exists := serverMap[server.Name]; exists {
			// Check for conflict (only report if configs differ)
			if !serversEqual(existingServer, server) {
				conflicts = append(conflicts, Conflict{
					Name:      server.Name,
					OldServer: existingServer,
					NewServer: server,
				})
			}
		}
		serverMap[server.Name] = server
	}

	// Convert map to slice (sorted for deterministic output)
	result := make([]plugin.MCPServer, 0, len(serverMap))
	for _, server := range serverMap {
		result = append(result, server)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	if err := WriteFile(path, result); err != nil {
		return nil, err
	}

	return conflicts, nil
}

// serverToJSON converts an MCPServer to the JSON representation for .mcp.json.
func serverToJSON(server plugin.MCPServer) mcpJSONServer {
	js := mcpJSONServer{
		Env: server.Env,
	}

	switch server.Type {
	case plugin.MCPServerTypeHTTP:
		js.Type = "http"
		js.URL = server.URL
		js.Headers = server.Headers
	case plugin.MCPServerTypeSSE:
		js.Type = "sse"
		js.URL = server.URL
		js.Headers = server.Headers
	case plugin.MCPServerTypeStdio:
		js.Type = "stdio"
		js.Command = server.Command
		js.Args = server.Args
	default:
		// Unknown type, include all fields
		js.Type = string(server.Type)
		js.URL = server.URL
		js.Headers = server.Headers
		js.Command = server.Command
		js.Args = server.Args
	}

	return js
}

// inferJSONServerType determines the MCP server type from its JSON configuration.
func inferJSONServerType(s mcpJSONServer) plugin.MCPServerType {
	if s.Type != "" {
		return plugin.MCPServerType(s.Type)
	}
	// Infer from fields: if has Command, it's stdio; if has URL, it's http
	if s.Command != "" {
		return plugin.MCPServerTypeStdio
	}
	if s.URL != "" {
		return plugin.MCPServerTypeHTTP
	}
	// Default to stdio if neither is set
	return plugin.MCPServerTypeStdio
}

// ToJSON converts MCP servers to a JSON byte slice suitable for stdout output.
func ToJSON(servers []plugin.MCPServer) ([]byte, error) {
	file := mcpJSONFile{
		MCPServers: make(map[string]mcpJSONServer),
	}

	for _, server := range servers {
		file.MCPServers[server.Name] = serverToJSON(server)
	}

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling MCP servers to JSON: %w", err)
	}

	// Add trailing newline
	data = append(data, '\n')

	return data, nil
}
