package lsp

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// lspJSONServer represents a single LSP server entry in .lsp.json.
type lspJSONServer struct {
	Command               string            `json:"command"`
	Args                  []string          `json:"args,omitempty"`
	ExtensionToLanguage   map[string]string `json:"extensionToLanguage"`
	Transport             string            `json:"transport,omitempty"`
	Env                   map[string]string `json:"env,omitempty"`
	InitializationOptions map[string]any    `json:"initializationOptions,omitempty"`
	Settings              map[string]any    `json:"settings,omitempty"`
	WorkspaceFolder       string            `json:"workspaceFolder,omitempty"`
	StartupTimeout        int               `json:"startupTimeout,omitempty"`
	ShutdownTimeout       int               `json:"shutdownTimeout,omitempty"`
	RestartOnCrash        bool              `json:"restartOnCrash,omitempty"`
	MaxRestarts           int               `json:"maxRestarts,omitempty"`
}

// ReadFile reads and parses an existing .lsp.json file.
// Returns an empty slice if the file doesn't exist.
func ReadFile(path string) ([]plugin.LSPServer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading .lsp.json: %w", err)
	}

	var file map[string]lspJSONServer
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing .lsp.json: %w", err)
	}

	var servers []plugin.LSPServer
	for name, serverJSON := range file {
		server := plugin.LSPServer{
			Name:                  name,
			Command:               serverJSON.Command,
			Args:                  serverJSON.Args,
			ExtensionToLanguage:   serverJSON.ExtensionToLanguage,
			Transport:             serverJSON.Transport,
			Env:                   serverJSON.Env,
			InitializationOptions: serverJSON.InitializationOptions,
			Settings:              serverJSON.Settings,
			WorkspaceFolder:       serverJSON.WorkspaceFolder,
			StartupTimeout:        serverJSON.StartupTimeout,
			ShutdownTimeout:       serverJSON.ShutdownTimeout,
			RestartOnCrash:        serverJSON.RestartOnCrash,
			MaxRestarts:           serverJSON.MaxRestarts,
			Source:                "file",
		}
		// Default transport to stdio if not specified
		if server.Transport == "" {
			server.Transport = "stdio"
		}
		servers = append(servers, server)
	}

	return servers, nil
}

// WriteFile writes LSP servers to a .lsp.json file.
// Creates or overwrites the file at the given path.
func WriteFile(path string, servers []plugin.LSPServer) error {
	file := make(map[string]lspJSONServer)

	for _, server := range servers {
		file[server.Name] = serverToJSON(server)
	}

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling .lsp.json: %w", err)
	}

	// Add trailing newline for Unix conventions
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing .lsp.json: %w", err)
	}

	return nil
}

// MergeInto merges new servers into an existing .lsp.json file.
// Preserves existing entries, updates entries with the same name.
// Creates the file if it doesn't exist.
// Returns conflicts when server names collide with different configs.
func MergeInto(path string, newServers []plugin.LSPServer) ([]Conflict, error) {
	existing, err := ReadFile(path)
	if err != nil {
		return nil, err
	}

	var conflicts []Conflict

	// Build a map of existing servers
	serverMap := make(map[string]plugin.LSPServer)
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
	result := make([]plugin.LSPServer, 0, len(serverMap))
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

// serverToJSON converts an LSPServer to the JSON representation for .lsp.json.
func serverToJSON(server plugin.LSPServer) lspJSONServer {
	js := lspJSONServer{
		Command:               server.Command,
		Args:                  server.Args,
		ExtensionToLanguage:   server.ExtensionToLanguage,
		Env:                   server.Env,
		InitializationOptions: server.InitializationOptions,
		Settings:              server.Settings,
		WorkspaceFolder:       server.WorkspaceFolder,
		StartupTimeout:        server.StartupTimeout,
		ShutdownTimeout:       server.ShutdownTimeout,
		RestartOnCrash:        server.RestartOnCrash,
		MaxRestarts:           server.MaxRestarts,
	}

	// Only include transport if not the default "stdio"
	if server.Transport != "" && server.Transport != "stdio" {
		js.Transport = server.Transport
	}

	return js
}

// ToJSON converts LSP servers to a JSON byte slice suitable for stdout output.
func ToJSON(servers []plugin.LSPServer) ([]byte, error) {
	file := make(map[string]lspJSONServer)

	for _, server := range servers {
		file[server.Name] = serverToJSON(server)
	}

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling LSP servers to JSON: %w", err)
	}

	// Add trailing newline
	data = append(data, '\n')

	return data, nil
}
