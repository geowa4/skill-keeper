package mcp

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func TestLoadUserMCPServersFrom_FileNotExists(t *testing.T) {
	servers, err := LoadUserMCPServersFrom("/nonexistent/path/mcp-servers.yaml")
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected empty slice for missing file, got: %d servers", len(servers))
	}
}

func TestLoadUserMCPServersFrom_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("expected no error for empty file, got: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected empty slice for empty file, got: %d servers", len(servers))
	}
}

func TestLoadUserMCPServersFrom_HTTPServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers:
  my-http-server:
    type: http
    url: https://example.com/mcp
    headers:
      Authorization: Bearer token123
    env:
      API_KEY: secret
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Name != "my-http-server" {
		t.Errorf("expected name 'my-http-server', got: %s", s.Name)
	}
	if s.Type != plugin.MCPServerTypeHTTP {
		t.Errorf("expected type 'http', got: %s", s.Type)
	}
	if s.URL != "https://example.com/mcp" {
		t.Errorf("expected URL 'https://example.com/mcp', got: %s", s.URL)
	}
	if s.Headers["Authorization"] != "Bearer token123" {
		t.Errorf("expected Authorization header 'Bearer token123', got: %s", s.Headers["Authorization"])
	}
	if s.Env["API_KEY"] != "secret" {
		t.Errorf("expected API_KEY env 'secret', got: %s", s.Env["API_KEY"])
	}
	if s.Source != "user" {
		t.Errorf("expected source 'user', got: %s", s.Source)
	}
	if s.RepoName != "" {
		t.Errorf("expected empty RepoName for user-defined server, got: %s", s.RepoName)
	}
}

func TestLoadUserMCPServersFrom_StdioServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers:
  my-stdio-server:
    type: stdio
    command: /usr/local/bin/mcp-server
    args:
      - --port
      - "8080"
    env:
      DEBUG: "true"
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Name != "my-stdio-server" {
		t.Errorf("expected name 'my-stdio-server', got: %s", s.Name)
	}
	if s.Type != plugin.MCPServerTypeStdio {
		t.Errorf("expected type 'stdio', got: %s", s.Type)
	}
	if s.Command != "/usr/local/bin/mcp-server" {
		t.Errorf("expected command '/usr/local/bin/mcp-server', got: %s", s.Command)
	}
	if len(s.Args) != 2 || s.Args[0] != "--port" || s.Args[1] != "8080" {
		t.Errorf("expected args ['--port', '8080'], got: %v", s.Args)
	}
	if s.Env["DEBUG"] != "true" {
		t.Errorf("expected DEBUG env 'true', got: %s", s.Env["DEBUG"])
	}
	if s.Source != "user" {
		t.Errorf("expected source 'user', got: %s", s.Source)
	}
}

func TestLoadUserMCPServersFrom_SSEServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers:
  my-sse-server:
    type: sse
    url: https://sse.example.com/events
    headers:
      X-Custom-Header: value
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Name != "my-sse-server" {
		t.Errorf("expected name 'my-sse-server', got: %s", s.Name)
	}
	if s.Type != plugin.MCPServerTypeSSE {
		t.Errorf("expected type 'sse', got: %s", s.Type)
	}
	if s.URL != "https://sse.example.com/events" {
		t.Errorf("expected URL 'https://sse.example.com/events', got: %s", s.URL)
	}
	if s.Headers["X-Custom-Header"] != "value" {
		t.Errorf("expected X-Custom-Header 'value', got: %s", s.Headers["X-Custom-Header"])
	}
	if s.Source != "user" {
		t.Errorf("expected source 'user', got: %s", s.Source)
	}
}

