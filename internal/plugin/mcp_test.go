package plugin

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func setupTestRepoWithMCP(t *testing.T, pluginsDir, repoName string, mcpServers string) string {
	t.Helper()
	repoPath := filepath.Join(pluginsDir, repoName)
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if mcpServers != "" {
		if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "mcp-servers.json"), []byte(mcpServers), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return repoPath
}

func TestParseMCPServers_HTTPServer(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{
		"mcpServers": {
			"my-api": {
				"type": "http",
				"url": "https://api.example.com/mcp",
				"headers": {
					"Authorization": "Bearer token123"
				}
			}
		}
	}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	servers, err := ParseMCPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	server := servers[0]
	if server.Name != "my-api" {
		t.Errorf("expected name 'my-api', got '%s'", server.Name)
	}
	if server.Type != MCPServerTypeHTTP {
		t.Errorf("expected type 'http', got '%s'", server.Type)
	}
	if server.URL != "https://api.example.com/mcp" {
		t.Errorf("expected URL 'https://api.example.com/mcp', got '%s'", server.URL)
	}
	if server.Headers["Authorization"] != "Bearer token123" {
		t.Errorf("expected Authorization header 'Bearer token123', got '%s'", server.Headers["Authorization"])
	}
	if server.RepoName != "test-repo" {
		t.Errorf("expected repo name 'test-repo', got '%s'", server.RepoName)
	}
	if server.Source != "plugin:test-repo" {
		t.Errorf("expected source 'plugin:test-repo', got '%s'", server.Source)
	}
}

func TestParseMCPServers_StdioServer(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{
		"mcpServers": {
			"local-tool": {
				"type": "stdio",
				"command": "python",
				"args": ["-m", "my_mcp_server"],
				"env": {
					"DEBUG": "true"
				}
			}
		}
	}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	servers, err := ParseMCPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	server := servers[0]
	if server.Name != "local-tool" {
		t.Errorf("expected name 'local-tool', got '%s'", server.Name)
	}
	if server.Type != MCPServerTypeStdio {
		t.Errorf("expected type 'stdio', got '%s'", server.Type)
	}
	if server.Command != "python" {
		t.Errorf("expected command 'python', got '%s'", server.Command)
	}
	if len(server.Args) != 2 || server.Args[0] != "-m" || server.Args[1] != "my_mcp_server" {
		t.Errorf("expected args ['-m', 'my_mcp_server'], got %v", server.Args)
	}
	if server.Env["DEBUG"] != "true" {
		t.Errorf("expected env DEBUG='true', got '%s'", server.Env["DEBUG"])
	}
}

func TestParseMCPServers_SSEServer(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{
		"mcpServers": {
			"stream-api": {
				"type": "sse",
				"url": "https://stream.example.com/events",
				"headers": {
					"X-Api-Key": "secret"
				}
			}
		}
	}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	servers, err := ParseMCPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	server := servers[0]
	if server.Type != MCPServerTypeSSE {
		t.Errorf("expected type 'sse', got '%s'", server.Type)
	}
	if server.URL != "https://stream.example.com/events" {
		t.Errorf("expected URL 'https://stream.example.com/events', got '%s'", server.URL)
	}
}

