package lsp

import (
	"reflect"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// Conflict represents a naming conflict when servers with the same name
// are defined in multiple sources.
type Conflict struct {
	Name      string           // Server name that conflicted
	OldServer plugin.LSPServer // The server that was replaced
	NewServer plugin.LSPServer // The server that replaced it
}

// LoadAllServers discovers and loads LSP servers from all sources:
// 1. Plugin repositories (from pluginsDir)
// 2. User-defined servers (from ~/.config/skill-keeper/lsp-servers.yaml)
//
// Later sources override earlier ones (user > plugin).
// Returns conflicts when server names collide with different configs.
func LoadAllServers(pluginsDir string) ([]plugin.LSPServer, []Conflict, error) {
	return LoadAllServersWithUserPath(pluginsDir, UserLSPServersPath())
}

// LoadAllServersWithUserPath is like LoadAllServers but allows specifying
// a custom path for user-defined servers (useful for testing).
func LoadAllServersWithUserPath(pluginsDir, userServersPath string) ([]plugin.LSPServer, []Conflict, error) {
	var conflicts []Conflict

	// Build a map for fast lookup and conflict detection
	serverMap := make(map[string]plugin.LSPServer)

	// Load plugin servers
	pluginServers, err := plugin.DiscoverLSPServers(pluginsDir)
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

	// Load user-defined servers (override plugin servers)
	userServers, err := LoadUserLSPServersFrom(userServersPath)
	if err != nil {
		return nil, nil, err
	}
	for _, server := range userServers {
		if existing, exists := serverMap[server.Name]; exists {
			// User server overrides plugin server - report conflict if different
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
	result := make([]plugin.LSPServer, 0, len(serverMap))
	for _, server := range serverMap {
		result = append(result, server)
	}

	return result, conflicts, nil
}

// serversEqual compares two LSP servers for equality, ignoring source tracking fields.
// Used to determine if a conflict should be reported (only if configs actually differ).
func serversEqual(a, b plugin.LSPServer) bool {
	// Compare all config fields except source tracking (Name, RepoName, Source)
	return a.Command == b.Command &&
		a.Transport == b.Transport &&
		a.WorkspaceFolder == b.WorkspaceFolder &&
		a.StartupTimeout == b.StartupTimeout &&
		a.ShutdownTimeout == b.ShutdownTimeout &&
		a.RestartOnCrash == b.RestartOnCrash &&
		a.MaxRestarts == b.MaxRestarts &&
		reflect.DeepEqual(a.Args, b.Args) &&
		reflect.DeepEqual(a.Env, b.Env) &&
		reflect.DeepEqual(a.ExtensionToLanguage, b.ExtensionToLanguage) &&
		reflect.DeepEqual(a.InitializationOptions, b.InitializationOptions) &&
		reflect.DeepEqual(a.Settings, b.Settings)
}
