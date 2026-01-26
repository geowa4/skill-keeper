package lsp

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

// setupPluginRepoWithLSP creates a test repository with LSP servers in plugin.json (spec-compliant).
func setupPluginRepoWithLSP(t *testing.T, pluginsDir, repoName, lspServers string) string {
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

func TestReadFile_NonexistentFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	servers, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error for nonexistent file: %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("expected 0 servers for nonexistent file, got %d", len(servers))
	}
}

func TestReadFile_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")
	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
}

func TestReadFile_WithServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")
	content := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		},
		"python": {
			"command": "pyright-langserver",
			"args": ["--stdio"],
			"extensionToLanguage": {".py": "python"}
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	// Sort for deterministic testing
	sort.Slice(servers, func(i, j int) bool {
		return servers[i].Name < servers[j].Name
	})

	if servers[0].Name != "go" {
		t.Errorf("expected first server 'go', got '%s'", servers[0].Name)
	}
	if servers[1].Name != "python" {
		t.Errorf("expected second server 'python', got '%s'", servers[1].Name)
	}
}

func TestReadFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")
	if err := os.WriteFile(path, []byte("{invalid}"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := ReadFile(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestWriteFile_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
		},
	}

	err := WriteFile(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify file was created
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	content := string(data)
	if !contains(content, "go") {
		t.Errorf("expected content to contain 'go', got: %s", content)
	}
	if !contains(content, "gopls") {
		t.Errorf("expected content to contain 'gopls', got: %s", content)
	}
}

func TestWriteFile_OverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	// Write initial file
	if err := os.WriteFile(path, []byte(`{"old": {"command": "old-cmd"}}`), 0644); err != nil {
		t.Fatal(err)
	}

	servers := []plugin.LSPServer{
		{
			Name:                "new",
			Command:             "new-cmd",
			ExtensionToLanguage: map[string]string{".new": "new"},
			Transport:           "stdio",
		},
	}

	err := WriteFile(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	content := string(data)
	if contains(content, "old") {
		t.Errorf("expected content to NOT contain 'old', got: %s", content)
	}
	if !contains(content, "new") {
		t.Errorf("expected content to contain 'new', got: %s", content)
	}
}

func TestWriteFile_EmptyServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	err := WriteFile(path, []plugin.LSPServer{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	content := string(data)
	// WriteFile adds a trailing newline
	if content != "{}\n" {
		t.Errorf("expected empty JSON object with newline, got: %q", content)
	}
}

func TestMergeInto_NewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
			Source:              "plugin:test-repo",
		},
	}

	conflicts, err := MergeInto(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}

	result, err := ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 server, got %d", len(result))
	}
	if result[0].Name != "go" {
		t.Errorf("expected server 'go', got '%s'", result[0].Name)
	}
}

func TestMergeInto_MergeWithExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	// Pre-populate with existing server
	existing := `{
		"python": {
			"command": "pyright-langserver",
			"extensionToLanguage": {".py": "python"},
			"transport": "stdio"
		}
	}`
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}

	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
			Source:              "plugin:test-repo",
		},
	}

	conflicts, err := MergeInto(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}

	result, err := ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(result))
	}

	// Sort for deterministic testing
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	if result[0].Name != "go" {
		t.Errorf("expected first server 'go', got '%s'", result[0].Name)
	}
	if result[1].Name != "python" {
		t.Errorf("expected second server 'python', got '%s'", result[1].Name)
	}
}

func TestMergeInto_OverwriteExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	// Pre-populate with existing server
	existing := `{
		"go": {
			"command": "old-gopls",
			"extensionToLanguage": {".go": "go"},
			"transport": "stdio"
		}
	}`
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}

	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "new-gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
			Source:              "plugin:test-repo",
		},
	}

	conflicts, err := MergeInto(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// We expect a conflict since we're overwriting with a different config
	if len(conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(conflicts))
	}
	if len(conflicts) > 0 && conflicts[0].Name != "go" {
		t.Errorf("expected conflict for 'go', got '%s'", conflicts[0].Name)
	}

	result, err := ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 server, got %d", len(result))
	}
	if result[0].Command != "new-gopls" {
		t.Errorf("expected new server to overwrite, got command '%s'", result[0].Command)
	}
}

