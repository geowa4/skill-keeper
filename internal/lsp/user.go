package lsp

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/geowa4/skill-keeper/internal/config"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"gopkg.in/yaml.v3"
)

const userLSPServersFilename = "lsp-servers.yaml"

// userLSPServerYAML represents the YAML structure of a user-defined LSP server.
type userLSPServerYAML struct {
	Command               string            `yaml:"command,omitempty"`
	Args                  []string          `yaml:"args,omitempty"`
	ExtensionToLanguage   map[string]string `yaml:"extensionToLanguage,omitempty"`
	Transport             string            `yaml:"transport,omitempty"`
	Env                   map[string]string `yaml:"env,omitempty"`
	InitializationOptions map[string]any    `yaml:"initializationOptions,omitempty"`
	Settings              map[string]any    `yaml:"settings,omitempty"`
	WorkspaceFolder       string            `yaml:"workspaceFolder,omitempty"`
	StartupTimeout        int               `yaml:"startupTimeout,omitempty"`
	ShutdownTimeout       int               `yaml:"shutdownTimeout,omitempty"`
	RestartOnCrash        bool              `yaml:"restartOnCrash,omitempty"`
	MaxRestarts           int               `yaml:"maxRestarts,omitempty"`
}

// userLSPServersFile represents the structure of lsp-servers.yaml.
type userLSPServersFile struct {
	LSPServers map[string]userLSPServerYAML `yaml:"lspServers"`
}

// UserLSPServersPath returns the path to the user-defined LSP servers file.
func UserLSPServersPath() string {
	return filepath.Join(config.ConfigDir(), userLSPServersFilename)
}

// LoadUserLSPServers reads and parses user-defined LSP servers from the config directory.
// Returns an empty slice if the file doesn't exist.
func LoadUserLSPServers() ([]plugin.LSPServer, error) {
	return LoadUserLSPServersFrom(UserLSPServersPath())
}

// LoadUserLSPServersFrom reads and parses user-defined LSP servers from a specific path.
// Returns an empty slice if the file doesn't exist.
func LoadUserLSPServersFrom(path string) ([]plugin.LSPServer, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading user lsp-servers.yaml: %w", err)
	}

	var file userLSPServersFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing user lsp-servers.yaml: %w", err)
	}

	var servers []plugin.LSPServer
	for name, serverYAML := range file.LSPServers {
		server := plugin.LSPServer{
			Name:                  name,
			Command:               serverYAML.Command,
			Args:                  serverYAML.Args,
			ExtensionToLanguage:   serverYAML.ExtensionToLanguage,
			Transport:             inferUserLSPTransport(serverYAML),
			Env:                   serverYAML.Env,
			InitializationOptions: serverYAML.InitializationOptions,
			Settings:              serverYAML.Settings,
			WorkspaceFolder:       serverYAML.WorkspaceFolder,
			StartupTimeout:        serverYAML.StartupTimeout,
			ShutdownTimeout:       serverYAML.ShutdownTimeout,
			RestartOnCrash:        serverYAML.RestartOnCrash,
			MaxRestarts:           serverYAML.MaxRestarts,
			Source:                "user",
		}
		servers = append(servers, server)
	}

	return servers, nil
}

// inferUserLSPTransport determines the LSP server transport from its configuration.
// If transport is explicitly set, uses that. Otherwise defaults to "stdio".
func inferUserLSPTransport(s userLSPServerYAML) string {
	if s.Transport != "" {
		return s.Transport
	}
	return "stdio"
}

// AddUserLSPServer adds or updates a single LSP server in the user config.
// Returns true if a server was replaced.
func AddUserLSPServer(server plugin.LSPServer) (replaced bool, err error) {
	return AddUserLSPServerTo(UserLSPServersPath(), server)
}

// AddUserLSPServerTo adds or updates a single LSP server at a specific path (for testing).
// Returns true if a server was replaced.
func AddUserLSPServerTo(path string, server plugin.LSPServer) (replaced bool, err error) {
	// Load existing servers
	existingServers, err := LoadUserLSPServersFrom(path)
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
	serversMap := make(map[string]userLSPServerYAML)
	for _, s := range existingServers {
		if s.Name == server.Name {
			continue // Skip the old one, we'll add the new one
		}
		serversMap[s.Name] = lspServerToYAML(s)
	}

	// Add the new/updated server
	serversMap[server.Name] = lspServerToYAML(server)

	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false, fmt.Errorf("creating config directory: %w", err)
	}

	// Marshal to YAML and write file
	file := userLSPServersFile{LSPServers: serversMap}
	data, err := yaml.Marshal(&file)
	if err != nil {
		return false, fmt.Errorf("marshaling lsp-servers.yaml: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return false, fmt.Errorf("writing lsp-servers.yaml: %w", err)
	}

	return replaced, nil
}

// lspServerToYAML converts an LSPServer to the YAML structure.
func lspServerToYAML(s plugin.LSPServer) userLSPServerYAML {
	y := userLSPServerYAML{
		Command:               s.Command,
		Args:                  s.Args,
		ExtensionToLanguage:   s.ExtensionToLanguage,
		Env:                   s.Env,
		InitializationOptions: s.InitializationOptions,
		Settings:              s.Settings,
		WorkspaceFolder:       s.WorkspaceFolder,
		StartupTimeout:        s.StartupTimeout,
		ShutdownTimeout:       s.ShutdownTimeout,
		RestartOnCrash:        s.RestartOnCrash,
		MaxRestarts:           s.MaxRestarts,
	}

	// Only include transport if not the default "stdio"
	if s.Transport != "" && s.Transport != "stdio" {
		y.Transport = s.Transport
	}

	return y
}