func TestLoadUserMCPServersFrom_TypeInference(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers:
  inferred-http:
    url: https://example.com/mcp
  inferred-stdio:
    command: my-command
  inferred-default:
    env:
      KEY: value
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 3 {
		t.Fatalf("expected 3 servers, got: %d", len(servers))
	}

	// Sort by name for predictable testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	// inferred-default should be stdio (default)
	if servers[0].Name != "inferred-default" {
		t.Errorf("expected first server name 'inferred-default', got: %s", servers[0].Name)
	}
	if servers[0].Type != plugin.MCPServerTypeStdio {
		t.Errorf("expected type 'stdio' for default inference, got: %s", servers[0].Type)
	}

	// inferred-http should be http
	if servers[1].Name != "inferred-http" {
		t.Errorf("expected second server name 'inferred-http', got: %s", servers[1].Name)
	}
	if servers[1].Type != plugin.MCPServerTypeHTTP {
		t.Errorf("expected type 'http' for URL-based inference, got: %s", servers[1].Type)
	}

	// inferred-stdio should be stdio
	if servers[2].Name != "inferred-stdio" {
		t.Errorf("expected third server name 'inferred-stdio', got: %s", servers[2].Name)
	}
	if servers[2].Type != plugin.MCPServerTypeStdio {
		t.Errorf("expected type 'stdio' for command-based inference, got: %s", servers[2].Type)
	}
}

func TestLoadUserMCPServersFrom_MultipleServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers:
  server-one:
    type: http
    url: https://one.example.com
  server-two:
    type: stdio
    command: server-two-cmd
  server-three:
    type: sse
    url: https://three.example.com/sse
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 3 {
		t.Fatalf("expected 3 servers, got: %d", len(servers))
	}

	// Sort by name for predictable testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	expected := []struct {
		name    string
		stype   plugin.MCPServerType
		url     string
		command string
	}{
		{"server-one", plugin.MCPServerTypeHTTP, "https://one.example.com", ""},
		{"server-three", plugin.MCPServerTypeSSE, "https://three.example.com/sse", ""},
		{"server-two", plugin.MCPServerTypeStdio, "", "server-two-cmd"},
	}

	for i, exp := range expected {
		if servers[i].Name != exp.name {
			t.Errorf("server %d: expected name '%s', got: %s", i, exp.name, servers[i].Name)
		}
		if servers[i].Type != exp.stype {
			t.Errorf("server %d: expected type '%s', got: %s", i, exp.stype, servers[i].Type)
		}
		if servers[i].URL != exp.url {
			t.Errorf("server %d: expected URL '%s', got: %s", i, exp.url, servers[i].URL)
		}
		if servers[i].Command != exp.command {
			t.Errorf("server %d: expected command '%s', got: %s", i, exp.command, servers[i].Command)
		}
		if servers[i].Source != "user" {
			t.Errorf("server %d: expected source 'user', got: %s", i, servers[i].Source)
		}
	}
}