func TestParseMCPServers_InferType(t *testing.T) {
	pluginsDir := t.TempDir()

	// No explicit type, should infer from fields
	mcpServers := `{
		"mcpServers": {
			"inferred-http": {
				"url": "https://api.example.com/mcp"
			},
			"inferred-stdio": {
				"command": "node",
				"args": ["server.js"]
			}
		}
	}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	servers, err := ParseMCPServers(repoPath)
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

	if servers[0].Name != "inferred-http" {
		t.Errorf("expected first server 'inferred-http', got '%s'", servers[0].Name)
	}
	if servers[0].Type != MCPServerTypeHTTP {
		t.Errorf("expected inferred type 'http', got '%s'", servers[0].Type)
	}

	if servers[1].Name != "inferred-stdio" {
		t.Errorf("expected second server 'inferred-stdio', got '%s'", servers[1].Name)
	}
	if servers[1].Type != MCPServerTypeStdio {
		t.Errorf("expected inferred type 'stdio', got '%s'", servers[1].Type)
	}
}

func TestParseMCPServers_MultipleServers(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://a.example.com/mcp"
			},
			"server-b": {
				"type": "stdio",
				"command": "python",
				"args": ["server_b.py"]
			},
			"server-c": {
				"type": "sse",
				"url": "https://c.example.com/events"
			}
		}
	}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	servers, err := ParseMCPServers(repoPath)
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

func TestParseMCPServers_NoFile(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo without mcp-servers.json
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", "")

	servers, err := ParseMCPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}

	if servers != nil {
		t.Errorf("expected nil slice for missing file, got %v", servers)
	}
}

func TestParseMCPServers_EmptyFile(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{"mcpServers": {}}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	servers, err := ParseMCPServers(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
}

func TestParseMCPServers_InvalidJSON(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{"mcpServers": invalid}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	_, err := ParseMCPServers(repoPath)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestHasMCPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	repoWithMCP := setupTestRepoWithMCP(t, pluginsDir, "with-mcp", `{"mcpServers": {}}`)
	repoWithoutMCP := setupTestRepoWithMCP(t, pluginsDir, "without-mcp", "")

	if !HasMCPServers(repoWithMCP) {
		t.Error("expected HasMCPServers to return true for repo with mcp-servers.json")
	}

	if HasMCPServers(repoWithoutMCP) {
		t.Error("expected HasMCPServers to return false for repo without mcp-servers.json")
	}
}

func TestDiscoverMCPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	// Repo 1: has MCP servers
	repo1Path := filepath.Join(pluginsDir, "repo-one")
	if err := os.MkdirAll(filepath.Join(repo1Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo1Path, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	mcpServers1 := `{
		"mcpServers": {
			"server-1": {
				"type": "http",
				"url": "https://one.example.com/mcp"
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repo1Path, ".claude-plugin", "mcp-servers.json"), []byte(mcpServers1), 0644); err != nil {
		t.Fatal(err)
	}

	// Repo 2: has different MCP servers
	repo2Path := filepath.Join(pluginsDir, "repo-two")
	if err := os.MkdirAll(filepath.Join(repo2Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo2Path, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	mcpServers2 := `{
		"mcpServers": {
			"server-2a": {
				"type": "stdio",
				"command": "python",
				"args": ["server.py"]
			},
			"server-2b": {
				"type": "sse",
				"url": "https://two.example.com/events"
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repo2Path, ".claude-plugin", "mcp-servers.json"), []byte(mcpServers2), 0644); err != nil {
		t.Fatal(err)
	}

	// Repo 3: no MCP servers
	repo3Path := filepath.Join(pluginsDir, "repo-three")
	if err := os.MkdirAll(filepath.Join(repo3Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}

	servers, err := DiscoverMCPServers(pluginsDir)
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

func TestDiscoverMCPServers_EmptyDir(t *testing.T) {
	pluginsDir := t.TempDir()

	servers, err := DiscoverMCPServers(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
}

func TestDiscoverMCPServers_NonexistentDir(t *testing.T) {
	servers, err := DiscoverMCPServers("/nonexistent/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if servers != nil {
		t.Errorf("expected nil slice for nonexistent dir, got %v", servers)
	}
}

func TestResolveMCPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	mcpServers := `{
		"mcpServers": {
			"my-server": {
				"type": "http",
				"url": "https://example.com/mcp"
			}
		}
	}`
	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", mcpServers)

	// Need a marketplace.json for Repository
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

	servers := ResolveMCPServers(repo)

	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	if servers[0].Name != "my-server" {
		t.Errorf("expected server name 'my-server', got '%s'", servers[0].Name)
	}
}

func TestResolveMCPServers_NoMCPFile(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := setupTestRepoWithMCP(t, pluginsDir, "test-repo", "")

	// Need a marketplace.json for Repository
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

	servers := ResolveMCPServers(repo)

	if servers != nil {
		t.Errorf("expected nil for repo without mcp-servers.json, got %v", servers)
	}
}

func TestDiscoverSkills_PopulatesMCPServers(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create repo with both marketplace.json and mcp-servers.json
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

	mcpServers := `{
		"mcpServers": {
			"test-server": {
				"type": "http",
				"url": "https://example.com/mcp"
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "mcp-servers.json"), []byte(mcpServers), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	if len(repos[0].MCPServers) != 1 {
		t.Fatalf("expected 1 MCP server in repo, got %d", len(repos[0].MCPServers))
	}

	if repos[0].MCPServers[0].Name != "test-server" {
		t.Errorf("expected MCP server name 'test-server', got '%s'", repos[0].MCPServers[0].Name)
	}
}