func TestMergeInto_ConflictDetails(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	// Pre-populate with existing server
	existing := `{
		"go": {
			"command": "old-gopls",
			"extensionToLanguage": {".go": "go"},
			"transport": "stdio"
		}
	}`
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}

	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "new-gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
			Source:              "plugin:test-repo",
		},
	}

	conflicts, err := MergeInto(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have one conflict since configs differ
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	c := conflicts[0]
	if c.Name != "go" {
		t.Errorf("expected conflict name 'go', got '%s'", c.Name)
	}
	if c.OldServer.Command != "old-gopls" {
		t.Errorf("expected old server command 'old-gopls', got '%s'", c.OldServer.Command)
	}
	if c.NewServer.Command != "new-gopls" {
		t.Errorf("expected new server command 'new-gopls', got '%s'", c.NewServer.Command)
	}
}

func TestMergeInto_NoConflictForIdenticalConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lsp.json")

	// Pre-populate with existing server
	existing := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		}
	}`
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}

	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
			Source:              "plugin:test-repo",
		},
	}

	conflicts, err := MergeInto(path, servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// No conflict expected since configs are identical
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts for identical config, got %d", len(conflicts))
	}
}

func TestToJSON_SingleServer(t *testing.T) {
	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "gopls",
			Args:                []string{"serve"},
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
		},
	}

	result, err := ToJSON(servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := string(result)
	if !contains(content, "go") {
		t.Errorf("expected JSON to contain 'go', got: %s", content)
	}
	if !contains(content, "gopls") {
		t.Errorf("expected JSON to contain 'gopls', got: %s", content)
	}
	if !contains(content, "serve") {
		t.Errorf("expected JSON to contain 'serve', got: %s", content)
	}
}

func TestToJSON_MultipleServers(t *testing.T) {
	servers := []plugin.LSPServer{
		{
			Name:                "go",
			Command:             "gopls",
			ExtensionToLanguage: map[string]string{".go": "go"},
			Transport:           "stdio",
		},
		{
			Name:                "python",
			Command:             "pyright-langserver",
			ExtensionToLanguage: map[string]string{".py": "python"},
			Transport:           "stdio",
		},
	}

	result, err := ToJSON(servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := string(result)
	if !contains(content, "go") {
		t.Errorf("expected JSON to contain 'go', got: %s", content)
	}
	if !contains(content, "python") {
		t.Errorf("expected JSON to contain 'python', got: %s", content)
	}
}

func TestToJSON_EmptyServers(t *testing.T) {
	result, err := ToJSON([]plugin.LSPServer{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	content := string(result)
	// Trim trailing newline for comparison
	if content != "{}\n" {
		t.Errorf("expected empty JSON object with newline, got: %q", content)
	}
}

func TestToJSON_FullServerConfig(t *testing.T) {
	servers := []plugin.LSPServer{
		{
			Name:                  "typescript",
			Command:               "typescript-language-server",
			Args:                  []string{"--stdio"},
			ExtensionToLanguage:   map[string]string{".ts": "typescript"},
			Transport:             "stdio",
			Env:                   map[string]string{"NODE_OPTIONS": "--max-old-space-size=4096"},
			WorkspaceFolder:       "/workspace",
			StartupTimeout:        10000,
			ShutdownTimeout:       5000,
			RestartOnCrash:        true,
			MaxRestarts:           3,
			InitializationOptions: map[string]interface{}{"tsserver": map[string]interface{}{"logDirectory": "/tmp"}},
			Settings:              map[string]interface{}{"typescript.inlayHints.enabled": true},
		},
	}

	result, err := ToJSON(servers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := string(result)
	if !contains(content, "typescript") {
		t.Errorf("expected JSON to contain 'typescript', got: %s", content)
	}
	if !contains(content, "typescript-language-server") {
		t.Errorf("expected JSON to contain 'typescript-language-server', got: %s", content)
	}
	if !contains(content, "--stdio") {
		t.Errorf("expected JSON to contain '--stdio', got: %s", content)
	}
	if !contains(content, "NODE_OPTIONS") {
		t.Errorf("expected JSON to contain 'NODE_OPTIONS', got: %s", content)
	}
	if !contains(content, "/workspace") {
		t.Errorf("expected JSON to contain '/workspace', got: %s", content)
	}
	if !contains(content, "startupTimeout") {
		t.Errorf("expected JSON to contain 'startupTimeout', got: %s", content)
	}
	if !contains(content, "shutdownTimeout") {
		t.Errorf("expected JSON to contain 'shutdownTimeout', got: %s", content)
	}
	if !contains(content, "restartOnCrash") {
		t.Errorf("expected JSON to contain 'restartOnCrash', got: %s", content)
	}
	if !contains(content, "maxRestarts") {
		t.Errorf("expected JSON to contain 'maxRestarts', got: %s", content)
	}
}

func TestLoadAllServers_NoSources(t *testing.T) {
	pluginsDir := t.TempDir()
	userServersPath := filepath.Join(t.TempDir(), "nonexistent.yaml")

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userServersPath)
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

func TestLoadAllServers_PluginsOnly(t *testing.T) {
	pluginsDir := t.TempDir()
	userServersPath := filepath.Join(t.TempDir(), "nonexistent.yaml")

	lspServers := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		},
		"python": {
			"command": "pyright-langserver",
			"extensionToLanguage": {".py": "python"}
		}
	}`
	setupPluginRepoWithLSP(t, pluginsDir, "repo-one", lspServers)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userServersPath)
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

	if servers[0].Name != "go" {
		t.Errorf("expected first server 'go', got '%s'", servers[0].Name)
	}
	if servers[0].Source != "plugin:repo-one" {
		t.Errorf("expected source 'plugin:repo-one', got '%s'", servers[0].Source)
	}
	if servers[1].Name != "python" {
		t.Errorf("expected second server 'python', got '%s'", servers[1].Name)
	}
}

