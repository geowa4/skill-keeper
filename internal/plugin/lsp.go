package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const lspServersPath = ".lsp.json"

// lspServerJSON represents the JSON structure of an LSP server in .lsp.json.
type lspServerJSON struct {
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

// ParseLSPServers reads and parses LSP servers from a repository path.
// Returns an empty slice if the file doesn't exist.
func ParseLSPServers(repoPath string) ([]LSPServer, error) {
	path := filepath.Join(repoPath, lspServersPath)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading .lsp.json: %w", err)
	}

	var file map[string]lspServerJSON
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing .lsp.json: %w", err)
	}

	repoName := filepath.Base(repoPath)
	var servers []LSPServer

	for name, serverJSON := range file {
		server := LSPServer{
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
			RepoName:              repoName,
			Source:                fmt.Sprintf("plugin:%s", repoName),
		}
		// Default transport to stdio if not specified
		if server.Transport == "" {
			server.Transport = "stdio"
		}
		servers = append(servers, server)
	}

	return servers, nil
}

// HasLSPServers checks whether a repository path contains a .lsp.json file.
func HasLSPServers(repoPath string) bool {
	path := filepath.Join(repoPath, lspServersPath)
	_, err := os.Stat(path)
	return err == nil
}

// DiscoverLSPServers walks the plugins directory and returns all LSP servers
// found across all repositories.
func DiscoverLSPServers(pluginsDir string) ([]LSPServer, error) {
	repoPaths, err := ListRepositories(pluginsDir)
	if err != nil {
		return nil, err
	}

	var allServers []LSPServer
	for _, repoPath := range repoPaths {
		servers, err := ParseLSPServers(repoPath)
		if err != nil {
			// Skip repos with parse errors but log could be added here
			continue
		}
		allServers = append(allServers, servers...)
	}

	return allServers, nil
}

// ResolveLSPServers returns all LSPServer structs for a given repository.
// This is analogous to ResolveSkills, ResolveCommands, and ResolveMCPServers.
func ResolveLSPServers(repo Repository) []LSPServer {
	servers, err := ParseLSPServers(repo.Path)
	if err != nil {
		return nil
	}
	return servers
}
