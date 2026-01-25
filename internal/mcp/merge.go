package mcp

import (
	"reflect"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// Conflict represents a naming conflict when servers with the same name
// are defined in multiple sources.
type Conflict struct {
	Name      string           // Server name that conflicted
	OldServer plugin.MCPServer // The server that was replaced
	NewServer plugin.MCPServer // The server that replaced it
}

// LoadAllServers discovers and loads MCP servers from all sources:
// 1. Plugin repositories (from pluginsDir)
// 2. User-defined servers (from ~/.config/skill-keeper/mcp-servers.yaml)
//
// Later sources override earlier ones (user > plugin).
// Returns conflicts when server names collide:
// - If configs differ: conflict is reported
// - If configs are identical: silent (no conflict)
func LoadAllServers(pluginsDir string) ([]plugin.MCPServer, []Conflict, error) {
	return LoadAllServersWithUserPath(pluginsDir, UserMCPServersPath())
}

// LoadAllServersWithUserPath is like LoadAllServers but allows specifying
// a custom path for user-defined servers (useful for testing).
func LoadAllServersWithUserPath(pluginsDir, userServersPath string) ([]plugin.MCPServer, []Conflict, error) {
	var conflicts []Conflict

	// Build a map for fast lookup and conflict detection
	serverMap := make(map[string]plugin.MCPServer)

	// 1. Load plugin servers first (lower priority)
	pluginServers, err := plugin.DiscoverMCPServers(pluginsDir)
	if err != nil {
		return nil, nil, err
	}
	for _, server := range pluginServers {
		if existing, exists := serverMap[server.Name]; exists {
			// Conflict between plugin servers
			if !serversEqual(existing, server) {
				conflicts = append(conflicts, Conflict{
					Name:      server.Name,
					OldServer: existing,
					NewServer: server,
				})
			}
		}
		serverMap[server.Name] = server
	}

	// 2. Load user servers (higher priority, overwrite plugin servers)
	userServers, err := LoadUserMCPServersFrom(userServersPath)
	if err != nil {
		return nil, nil, err
	}
	for _, server := range userServers {
		if existing, exists := serverMap[server.Name]; exists {
			// Conflict between user and plugin (or user and user if yaml has duplicates)
			if !serversEqual(existing, server) {
				conflicts = append(conflicts, Conflict{
					Name:      server.Name,
					OldServer: existing,
					NewServer: server,
				})
			}
		}
		serverMap[server.Name] = server
	}

	// Convert map to slice
	result := make([]plugin.MCPServer, 0, len(serverMap))
	for _, server := range serverMap {
		result = append(result, server)
	}

	return result, conflicts, nil
}

// serversEqual compares two MCP servers for equality, ignoring source tracking fields.
// Used to determine if a conflict should be reported (only if configs actually differ).
func serversEqual(a, b plugin.MCPServer) bool {
	// Compare all config fields except source tracking (Name, RepoName, Source)
	return a.Type == b.Type &&
		a.URL == b.URL &&
		a.Command == b.Command &&
		reflect.DeepEqual(a.Headers, b.Headers) &&
		reflect.DeepEqual(a.Args, b.Args) &&
		reflect.DeepEqual(a.Env, b.Env)
}