func TestLoadAllServers_MergeNoConflict(t *testing.T) {
	pluginsDir := t.TempDir()
	userServersPath := filepath.Join(t.TempDir(), "nonexistent.yaml")

	// Repo one has go
	lspServers1 := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		}
	}`
	setupPluginRepoWithLSP(t, pluginsDir, "repo-one", lspServers1)

	// Repo two has python (no overlap)
	lspServers2 := `{
		"python": {
			"command": "pyright-langserver",
			"extensionToLanguage": {".py": "python"}
		}
	}`
	setupPluginRepoWithLSP(t, pluginsDir, "repo-two", lspServers2)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userServersPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}
}

func TestLoadAllServers_PluginConflict(t *testing.T) {
	pluginsDir := t.TempDir()
	userServersPath := filepath.Join(t.TempDir(), "nonexistent.yaml")

	// Repo one has go
	lspServers1 := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		}
	}`
	setupPluginRepoWithLSP(t, pluginsDir, "repo-one", lspServers1)

	// Repo two also has go with different config
	lspServers2 := `{
		"go": {
			"command": "gopls-different",
			"extensionToLanguage": {".go": "go"}
		}
	}`
	setupPluginRepoWithLSP(t, pluginsDir, "repo-two", lspServers2)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userServersPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	c := conflicts[0]
	if c.Name != "go" {
		t.Errorf("expected conflict name 'go', got '%s'", c.Name)
	}
}

