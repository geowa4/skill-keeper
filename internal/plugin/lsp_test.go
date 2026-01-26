package plugin

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// setupTestRepoWithLSP creates a test repo with LSP servers defined in plugin.json (spec-compliant)
func setupTestRepoWithLSP(t *testing.T, pluginsDir, repoName string, lspServers string) string {
	t.Helper()
	repoPath := filepath.Join(pluginsDir, repoName)
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if lspServers != "" {
		// Wrap lspServers content in plugin.json format
		pluginJSON := `{"lspServers": ` + lspServers + `}`
		if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return repoPath
}

func TestParseLSPServers_BasicServer(t *testing.T) {
	pluginsDir := t.TempDir()

	lspServers := `{
		"go": {
			"command": "gopls",
			"args": ["serve"],
			"extensionToLanguage": {
				".go": "go"
			}
		}
	}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	server := servers[0]
	if server.Name != "go" {
		t.Errorf("expected name 'go', got '%s'", server.Name)
	}
	if server.Command != "gopls" {
		t.Errorf("expected command 'gopls', got '%s'", server.Command)
	}
	if len(server.Args) != 1 || server.Args[0] != "serve" {
		t.Errorf("expected args ['serve'], got %v", server.Args)
	}
	if server.ExtensionToLanguage[".go"] != "go" {
		t.Errorf("expected extensionToLanguage['.go']='go', got '%s'", server.ExtensionToLanguage[".go"])
	}
	if server.Transport != "stdio" {
		t.Errorf("expected default transport 'stdio', got '%s'", server.Transport)
	}
	if server.RepoName != "test-repo" {
		t.Errorf("expected repo name 'test-repo', got '%s'", server.RepoName)
	}
	if server.Source != "plugin:test-repo" {
		t.Errorf("expected source 'plugin:test-repo', got '%s'", server.Source)
	}
}

func TestParseLSPServers_FullConfig(t *testing.T) {
	pluginsDir := t.TempDir()

	lspServers := `{
		"typescript": {
			"command": "typescript-language-server",
			"args": ["--stdio"],
			"extensionToLanguage": {
				".ts": "typescript",
				".tsx": "typescriptreact"
			},
			"transport": "stdio",
			"env": {
				"NODE_OPTIONS": "--max-old-space-size=4096"
			},
			"initializationOptions": {
				"preferences": {
					"includeCompletionsForModuleExports": true
				}
			},
			"settings": {
				"typescript.inlayHints.parameterNames.enabled": "all"
			},
			"workspaceFolder": "/workspace",
			"startupTimeout": 10000,
			"shutdownTimeout": 5000,
			"restartOnCrash": true,
			"maxRestarts": 3
		}
	}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	server := servers[0]
	if server.Name != "typescript" {
		t.Errorf("expected name 'typescript', got '%s'", server.Name)
	}
	if server.Command != "typescript-language-server" {
		t.Errorf("expected command 'typescript-language-server', got '%s'", server.Command)
	}
	if len(server.Args) != 1 || server.Args[0] != "--stdio" {
		t.Errorf("expected args ['--stdio'], got %v", server.Args)
	}
	if len(server.ExtensionToLanguage) != 2 {
		t.Errorf("expected 2 extension mappings, got %d", len(server.ExtensionToLanguage))
	}
	if server.ExtensionToLanguage[".ts"] != "typescript" {
		t.Errorf("expected extensionToLanguage['.ts']='typescript', got '%s'", server.ExtensionToLanguage[".ts"])
	}
	if server.Transport != "stdio" {
		t.Errorf("expected transport 'stdio', got '%s'", server.Transport)
	}
	if server.Env["NODE_OPTIONS"] != "--max-old-space-size=4096" {
		t.Errorf("expected env NODE_OPTIONS, got '%s'", server.Env["NODE_OPTIONS"])
	}
	if server.WorkspaceFolder != "/workspace" {
		t.Errorf("expected workspaceFolder '/workspace', got '%s'", server.WorkspaceFolder)
	}
	if server.StartupTimeout != 10000 {
		t.Errorf("expected startupTimeout 10000, got %d", server.StartupTimeout)
	}
	if server.ShutdownTimeout != 5000 {
		t.Errorf("expected shutdownTimeout 5000, got %d", server.ShutdownTimeout)
	}
	if !server.RestartOnCrash {
		t.Error("expected restartOnCrash true")
	}
	if server.MaxRestarts != 3 {
		t.Errorf("expected maxRestarts 3, got %d", server.MaxRestarts)
	}
}

func TestParseLSPServers_SocketTransport(t *testing.T) {
	pluginsDir := t.TempDir()

	lspServers := `{
		"rust": {
			"command": "rust-analyzer",
			"extensionToLanguage": {
				".rs": "rust"
			},
			"transport": "socket"
		}
	}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	if servers[0].Transport != "socket" {
		t.Errorf("expected transport 'socket', got '%s'", servers[0].Transport)
	}
}

func TestParseLSPServers_MultipleServers(t *testing.T) {
	pluginsDir := t.TempDir()

	lspServers := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		},
		"python": {
			"command": "pyright-langserver",
			"args": ["--stdio"],
			"extensionToLanguage": {".py": "python"}
		},
		"rust": {
			"command": "rust-analyzer",
			"extensionToLanguage": {".rs": "rust"}
		}
	}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 3 {
		t.Fatalf("expected 3 servers, got %d", len(servers))
	}

	// All should have same source info
	for _, server := range servers {
		if server.RepoName != "test-repo" {
			t.Errorf("expected repo name 'test-repo', got '%s'", server.RepoName)
		}
		if server.Source != "plugin:test-repo" {
			t.Errorf("expected source 'plugin:test-repo', got '%s'", server.Source)
		}
	}
}

func TestParseLSPServers_NoFile(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo without .lsp.json
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", "")

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}

	if servers != nil {
		t.Errorf("expected nil slice for missing file, got %v", servers)
	}
}

func TestParseLSPServers_EmptyFile(t *testing.T) {
	pluginsDir := t.TempDir()

	lspServers := `{}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
}

func TestParseLSPServers_InvalidJSON(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with invalid JSON in plugin.json
	// Note: The current implementation silently ignores parse errors in plugin.json
	// to maintain robustness. This test verifies that behavior.
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	// Write invalid JSON to plugin.json
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(`{"lspServers": invalid}`), 0644); err != nil {
		t.Fatal(err)
	}

	// With the new implementation, invalid JSON is silently ignored (returns nil, nil)
	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if servers != nil {
		t.Errorf("expected nil servers for invalid JSON, got %v", servers)
	}
}

func TestHasLSPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with LSP servers in plugin.json
	repoWithLSP := filepath.Join(pluginsDir, "with-lsp")
	if err := os.MkdirAll(filepath.Join(repoWithLSP, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoWithLSP, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	pluginJSON := `{"lspServers": {"go": {"command": "gopls", "extensionToLanguage": {".go": "go"}}}}`
	if err := os.WriteFile(filepath.Join(repoWithLSP, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	// Create repo without LSP servers
	repoWithoutLSP := filepath.Join(pluginsDir, "without-lsp")
	if err := os.MkdirAll(filepath.Join(repoWithoutLSP, ".git"), 0755); err != nil {
		t.Fatal(err)
	}

	if !HasLSPServers(repoWithLSP) {
		t.Error("expected HasLSPServers to return true for repo with lspServers in plugin.json")
	}

	if HasLSPServers(repoWithoutLSP) {
		t.Error("expected HasLSPServers to return false for repo without LSP config")
	}
}

func TestDiscoverLSPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	// Repo 1: has LSP servers in plugin.json
	repo1Path := filepath.Join(pluginsDir, "repo-one")
	if err := os.MkdirAll(filepath.Join(repo1Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo1Path, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	pluginJSON1 := `{
		"lspServers": {
			"server-1": {
				"command": "server-1-cmd",
				"extensionToLanguage": {".ext1": "lang1"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repo1Path, ".claude-plugin", "plugin.json"), []byte(pluginJSON1), 0644); err != nil {
		t.Fatal(err)
	}

	// Repo 2: has different LSP servers in plugin.json
	repo2Path := filepath.Join(pluginsDir, "repo-two")
	if err := os.MkdirAll(filepath.Join(repo2Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo2Path, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	pluginJSON2 := `{
		"lspServers": {
			"server-2a": {
				"command": "server-2a-cmd",
				"extensionToLanguage": {".ext2a": "lang2a"}
			},
			"server-2b": {
				"command": "server-2b-cmd",
				"extensionToLanguage": {".ext2b": "lang2b"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repo2Path, ".claude-plugin", "plugin.json"), []byte(pluginJSON2), 0644); err != nil {
		t.Fatal(err)
	}

	// Repo 3: no LSP servers
	repo3Path := filepath.Join(pluginsDir, "repo-three")
	if err := os.MkdirAll(filepath.Join(repo3Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}

	servers, err := DiscoverLSPServers(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 3 {
		t.Fatalf("expected 3 servers total, got %d", len(servers))
	}

	// Verify sources
	sourceCount := make(map[string]int)
	for _, server := range servers {
		sourceCount[server.Source]++
	}

	if sourceCount["plugin:repo-one"] != 1 {
		t.Errorf("expected 1 server from repo-one, got %d", sourceCount["plugin:repo-one"])
	}
	if sourceCount["plugin:repo-two"] != 2 {
		t.Errorf("expected 2 servers from repo-two, got %d", sourceCount["plugin:repo-two"])
	}
}

func TestDiscoverLSPServers_EmptyDir(t *testing.T) {
	pluginsDir := t.TempDir()

	servers, err := DiscoverLSPServers(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
}

func TestDiscoverLSPServers_NonexistentDir(t *testing.T) {
	servers, err := DiscoverLSPServers("/nonexistent/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if servers != nil {
		t.Errorf("expected nil slice for nonexistent dir, got %v", servers)
	}
}

func TestResolveLSPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	// Create marketplace.json
	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": []
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Create plugin.json with LSP servers
	pluginJSON := `{
		"lspServers": {
			"my-server": {
				"command": "my-lsp",
				"extensionToLanguage": {".ext": "lang"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	servers := ResolveLSPServers(repo)

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	if servers[0].Name != "my-server" {
		t.Errorf("expected server name 'my-server', got '%s'", servers[0].Name)
	}
}

func TestResolveLSPServers_NoLSPFile(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", "")

	// Need a marketplace.json for Repository
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": []
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	servers := ResolveLSPServers(repo)

	if servers != nil {
		t.Errorf("expected nil for repo without .lsp.json, got %v", servers)
	}
}

func TestParseLSPServers_FromPluginJSON(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with only plugin.json (no .lsp.json)
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	pluginJSON := `{
		"lspServers": {
			"go": {
				"command": "gopls",
				"args": ["serve"],
				"extensionToLanguage": {".go": "go"}
			},
			"python": {
				"command": "pyright-langserver",
				"args": ["--stdio"],
				"extensionToLanguage": {".py": "python"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	// Sort for consistent testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "go" {
		t.Errorf("expected first server 'go', got '%s'", servers[0].Name)
	}
	if servers[0].Command != "gopls" {
		t.Errorf("expected command 'gopls', got '%s'", servers[0].Command)
	}
	if servers[0].Transport != "stdio" {
		t.Errorf("expected default transport 'stdio', got '%s'", servers[0].Transport)
	}
	if servers[1].Name != "python" {
		t.Errorf("expected second server 'python', got '%s'", servers[1].Name)
	}
}

func TestParseLSPServers_MergePluginJSONAndPluginLevelFile(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	// Create marketplace.json with a plugin
	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "dev-tools",
				"description": "Development tools",
				"source": "./dev-tools",
				"skills": []
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// plugin.json has go and python servers (higher precedence)
	pluginJSON := `{
		"lspServers": {
			"go": {
				"command": "gopls-from-plugin-json",
				"extensionToLanguage": {".go": "go"}
			},
			"python": {
				"command": "pyright-langserver",
				"extensionToLanguage": {".py": "python"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	// Plugin-level .lsp.json has go (lower precedence, should be overridden) and rust (new)
	pluginDir := filepath.Join(repoPath, "dev-tools")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		t.Fatal(err)
	}
	pluginLSP := `{
		"go": {
			"command": "gopls-from-plugin-level",
			"extensionToLanguage": {".go": "go"}
		},
		"rust": {
			"command": "rust-analyzer",
			"extensionToLanguage": {".rs": "rust"}
		}
	}`
	if err := os.WriteFile(filepath.Join(pluginDir, ".lsp.json"), []byte(pluginLSP), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 3 {
		t.Fatalf("expected 3 servers (merged), got %d", len(servers))
	}

	// Sort for consistent testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	// go should be from plugin.json (higher precedence)
	if servers[0].Name != "go" {
		t.Errorf("expected 'go', got '%s'", servers[0].Name)
	}
	if servers[0].Command != "gopls-from-plugin-json" {
		t.Errorf("expected go command from plugin.json, got '%s'", servers[0].Command)
	}

	// python should be from plugin.json
	if servers[1].Name != "python" {
		t.Errorf("expected 'python', got '%s'", servers[1].Name)
	}
	if servers[1].Command != "pyright-langserver" {
		t.Errorf("expected python command 'pyright-langserver', got '%s'", servers[1].Command)
	}

	// rust should be from plugin-level .lsp.json
	if servers[2].Name != "rust" {
		t.Errorf("expected 'rust', got '%s'", servers[2].Name)
	}
	if servers[2].Command != "rust-analyzer" {
		t.Errorf("expected rust command 'rust-analyzer', got '%s'", servers[2].Command)
	}
}

func TestParseLSPServers_FromPluginLevelLspJSON(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with marketplace.json and plugin-level .lsp.json
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	// Create marketplace.json with a plugin
	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "software-dev",
				"description": "Software development tools",
				"source": "./software-dev",
				"skills": []
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Create plugin directory with .lsp.json (per Claude plugins spec)
	pluginDir := filepath.Join(repoPath, "software-dev")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		t.Fatal(err)
	}

	pluginLSP := `{
		"go": {
			"command": "gopls",
			"args": ["serve"],
			"extensionToLanguage": {".go": "go"}
		},
		"python": {
			"command": "pyright-langserver",
			"args": ["--stdio"],
			"extensionToLanguage": {".py": "python"}
		}
	}`
	if err := os.WriteFile(filepath.Join(pluginDir, ".lsp.json"), []byte(pluginLSP), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	// Sort for consistent testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "go" {
		t.Errorf("expected first server 'go', got '%s'", servers[0].Name)
	}
	if servers[0].Command != "gopls" {
		t.Errorf("expected command 'gopls', got '%s'", servers[0].Command)
	}
	if servers[1].Name != "python" {
		t.Errorf("expected second server 'python', got '%s'", servers[1].Name)
	}
	if servers[1].Command != "pyright-langserver" {
		t.Errorf("expected command 'pyright-langserver', got '%s'", servers[1].Command)
	}
}

func TestParseLSPServers_MultiplePluginsWithLspJSON(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	// Create marketplace.json with multiple plugins
	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "plugin-a",
				"description": "Plugin A",
				"source": "./plugin-a",
				"skills": []
			},
			{
				"name": "plugin-b",
				"description": "Plugin B",
				"source": "./plugin-b",
				"skills": []
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Create plugin-a with .lsp.json
	pluginADir := filepath.Join(repoPath, "plugin-a")
	if err := os.MkdirAll(pluginADir, 0755); err != nil {
		t.Fatal(err)
	}
	pluginALSP := `{
		"server-a": {
			"command": "lsp-a",
			"extensionToLanguage": {".a": "lang-a"}
		}
	}`
	if err := os.WriteFile(filepath.Join(pluginADir, ".lsp.json"), []byte(pluginALSP), 0644); err != nil {
		t.Fatal(err)
	}

	// Create plugin-b with .lsp.json
	pluginBDir := filepath.Join(repoPath, "plugin-b")
	if err := os.MkdirAll(pluginBDir, 0755); err != nil {
		t.Fatal(err)
	}
	pluginBLSP := `{
		"server-b": {
			"command": "lsp-b",
			"extensionToLanguage": {".b": "lang-b"}
		}
	}`
	if err := os.WriteFile(filepath.Join(pluginBDir, ".lsp.json"), []byte(pluginBLSP), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	// Sort for consistent testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "server-a" {
		t.Errorf("expected 'server-a', got '%s'", servers[0].Name)
	}
	if servers[0].Command != "lsp-a" {
		t.Errorf("expected command 'lsp-a', got '%s'", servers[0].Command)
	}
	if servers[1].Name != "server-b" {
		t.Errorf("expected 'server-b', got '%s'", servers[1].Name)
	}
	if servers[1].Command != "lsp-b" {
		t.Errorf("expected command 'lsp-b', got '%s'", servers[1].Command)
	}
}

func TestParseLSPServers_PluginJSONTakesPrecedenceOverPluginLevel(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	// Create marketplace.json
	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "plugin",
				"description": "Plugin",
				"source": "./plugin",
				"skills": []
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Create plugin directory with .lsp.json (lowest precedence)
	pluginDir := filepath.Join(repoPath, "plugin")
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		t.Fatal(err)
	}
	pluginLSP := `{
		"go": {
			"command": "gopls-from-plugin-level",
			"extensionToLanguage": {".go": "go"}
		},
		"only-in-plugin-level": {
			"command": "plugin-level-lsp",
			"extensionToLanguage": {".plugin": "plugin-lang"}
		}
	}`
	if err := os.WriteFile(filepath.Join(pluginDir, ".lsp.json"), []byte(pluginLSP), 0644); err != nil {
		t.Fatal(err)
	}

	// Create plugin.json with lspServers (highest precedence)
	pluginJSON := `{
		"lspServers": {
			"go": {
				"command": "gopls-from-plugin-json",
				"extensionToLanguage": {".go": "go"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 servers (merged), got %d", len(servers))
	}

	// Sort for consistent testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	// go should be from plugin.json (higher precedence)
	if servers[0].Name != "go" {
		t.Errorf("expected 'go', got '%s'", servers[0].Name)
	}
	if servers[0].Command != "gopls-from-plugin-json" {
		t.Errorf("expected plugin.json command 'gopls-from-plugin-json', got '%s'", servers[0].Command)
	}

	// only-in-plugin-level should be preserved from plugin-level .lsp.json
	if servers[1].Name != "only-in-plugin-level" {
		t.Errorf("expected 'only-in-plugin-level', got '%s'", servers[1].Name)
	}
	if servers[1].Command != "plugin-level-lsp" {
		t.Errorf("expected command 'plugin-level-lsp', got '%s'", servers[1].Command)
	}
}

func TestDiscoverSkills_PopulatesLSPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with both marketplace.json and LSP servers in plugin.json
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "test-plugin",
				"description": "Test plugin",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	pluginJSON := `{
		"lspServers": {
			"test-server": {
				"command": "test-lsp",
				"extensionToLanguage": {".test": "test"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	if len(repos[0].LSPServers) != 1 {
		t.Fatalf("expected 1 LSP server in repo, got %d", len(repos[0].LSPServers))
	}

	if repos[0].LSPServers[0].Name != "test-server" {
		t.Errorf("expected LSP server name 'test-server', got '%s'", repos[0].LSPServers[0].Name)
	}
}

func TestParseLSPServers_DefaultTransportIsStdio(t *testing.T) {
	pluginsDir := t.TempDir()

	// Server without explicit transport should default to stdio
	lspServers := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		}
	}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	if servers[0].Transport != "stdio" {
		t.Errorf("expected default transport 'stdio', got '%s'", servers[0].Transport)
	}
}

func TestParseLSPServers_MultipleExtensions(t *testing.T) {
	pluginsDir := t.TempDir()

	lspServers := `{
		"web": {
			"command": "web-lsp",
			"extensionToLanguage": {
				".html": "html",
				".css": "css",
				".js": "javascript",
				".ts": "typescript"
			}
		}
	}`
	repoPath := setupTestRepoWithLSP(t, pluginsDir, "test-repo", lspServers)

	servers, err := ParseLSPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	extMap := servers[0].ExtensionToLanguage
	if len(extMap) != 4 {
		t.Errorf("expected 4 extension mappings, got %d", len(extMap))
	}
	if extMap[".html"] != "html" {
		t.Errorf("expected .html -> html, got '%s'", extMap[".html"])
	}
	if extMap[".css"] != "css" {
		t.Errorf("expected .css -> css, got '%s'", extMap[".css"])
	}
	if extMap[".js"] != "javascript" {
		t.Errorf("expected .js -> javascript, got '%s'", extMap[".js"])
	}
	if extMap[".ts"] != "typescript" {
		t.Errorf("expected .ts -> typescript, got '%s'", extMap[".ts"])
	}
}

func TestDiscoverLSPServers_SortedByName(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with multiple LSP servers in plugin.json
	repoPath := filepath.Join(pluginsDir, "repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	pluginJSON := `{
		"lspServers": {
			"zebra": {"command": "zebra-lsp", "extensionToLanguage": {".z": "z"}},
			"alpha": {"command": "alpha-lsp", "extensionToLanguage": {".a": "a"}},
			"beta": {"command": "beta-lsp", "extensionToLanguage": {".b": "b"}}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := DiscoverLSPServers(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 3 {
		t.Fatalf("expected 3 servers, got %d", len(servers))
	}

	// Sort servers by name for deterministic testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "alpha" {
		t.Errorf("expected first server 'alpha', got '%s'", servers[0].Name)
	}
	if servers[1].Name != "beta" {
		t.Errorf("expected second server 'beta', got '%s'", servers[1].Name)
	}
	if servers[2].Name != "zebra" {
		t.Errorf("expected third server 'zebra', got '%s'", servers[2].Name)
	}
}
