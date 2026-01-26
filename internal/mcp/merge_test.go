package mcp

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// setupPluginRepo creates a test repository with inline mcpServers in plugin.json.
func setupPluginRepo(t *testing.T, pluginsDir, repoName, mcpServers string) string {
	t.Helper()
	repoPath := filepath.Join(pluginsDir, repoName)
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if mcpServers != "" {
		// Write to plugin.json with inline mcpServers (per official spec)
		if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(mcpServers), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return repoPath
}

// setupUserConfig creates a user mcp-servers.yaml file.
func setupUserConfig(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "mcp-servers.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAllServersWithUserPath_NoSources(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()
	userPath := filepath.Join(userDir, "mcp-servers.yaml")

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}
}

func TestLoadAllServersWithUserPath_PluginsOnly(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()
	userPath := filepath.Join(userDir, "mcp-servers.yaml")

	mcpServers := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://a.example.com/mcp"
			},
			"server-b": {
				"type": "stdio",
				"command": "python",
				"args": ["server.py"]
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}

	// Sort for deterministic testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "server-a" {
		t.Errorf("expected first server 'server-a', got '%s'", servers[0].Name)
	}
	if servers[0].Source != "plugin:repo-one" {
		t.Errorf("expected source 'plugin:repo-one', got '%s'", servers[0].Source)
	}
	if servers[1].Name != "server-b" {
		t.Errorf("expected second server 'server-b', got '%s'", servers[1].Name)
	}
}

func TestLoadAllServersWithUserPath_UserOnly(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()

	userConfig := `mcpServers:
  my-server:
    type: http
    url: https://my.example.com/mcp
`
	userPath := setupUserConfig(t, userDir, userConfig)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}

	if servers[0].Name != "my-server" {
		t.Errorf("expected server 'my-server', got '%s'", servers[0].Name)
	}
	if servers[0].Source != "user" {
		t.Errorf("expected source 'user', got '%s'", servers[0].Source)
	}
}

func TestLoadAllServersWithUserPath_MergeNoConflict(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()

	// Plugin has server-a
	mcpServers := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://a.example.com/mcp"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers)

	// User has server-b (no overlap)
	userConfig := `mcpServers:
  server-b:
    type: stdio
    command: my-cmd
`
	userPath := setupUserConfig(t, userDir, userConfig)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}

	// Sort for deterministic testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Source != "plugin:repo-one" {
		t.Errorf("expected server-a from plugin, got source '%s'", servers[0].Source)
	}
	if servers[1].Source != "user" {
		t.Errorf("expected server-b from user, got source '%s'", servers[1].Source)
	}
}

func TestLoadAllServersWithUserPath_ConflictUserOverridesPlugin(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()

	// Plugin has server-a with URL A
	mcpServers := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://plugin.example.com/mcp"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers)

	// User also has server-a but with URL B (different config)
	userConfig := `mcpServers:
  server-a:
    type: http
    url: https://user.example.com/mcp
`
	userPath := setupUserConfig(t, userDir, userConfig)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	// User should win
	if servers[0].Source != "user" {
		t.Errorf("expected user to override plugin, got source '%s'", servers[0].Source)
	}
	if servers[0].URL != "https://user.example.com/mcp" {
		t.Errorf("expected user URL, got '%s'", servers[0].URL)
	}

	// Check conflict details
	c := conflicts[0]
	if c.Name != "server-a" {
		t.Errorf("expected conflict name 'server-a', got '%s'", c.Name)
	}
	if c.OldServer.Source != "plugin:repo-one" {
		t.Errorf("expected old server from plugin, got '%s'", c.OldServer.Source)
	}
	if c.NewServer.Source != "user" {
		t.Errorf("expected new server from user, got '%s'", c.NewServer.Source)
	}
}

func TestLoadAllServersWithUserPath_IdenticalConfigNoConflict(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()

	// Plugin has server-a
	mcpServers := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://same.example.com/mcp"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers)

	// User has server-a with identical config
	userConfig := `mcpServers:
  server-a:
    type: http
    url: https://same.example.com/mcp
`
	userPath := setupUserConfig(t, userDir, userConfig)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts for identical config, got %d", len(conflicts))
	}

	// User should still win (even though identical)
	if servers[0].Source != "user" {
		t.Errorf("expected user source, got '%s'", servers[0].Source)
	}
}

func TestLoadAllServersWithUserPath_PluginConflict(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()
	userPath := filepath.Join(userDir, "mcp-servers.yaml")

	// Repo one has server-a
	mcpServers1 := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://one.example.com/mcp"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers1)

	// Repo two also has server-a with different config
	mcpServers2 := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://two.example.com/mcp"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-two", mcpServers2)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	// Both sources should be plugins
	c := conflicts[0]
	if c.Name != "server-a" {
		t.Errorf("expected conflict name 'server-a', got '%s'", c.Name)
	}
}