func TestLoadAllServers_IdenticalConfigNoConflict(t *testing.T) {
	pluginsDir := t.TempDir()
	userServersPath := filepath.Join(t.TempDir(), "nonexistent.yaml")

	// Both repos have identical go config
	lspServers := `{
		"go": {
			"command": "gopls",
			"extensionToLanguage": {".go": "go"}
		}
	}`
	setupPluginRepoWithLSP(t, pluginsDir, "repo-one", lspServers)
	setupPluginRepoWithLSP(t, pluginsDir, "repo-two", lspServers)

	servers, conflicts, err := LoadAllServersWithUserPath(pluginsDir, userServersPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts for identical config, got %d", len(conflicts))
	}
}

func TestServersEqual_Identical(t *testing.T) {
	a := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		Args:                []string{"serve"},
		ExtensionToLanguage: map[string]string{".go": "go"},
		Transport:           "stdio",
		Env:                 map[string]string{"KEY": "val"},
		Source:              "plugin:repo-a",
	}
	b := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		Args:                []string{"serve"},
		ExtensionToLanguage: map[string]string{".go": "go"},
		Transport:           "stdio",
		Env:                 map[string]string{"KEY": "val"},
		Source:              "plugin:repo-b", // Different source should not affect equality
	}

	if !serversEqual(a, b) {
		t.Error("expected servers with same config to be equal")
	}
}

func TestServersEqual_DifferentCommand(t *testing.T) {
	a := plugin.LSPServer{Command: "gopls"}
	b := plugin.LSPServer{Command: "gopls-different"}

	if serversEqual(a, b) {
		t.Error("expected servers with different commands to be not equal")
	}
}

func TestServersEqual_DifferentArgs(t *testing.T) {
	a := plugin.LSPServer{Command: "gopls", Args: []string{"a", "b"}}
	b := plugin.LSPServer{Command: "gopls", Args: []string{"a", "c"}}

	if serversEqual(a, b) {
		t.Error("expected servers with different args to be not equal")
	}
}

func TestServersEqual_DifferentExtensions(t *testing.T) {
	a := plugin.LSPServer{ExtensionToLanguage: map[string]string{".go": "go"}}
	b := plugin.LSPServer{ExtensionToLanguage: map[string]string{".go": "golang"}}

	if serversEqual(a, b) {
		t.Error("expected servers with different extensions to be not equal")
	}
}

func TestServersEqual_DifferentTransport(t *testing.T) {
	a := plugin.LSPServer{Transport: "stdio"}
	b := plugin.LSPServer{Transport: "socket"}

	if serversEqual(a, b) {
		t.Error("expected servers with different transport to be not equal")
	}
}

func TestServersEqual_DifferentEnv(t *testing.T) {
	a := plugin.LSPServer{Env: map[string]string{"K": "1"}}
	b := plugin.LSPServer{Env: map[string]string{"K": "2"}}

	if serversEqual(a, b) {
		t.Error("expected servers with different env to be not equal")
	}
}

func TestServersEqual_NilMaps(t *testing.T) {
	a := plugin.LSPServer{Command: "gopls"}
	b := plugin.LSPServer{Command: "gopls"}

	if !serversEqual(a, b) {
		t.Error("expected servers with nil maps to be equal")
	}
}

func TestServersEqual_DifferentTimeouts(t *testing.T) {
	a := plugin.LSPServer{StartupTimeout: 10000}
	b := plugin.LSPServer{StartupTimeout: 20000}

	if serversEqual(a, b) {
		t.Error("expected servers with different timeouts to be not equal")
	}
}

func TestServersEqual_DifferentRestartSettings(t *testing.T) {
	a := plugin.LSPServer{RestartOnCrash: true}
	b := plugin.LSPServer{RestartOnCrash: false}

	if serversEqual(a, b) {
		t.Error("expected servers with different restart settings to be not equal")
	}
}

// Helper function for string containment check
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
