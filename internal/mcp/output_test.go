package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func TestReadFile_FileNotExists(t *testing.T) {
	servers, err := ReadFile("/nonexistent/path/.mcp.json")
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected empty slice for missing file, got: %d servers", len(servers))
	}
}

func TestReadFile_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected empty slice for empty mcpServers, got: %d servers", len(servers))
	}
}

func TestReadFile_HTTPServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	content := `{
		"mcpServers": {
			"my-http-server": {
				"type": "http",
				"url": "https://example.com/mcp",
				"headers": {
					"Authorization": "Bearer token123"
				},
				"env": {
					"API_KEY": "secret"
				}
			}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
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
	if s.Source != "file" {
		t.Errorf("expected source 'file', got: %s", s.Source)
	}
}

func TestReadFile_StdioServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	content := `{
		"mcpServers": {
			"my-stdio-server": {
				"type": "stdio",
				"command": "/usr/local/bin/mcp-server",
				"args": ["--port", "8080"],
				"env": {
					"DEBUG": "true"
				}
			}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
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
}

func TestReadFile_SSEServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	content := `{
		"mcpServers": {
			"my-sse-server": {
				"type": "sse",
				"url": "https://sse.example.com/events",
				"headers": {
					"X-Custom-Header": "value"
				}
			}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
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
}

func TestReadFile_TypeInference(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	content := `{
		"mcpServers": {
			"inferred-http": {
				"url": "https://example.com/mcp"
			},
			"inferred-stdio": {
				"command": "my-command"
			},
			"inferred-default": {
				"env": {
					"KEY": "value"
				}
			}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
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

func TestReadFile_MultipleServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	content := `{
		"mcpServers": {
			"server-one": {
				"type": "http",
				"url": "https://one.example.com"
			},
			"server-two": {
				"type": "stdio",
				"command": "server-two-cmd"
			},
			"server-three": {
				"type": "sse",
				"url": "https://three.example.com/sse"
			}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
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
	}
}

func TestReadFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	content := `{invalid json`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := ReadFile(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestWriteFile_HTTPServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	servers := []plugin.MCPServer{
		{
			Name:    "my-http-server",
			Type:    plugin.MCPServerTypeHTTP,
			URL:     "https://example.com/mcp",
			Headers: map[string]string{"Authorization": "Bearer token"},
			Env:     map[string]string{"API_KEY": "secret"},
		},
	}

	if err := WriteFile(path, servers); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back and verify
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse written JSON: %v", err)
	}

	s, ok := file.MCPServers["my-http-server"]
	if !ok {
		t.Fatal("expected 'my-http-server' in output")
	}
	if s.Type != "http" {
		t.Errorf("expected type 'http', got: %s", s.Type)
	}
	if s.URL != "https://example.com/mcp" {
		t.Errorf("expected URL 'https://example.com/mcp', got: %s", s.URL)
	}
	if s.Headers["Authorization"] != "Bearer token" {
		t.Errorf("expected Authorization header 'Bearer token', got: %s", s.Headers["Authorization"])
	}
	if s.Env["API_KEY"] != "secret" {
		t.Errorf("expected API_KEY env 'secret', got: %s", s.Env["API_KEY"])
	}
}

func TestWriteFile_StdioServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	servers := []plugin.MCPServer{
		{
			Name:    "my-stdio-server",
			Type:    plugin.MCPServerTypeStdio,
			Command: "/usr/bin/mcp-server",
			Args:    []string{"--port", "8080"},
			Env:     map[string]string{"DEBUG": "true"},
		},
	}

	if err := WriteFile(path, servers); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back and verify
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse written JSON: %v", err)
	}

	s, ok := file.MCPServers["my-stdio-server"]
	if !ok {
		t.Fatal("expected 'my-stdio-server' in output")
	}
	if s.Type != "stdio" {
		t.Errorf("expected type 'stdio', got: %s", s.Type)
	}
	if s.Command != "/usr/bin/mcp-server" {
		t.Errorf("expected command '/usr/bin/mcp-server', got: %s", s.Command)
	}
	if len(s.Args) != 2 || s.Args[0] != "--port" || s.Args[1] != "8080" {
		t.Errorf("expected args ['--port', '8080'], got: %v", s.Args)
	}
}

func TestWriteFile_SSEServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	servers := []plugin.MCPServer{
		{
			Name:    "my-sse-server",
			Type:    plugin.MCPServerTypeSSE,
			URL:     "https://sse.example.com/events",
			Headers: map[string]string{"X-Custom": "value"},
		},
	}

	if err := WriteFile(path, servers); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back and verify
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse written JSON: %v", err)
	}

	s, ok := file.MCPServers["my-sse-server"]
	if !ok {
		t.Fatal("expected 'my-sse-server' in output")
	}
	if s.Type != "sse" {
		t.Errorf("expected type 'sse', got: %s", s.Type)
	}
	if s.URL != "https://sse.example.com/events" {
		t.Errorf("expected URL 'https://sse.example.com/events', got: %s", s.URL)
	}
}

func TestWriteFile_MultipleServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	servers := []plugin.MCPServer{
		{Name: "http-server", Type: plugin.MCPServerTypeHTTP, URL: "https://http.example.com"},
		{Name: "stdio-server", Type: plugin.MCPServerTypeStdio, Command: "my-cmd"},
		{Name: "sse-server", Type: plugin.MCPServerTypeSSE, URL: "https://sse.example.com"},
	}

	if err := WriteFile(path, servers); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back and verify
	readServers, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(readServers) != 3 {
		t.Fatalf("expected 3 servers, got: %d", len(readServers))
	}
}

func TestWriteFile_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	original := []plugin.MCPServer{
		{
			Name:    "full-http",
			Type:    plugin.MCPServerTypeHTTP,
			URL:     "https://example.com/mcp",
			Headers: map[string]string{"Auth": "token", "X-Custom": "value"},
			Env:     map[string]string{"KEY1": "val1", "KEY2": "val2"},
		},
		{
			Name:    "full-stdio",
			Type:    plugin.MCPServerTypeStdio,
			Command: "/usr/bin/server",
			Args:    []string{"--arg1", "val1", "--arg2", "val2"},
			Env:     map[string]string{"ENV_VAR": "value"},
		},
	}

	if err := WriteFile(path, original); err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}

	read, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected read error: %v", err)
	}

	if len(read) != len(original) {
		t.Fatalf("expected %d servers, got %d", len(original), len(read))
	}

	// Sort both for comparison
	sort.Slice(original, func(i, j int) bool { return original[i].Name < original[j].Name })
	sort.Slice(read, func(i, j int) bool { return read[i].Name < read[j].Name })

	for i := range original {
		if !serversEqual(original[i], read[i]) {
			t.Errorf("server %d mismatch after round-trip", i)
		}
	}
}

func TestMergeInto_CreatesNewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	servers := []plugin.MCPServer{
		{Name: "new-server", Type: plugin.MCPServerTypeHTTP, URL: "https://new.example.com"},
	}

	conflicts, err := MergeInto(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected no conflicts, got %d", len(conflicts))
	}

	// Verify file was created with correct content
	read, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 1 {
		t.Fatalf("expected 1 server, got %d", len(read))
	}
	if read[0].Name != "new-server" {
		t.Errorf("expected 'new-server', got '%s'", read[0].Name)
	}
}

func TestMergeInto_PreservesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	// Create initial file
	initial := []plugin.MCPServer{
		{Name: "existing-server", Type: plugin.MCPServerTypeHTTP, URL: "https://existing.example.com"},
	}
	if err := WriteFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in new server
	newServers := []plugin.MCPServer{
		{Name: "new-server", Type: plugin.MCPServerTypeStdio, Command: "new-cmd"},
	}

	conflicts, err := MergeInto(path, newServers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected no conflicts, got %d", len(conflicts))
	}

	// Verify both servers exist
	read, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(read))
	}

	// Sort for deterministic check
	sort.Slice(read, func(i, j int) bool { return read[i].Name < read[j].Name })

	if read[0].Name != "existing-server" {
		t.Errorf("expected 'existing-server', got '%s'", read[0].Name)
	}
	if read[1].Name != "new-server" {
		t.Errorf("expected 'new-server', got '%s'", read[1].Name)
	}
}

func TestMergeInto_UpdatesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	// Create initial file
	initial := []plugin.MCPServer{
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://old.example.com"},
	}
	if err := WriteFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in updated server with different URL
	updated := []plugin.MCPServer{
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://new.example.com"},
	}

	conflicts, err := MergeInto(path, updated)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	// Verify server was updated
	read, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 1 {
		t.Fatalf("expected 1 server, got %d", len(read))
	}
	if read[0].URL != "https://new.example.com" {
		t.Errorf("expected URL to be updated, got '%s'", read[0].URL)
	}

	// Verify conflict details
	c := conflicts[0]
	if c.Name != "server-a" {
		t.Errorf("expected conflict name 'server-a', got '%s'", c.Name)
	}
	if c.OldServer.URL != "https://old.example.com" {
		t.Errorf("expected old URL 'https://old.example.com', got '%s'", c.OldServer.URL)
	}
	if c.NewServer.URL != "https://new.example.com" {
		t.Errorf("expected new URL 'https://new.example.com', got '%s'", c.NewServer.URL)
	}
}

func TestMergeInto_IdenticalNoConflict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	// Create initial file
	initial := []plugin.MCPServer{
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://same.example.com"},
	}
	if err := WriteFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in identical server
	same := []plugin.MCPServer{
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://same.example.com"},
	}

	conflicts, err := MergeInto(path, same)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected no conflicts for identical config, got %d", len(conflicts))
	}
}

func TestMergeInto_MultipleConflicts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	// Create initial file with two servers
	initial := []plugin.MCPServer{
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://old-a.example.com"},
		{Name: "server-b", Type: plugin.MCPServerTypeStdio, Command: "old-cmd"},
	}
	if err := WriteFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in updates for both
	updates := []plugin.MCPServer{
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://new-a.example.com"},
		{Name: "server-b", Type: plugin.MCPServerTypeStdio, Command: "new-cmd"},
	}

	conflicts, err := MergeInto(path, updates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 2 {
		t.Fatalf("expected 2 conflicts, got %d", len(conflicts))
	}

	// Verify servers were updated
	read, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(read))
	}
}

func TestMergeInto_MixedNewAndUpdate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	// Create initial file
	initial := []plugin.MCPServer{
		{Name: "existing", Type: plugin.MCPServerTypeHTTP, URL: "https://old.example.com"},
	}
	if err := WriteFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in one update and one new
	mixed := []plugin.MCPServer{
		{Name: "existing", Type: plugin.MCPServerTypeHTTP, URL: "https://new.example.com"},
		{Name: "brand-new", Type: plugin.MCPServerTypeStdio, Command: "new-cmd"},
	}

	conflicts, err := MergeInto(path, mixed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	// Verify both servers exist
	read, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(read))
	}
}

func TestMergeInto_SortedOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")

	// Create file with servers in non-alphabetical order
	initial := []plugin.MCPServer{
		{Name: "z-server", Type: plugin.MCPServerTypeHTTP, URL: "https://z.example.com"},
		{Name: "a-server", Type: plugin.MCPServerTypeHTTP, URL: "https://a.example.com"},
	}
	if err := WriteFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in middle-alphabet server
	middle := []plugin.MCPServer{
		{Name: "m-server", Type: plugin.MCPServerTypeHTTP, URL: "https://m.example.com"},
	}

	if _, err := MergeInto(path, middle); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read and verify sorted order in file
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	// Get keys and verify they would produce sorted output
	var keys []string
	for k := range file.MCPServers {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	expected := []string{"a-server", "m-server", "z-server"}
	for i, k := range keys {
		if k != expected[i] {
			t.Errorf("expected key %d to be '%s', got '%s'", i, expected[i], k)
		}
	}
}

func TestToJSON_SingleServer(t *testing.T) {
	servers := []plugin.MCPServer{
		{
			Name:    "test-server",
			Type:    plugin.MCPServerTypeHTTP,
			URL:     "https://example.com/mcp",
			Headers: map[string]string{"Auth": "token"},
		},
	}

	data, err := ToJSON(servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	s, ok := file.MCPServers["test-server"]
	if !ok {
		t.Fatal("expected 'test-server' in output")
	}
	if s.Type != "http" {
		t.Errorf("expected type 'http', got: %s", s.Type)
	}
	if s.URL != "https://example.com/mcp" {
		t.Errorf("expected URL 'https://example.com/mcp', got: %s", s.URL)
	}
}

func TestToJSON_EmptyServers(t *testing.T) {
	data, err := ToJSON(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if len(file.MCPServers) != 0 {
		t.Errorf("expected empty mcpServers, got %d", len(file.MCPServers))
	}
}

func TestToJSON_MultipleServers(t *testing.T) {
	servers := []plugin.MCPServer{
		{Name: "http-server", Type: plugin.MCPServerTypeHTTP, URL: "https://http.example.com"},
		{Name: "stdio-server", Type: plugin.MCPServerTypeStdio, Command: "my-cmd", Args: []string{"--arg"}},
		{Name: "sse-server", Type: plugin.MCPServerTypeSSE, URL: "https://sse.example.com"},
	}

	data, err := ToJSON(servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var file mcpJSONFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	if len(file.MCPServers) != 3 {
		t.Errorf("expected 3 servers, got %d", len(file.MCPServers))
	}

	// Verify each server type is correct
	if file.MCPServers["http-server"].Type != "http" {
		t.Error("expected http-server type 'http'")
	}
	if file.MCPServers["stdio-server"].Type != "stdio" {
		t.Error("expected stdio-server type 'stdio'")
	}
	if file.MCPServers["sse-server"].Type != "sse" {
		t.Error("expected sse-server type 'sse'")
	}
}

func TestToJSON_TrailingNewline(t *testing.T) {
	servers := []plugin.MCPServer{
		{Name: "test", Type: plugin.MCPServerTypeHTTP, URL: "https://example.com"},
	}

	data, err := ToJSON(servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected non-empty output")
	}
	if data[len(data)-1] != '\n' {
		t.Error("expected trailing newline")
	}
}

func TestInferJSONServerType(t *testing.T) {
	tests := []struct {
		name     string
		server   mcpJSONServer
		expected plugin.MCPServerType
	}{
		{"explicit http", mcpJSONServer{Type: "http"}, plugin.MCPServerTypeHTTP},
		{"explicit stdio", mcpJSONServer{Type: "stdio"}, plugin.MCPServerTypeStdio},
		{"explicit sse", mcpJSONServer{Type: "sse"}, plugin.MCPServerTypeSSE},
		{"inferred from url", mcpJSONServer{URL: "https://example.com"}, plugin.MCPServerTypeHTTP},
		{"inferred from command", mcpJSONServer{Command: "my-cmd"}, plugin.MCPServerTypeStdio},
		{"default to stdio", mcpJSONServer{Env: map[string]string{"K": "V"}}, plugin.MCPServerTypeStdio},
		{"command takes precedence over url", mcpJSONServer{Command: "cmd", URL: "https://example.com"}, plugin.MCPServerTypeStdio},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := inferJSONServerType(tc.server)
			if result != tc.expected {
				t.Errorf("expected %s, got %s", tc.expected, result)
			}
		})
	}
}

func TestServerToJSON_HTTP(t *testing.T) {
	server := plugin.MCPServer{
		Name:    "test",
		Type:    plugin.MCPServerTypeHTTP,
		URL:     "https://example.com",
		Headers: map[string]string{"Auth": "token"},
		Env:     map[string]string{"KEY": "val"},
	}

	result := serverToJSON(server)

	if result.Type != "http" {
		t.Errorf("expected type 'http', got '%s'", result.Type)
	}
	if result.URL != "https://example.com" {
		t.Errorf("expected URL 'https://example.com', got '%s'", result.URL)
	}
	if result.Headers["Auth"] != "token" {
		t.Error("expected Auth header")
	}
	if result.Command != "" {
		t.Error("expected empty command for HTTP server")
	}
	if len(result.Args) != 0 {
		t.Error("expected empty args for HTTP server")
	}
}

func TestServerToJSON_Stdio(t *testing.T) {
	server := plugin.MCPServer{
		Name:    "test",
		Type:    plugin.MCPServerTypeStdio,
		Command: "/usr/bin/cmd",
		Args:    []string{"--arg1", "val"},
		Env:     map[string]string{"KEY": "val"},
	}

	result := serverToJSON(server)

	if result.Type != "stdio" {
		t.Errorf("expected type 'stdio', got '%s'", result.Type)
	}
	if result.Command != "/usr/bin/cmd" {
		t.Errorf("expected command '/usr/bin/cmd', got '%s'", result.Command)
	}
	if len(result.Args) != 2 {
		t.Errorf("expected 2 args, got %d", len(result.Args))
	}
	if result.URL != "" {
		t.Error("expected empty URL for stdio server")
	}
	if len(result.Headers) != 0 {
		t.Error("expected empty headers for stdio server")
	}
}

func TestServerToJSON_SSE(t *testing.T) {
	server := plugin.MCPServer{
		Name:    "test",
		Type:    plugin.MCPServerTypeSSE,
		URL:     "https://sse.example.com/events",
		Headers: map[string]string{"X-Custom": "value"},
	}

	result := serverToJSON(server)

	if result.Type != "sse" {
		t.Errorf("expected type 'sse', got '%s'", result.Type)
	}
	if result.URL != "https://sse.example.com/events" {
		t.Errorf("expected URL 'https://sse.example.com/events', got '%s'", result.URL)
	}
	if result.Headers["X-Custom"] != "value" {
		t.Error("expected X-Custom header")
	}
}