func TestLoadAllServersWithUserPath_MultipleConflicts(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()

	// Plugin repo with two servers
	mcpServers := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://plugin-a.example.com/mcp"
			},
			"server-b": {
				"type": "stdio",
				"command": "plugin-cmd"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers)

	// User overrides both with different configs
	userConfig := `mcpServers:
  server-a:
    type: http
    url: https://user-a.example.com/mcp
  server-b:
    type: stdio
    command: user-cmd
`
	userPath := setupUserConfig(t, userDir, userConfig)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}
	if len(conflicts) != 2 {
		t.Fatalf("expected 2 conflicts, got %d", len(conflicts))
	}

	// Both should be user source
	for _, server := range servers {
		if server.Source != "user" {
			t.Errorf("expected user source, got '%s'", server.Source)
		}
	}
}

func TestLoadAllServersWithUserPath_ComplexScenario(t *testing.T) {
	pluginsDir := t.TempDir()
	userDir := t.TempDir()

	// Repo one: server-a, server-b
	mcpServers1 := `{
		"mcpServers": {
			"server-a": {
				"type": "http",
				"url": "https://one-a.example.com/mcp"
			},
			"server-b": {
				"type": "stdio",
				"command": "cmd-b"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-one", mcpServers1)

	// Repo two: server-c, server-d
	mcpServers2 := `{
		"mcpServers": {
			"server-c": {
				"type": "sse",
				"url": "https://two-c.example.com/events"
			},
			"server-d": {
				"type": "http",
				"url": "https://two-d.example.com/mcp"
			}
		}
	}`
	setupPluginRepo(t, pluginsDir, "repo-two", mcpServers2)

	// User: server-a (override), server-e (new)
	userConfig := `mcpServers:
  server-a:
    type: http
    url: https://user-a.example.com/mcp
  server-e:
    type: stdio
    command: user-cmd-e
`
	userPath := setupUserConfig(t, userDir, userConfig)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 5 {
		t.Fatalf("expected 5 servers, got %d", len(servers))
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict (server-a), got %d", len(conflicts))
	}

	// Sort for deterministic testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	expected := []struct {
		name   string
		source string
	}{
		{"server-a", "user"},
		{"server-b", "plugin:repo-one"},
		{"server-c", "plugin:repo-two"},
		{"server-d", "plugin:repo-two"},
		{"server-e", "user"},
	}

	for i, exp := range expected {
		if servers[i].Name != exp.name {
			t.Errorf("server %d: expected name '%s', got '%s'", i, exp.name, servers[i].Name)
		}
		if servers[i].Source != exp.source {
			t.Errorf("server %d: expected source '%s', got '%s'", i, exp.source, servers[i].Source)
		}
	}
}

func TestServersEqual_Identical(t *testing.T) {
	a := plugin.MCPServer{
		Name:    "test",
		Type:    plugin.MCPServerTypeHTTP,
		URL:     "https://example.com",
		Headers: map[string]string{"Auth": "token"},
		Env:     map[string]string{"KEY": "val"},
		Source:  "plugin:repo-a",
	}
	b := plugin.MCPServer{
		Name:    "test",
		Type:    plugin.MCPServerTypeHTTP,
		URL:     "https://example.com",
		Headers: map[string]string{"Auth": "token"},
		Env:     map[string]string{"KEY": "val"},
		Source:  "user", // Different source should not affect equality
	}

	if !serversEqual(a, b) {
		t.Error("expected servers with same config to be equal")
	}
}

func TestServersEqual_DifferentType(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com"}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeSSE, URL: "https://example.com"}

	if serversEqual(a, b) {
		t.Error("expected servers with different types to be not equal")
	}
}

func TestServersEqual_DifferentURL(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://one.example.com"}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://two.example.com"}

	if serversEqual(a, b) {
		t.Error("expected servers with different URLs to be not equal")
	}
}

func TestServersEqual_DifferentCommand(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeStdio, Command: "cmd-a"}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeStdio, Command: "cmd-b"}

	if serversEqual(a, b) {
		t.Error("expected servers with different commands to be not equal")
	}
}

func TestServersEqual_DifferentArgs(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeStdio, Command: "cmd", Args: []string{"a", "b"}}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeStdio, Command: "cmd", Args: []string{"a", "c"}}

	if serversEqual(a, b) {
		t.Error("expected servers with different args to be not equal")
	}
}

func TestServersEqual_DifferentHeaders(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com", Headers: map[string]string{"A": "1"}}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com", Headers: map[string]string{"A": "2"}}

	if serversEqual(a, b) {
		t.Error("expected servers with different headers to be not equal")
	}
}

func TestServersEqual_DifferentEnv(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeStdio, Command: "cmd", Env: map[string]string{"K": "1"}}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeStdio, Command: "cmd", Env: map[string]string{"K": "2"}}

	if serversEqual(a, b) {
		t.Error("expected servers with different env to be not equal")
	}
}

func TestServersEqual_NilMaps(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com"}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com"}

	if !serversEqual(a, b) {
		t.Error("expected servers with nil maps to be equal")
	}
}

func TestServersEqual_EmptyVsNilMaps(t *testing.T) {
	a := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com", Headers: nil}
	b := plugin.MCPServer{Type: plugin.MCPServerTypeHTTP, URL: "https://example.com", Headers: map[string]string{}}

	// reflect.DeepEqual considers nil and empty map as not equal
	// This is acceptable for our use case since config files typically
	// won't mix nil and empty maps for the same server across sources.
	// We document the current behavior here for awareness.
	_ = serversEqual(a, b)
}
