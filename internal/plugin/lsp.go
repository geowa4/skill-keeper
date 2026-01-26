package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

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

// lspPluginFile represents the structure of .claude-plugin/plugin.json
// for extracting LSP server definitions.
type lspPluginFile struct {
	LSPServers map[string]lspServerJSON `json:"lspServers"`
}

// ParseLSPServers reads and parses LSP servers from a repository path.
// It checks locations per the official Claude Code plugin spec (lowest to highest precedence):
// 1. Per-plugin .lsp.json files (at plugin source directory)
// 2. Inline lspServers in .claude-plugin/plugin.json (higher precedence)
// Returns an empty slice if no servers are defined.
func ParseLSPServers(repoPath string) ([]LSPServer, error) {
	repoName := filepath.Base(repoPath)
	serverMap := make(map[string]LSPServer)

	// 1. Check .lsp.json in each plugin directory (lowest precedence, per Claude plugins spec)
	// Per spec: .lsp.json is at the plugin root level, not the repo root
	marketplace, err := ParseMarketplace(repoPath)
	if err == nil {
		for _, p := range marketplace.Plugins {
			lspPath := filepath.Join(repoPath, p.Source, ".lsp.json")
			if data, err := os.ReadFile(lspPath); err == nil {
				var servers map[string]lspServerJSON
				if json.Unmarshal(data, &servers) == nil {
					for name, serverJSON := range servers {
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
						if server.Transport == "" {
							server.Transport = "stdio"
						}
						serverMap[name] = server
					}
				}
			}
		}
	}

	// 2. Check repo-root plugin.json (higher precedence, per Claude plugins spec)
	pluginPath := filepath.Join(repoPath, ".claude-plugin", "plugin.json")
	if data, err := os.ReadFile(pluginPath); err == nil {
		var pf lspPluginFile
		if json.Unmarshal(data, &pf) == nil && pf.LSPServers != nil {
			for name, serverJSON := range pf.LSPServers {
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
				if server.Transport == "" {
					server.Transport = "stdio"
				}
				serverMap[name] = server
			}
		}
	}

	// Return nil if no servers found (preserves original behavior)
	if len(serverMap) == 0 {
		return nil, nil
	}

	var servers []LSPServer
	for _, server := range serverMap {
		servers = append(servers, server)
	}

	return servers, nil
}

// HasLSPServers checks whether a repository path contains any LSP server configuration.
// It checks per-plugin .lsp.json files and inline lspServers in plugin.json.
func HasLSPServers(repoPath string) bool {
	// Check inline lspServers in plugin.json
	pluginPath := filepath.Join(repoPath, ".claude-plugin", "plugin.json")
	if data, err := os.ReadFile(pluginPath); err == nil {
		var pf lspPluginFile
		if json.Unmarshal(data, &pf) == nil && len(pf.LSPServers) > 0 {
			return true
		}
	}

	// Check per-plugin .lsp.json files
	marketplace, err := ParseMarketplace(repoPath)
	if err == nil {
		for _, p := range marketplace.Plugins {
			lspPath := filepath.Join(repoPath, p.Source, ".lsp.json")
			if _, err := os.Stat(lspPath); err == nil {
				return true
			}
		}
	}

	return false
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