func TestLoadUserMCPServersFrom_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers:
  server: [invalid yaml structure
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadUserMCPServersFrom(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestLoadUserMCPServersFrom_EmptyMCPServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")
	content := `mcpServers: {}
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected empty slice for empty mcpServers, got: %d servers", len(servers))
	}
}

func TestUserMCPServersPath(t *testing.T) {
	// Set XDG_CONFIG_HOME to test path construction
	t.Setenv("XDG_CONFIG_HOME", "/custom/config")

	path := UserMCPServersPath()
	expected := "/custom/config/skill-keeper/mcp-servers.yaml"
	if path != expected {
		t.Errorf("expected path '%s', got: %s", expected, path)
	}
}

func TestAddUserMCPServerTo_NewServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")

	server := plugin.MCPServer{
		Name:    "test-server",
		Type:    plugin.MCPServerTypeStdio,
		Command: "npx",
		Args:    []string{"-y", "test-package"},
		Env:     map[string]string{"TEST_VAR": "value"},
		Source:  "user",
	}

	replaced, err := AddUserMCPServerTo(path, server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if replaced {
		t.Error("expected replaced=false for new server")
	}

	// Verify the server was saved
	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("error loading servers: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Name != "test-server" {
		t.Errorf("expected name 'test-server', got: %s", s.Name)
	}
	if s.Command != "npx" {
		t.Errorf("expected command 'npx', got: %s", s.Command)
	}
	if len(s.Args) != 2 || s.Args[0] != "-y" || s.Args[1] != "test-package" {
		t.Errorf("expected args ['-y', 'test-package'], got: %v", s.Args)
	}
	if s.Env["TEST_VAR"] != "value" {
		t.Errorf("expected TEST_VAR='value', got: %s", s.Env["TEST_VAR"])
	}
}

func TestAddUserMCPServerTo_ReplaceServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")

	// Add initial server
	initial := plugin.MCPServer{
		Name:    "test-server",
		Type:    plugin.MCPServerTypeStdio,
		Command: "old-command",
		Source:  "user",
	}
	_, err := AddUserMCPServerTo(path, initial)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Replace with updated server
	updated := plugin.MCPServer{
		Name:    "test-server",
		Type:    plugin.MCPServerTypeStdio,
		Command: "new-command",
		Args:    []string{"--flag"},
		Source:  "user",
	}
	replaced, err := AddUserMCPServerTo(path, updated)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !replaced {
		t.Error("expected replaced=true for existing server")
	}

	// Verify the server was updated
	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("error loading servers: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Command != "new-command" {
		t.Errorf("expected command 'new-command', got: %s", s.Command)
	}
	if len(s.Args) != 1 || s.Args[0] != "--flag" {
		t.Errorf("expected args ['--flag'], got: %v", s.Args)
	}
}

func TestAddUserMCPServerTo_PreservesOtherServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")

	// Add two servers
	server1 := plugin.MCPServer{
		Name:    "server-one",
		Type:    plugin.MCPServerTypeStdio,
		Command: "cmd1",
		Source:  "user",
	}
	server2 := plugin.MCPServer{
		Name:    "server-two",
		Type:    plugin.MCPServerTypeHTTP,
		URL:     "https://example.com",
		Source:  "user",
	}

	if _, err := AddUserMCPServerTo(path, server1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := AddUserMCPServerTo(path, server2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify both servers exist
	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("error loading servers: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got: %d", len(servers))
	}

	// Sort by name for predictable testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "server-one" {
		t.Errorf("expected first server 'server-one', got: %s", servers[0].Name)
	}
	if servers[1].Name != "server-two" {
		t.Errorf("expected second server 'server-two', got: %s", servers[1].Name)
	}
}

func TestAddUserMCPServerTo_HTTPServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")

	server := plugin.MCPServer{
		Name:    "my-http",
		Type:    plugin.MCPServerTypeHTTP,
		URL:     "https://api.example.com/mcp",
		Headers: map[string]string{"Authorization": "Bearer token"},
		Env:     map[string]string{"API_KEY": "secret"},
		Source:  "user",
	}

	replaced, err := AddUserMCPServerTo(path, server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if replaced {
		t.Error("expected replaced=false for new server")
	}

	// Verify the server was saved correctly
	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("error loading servers: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Type != plugin.MCPServerTypeHTTP {
		t.Errorf("expected type 'http', got: %s", s.Type)
	}
	if s.URL != "https://api.example.com/mcp" {
		t.Errorf("expected URL 'https://api.example.com/mcp', got: %s", s.URL)
	}
	if s.Headers["Authorization"] != "Bearer token" {
		t.Errorf("expected Authorization header 'Bearer token', got: %s", s.Headers["Authorization"])
	}
}

func TestAddUserMCPServerTo_SSEServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp-servers.yaml")

	server := plugin.MCPServer{
		Name:    "my-sse",
		Type:    plugin.MCPServerTypeSSE,
		URL:     "https://sse.example.com/events",
		Headers: map[string]string{"X-Custom": "value"},
		Source:  "user",
	}

	replaced, err := AddUserMCPServerTo(path, server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if replaced {
		t.Error("expected replaced=false for new server")
	}

	// Verify the server was saved correctly
	servers, err := LoadUserMCPServersFrom(path)
	if err != nil {
		t.Fatalf("error loading servers: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got: %d", len(servers))
	}

	s := servers[0]
	if s.Type != plugin.MCPServerTypeSSE {
		t.Errorf("expected type 'sse', got: %s", s.Type)
	}
	if s.URL != "https://sse.example.com/events" {
		t.Errorf("expected URL, got: %s", s.URL)
	}
}

func TestAddUserMCPServerTo_CreatesDirectory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "nested", "mcp-servers.yaml")

	server := plugin.MCPServer{
		Name:    "test",
		Type:    plugin.MCPServerTypeStdio,
		Command: "cmd",
		Source:  "user",
	}

	_, err := AddUserMCPServerTo(path, server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}
}
