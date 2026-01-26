package lsp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/viper"
)

func TestLoadUserLSPServersFrom_FileNotExists(t *testing.T) {
	servers, err := LoadUserLSPServersFrom("/nonexistent/path/lsp-servers.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("expected empty slice, got %d servers", len(servers))
	}
}

func TestLoadUserLSPServersFrom_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 0 {
		t.Errorf("expected empty slice, got %d servers", len(servers))
	}
}

func TestLoadUserLSPServersFrom_StdioServer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")
	content := `lspServers:
  go:
    command: gopls
    args:
      - serve
    extensionToLanguage:
      ".go": go
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	s := servers[0]
	if s.Name != "go" {
		t.Errorf("expected name 'go', got %q", s.Name)
	}
	if s.Command != "gopls" {
		t.Errorf("expected command 'gopls', got %q", s.Command)
	}
	if len(s.Args) != 1 || s.Args[0] != "serve" {
		t.Errorf("expected args ['serve'], got %v", s.Args)
	}
	if s.Transport != "stdio" {
		t.Errorf("expected transport 'stdio', got %q", s.Transport)
	}
	if s.ExtensionToLanguage[".go"] != "go" {
		t.Errorf("expected .go -> go mapping, got %v", s.ExtensionToLanguage)
	}
	if s.Source != "user" {
		t.Errorf("expected source 'user', got %q", s.Source)
	}
}

func TestLoadUserLSPServersFrom_SocketServer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")
	content := `lspServers:
  custom:
    command: my-lsp
    transport: socket
    extensionToLanguage:
      ".xyz": xyz
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	s := servers[0]
	if s.Transport != "socket" {
		t.Errorf("expected transport 'socket', got %q", s.Transport)
	}
}

func TestLoadUserLSPServersFrom_FullConfig(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")
	content := `lspServers:
  typescript:
    command: typescript-language-server
    args:
      - "--stdio"
    extensionToLanguage:
      ".ts": typescript
      ".tsx": typescriptreact
    env:
      NODE_OPTIONS: "--max-old-space-size=4096"
    startupTimeout: 10000
    shutdownTimeout: 5000
    restartOnCrash: true
    maxRestarts: 3
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}

	s := servers[0]
	if s.Name != "typescript" {
		t.Errorf("expected name 'typescript', got %q", s.Name)
	}
	if s.StartupTimeout != 10000 {
		t.Errorf("expected startupTimeout 10000, got %d", s.StartupTimeout)
	}
	if s.ShutdownTimeout != 5000 {
		t.Errorf("expected shutdownTimeout 5000, got %d", s.ShutdownTimeout)
	}
	if !s.RestartOnCrash {
		t.Error("expected restartOnCrash true")
	}
	if s.MaxRestarts != 3 {
		t.Errorf("expected maxRestarts 3, got %d", s.MaxRestarts)
	}
	if s.Env["NODE_OPTIONS"] != "--max-old-space-size=4096" {
		t.Errorf("expected env NODE_OPTIONS, got %v", s.Env)
	}
}

func TestLoadUserLSPServersFrom_MultipleServers(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")
	content := `lspServers:
  go:
    command: gopls
    extensionToLanguage:
      ".go": go
  python:
    command: pyright-langserver
    args:
      - "--stdio"
    extensionToLanguage:
      ".py": python
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	// Check both servers exist (order not guaranteed)
	names := make(map[string]bool)
	for _, s := range servers {
		names[s.Name] = true
	}
	if !names["go"] || !names["python"] {
		t.Errorf("expected 'go' and 'python' servers, got %v", names)
	}
}

func TestLoadUserLSPServersFrom_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")
	if err := os.WriteFile(path, []byte("not: valid: yaml: ["), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadUserLSPServersFrom(path)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestUserLSPServersPath(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpDir)
	viper.Reset()

	path := UserLSPServersPath()
	expected := filepath.Join(tmpDir, "skill-keeper", "lsp-servers.yaml")
	if path != expected {
		t.Errorf("expected %q, got %q", expected, path)
	}
}

func TestAddUserLSPServerTo_NewServer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")

	server := plugin.LSPServer{
		Name:    "go",
		Command: "gopls",
		Args:    []string{"serve"},
		ExtensionToLanguage: map[string]string{
			".go": "go",
		},
	}

	replaced, err := AddUserLSPServerTo(path, server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if replaced {
		t.Error("expected replaced=false for new server")
	}

	// Verify file contents
	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("error reading back: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if servers[0].Name != "go" {
		t.Errorf("expected name 'go', got %q", servers[0].Name)
	}
}

func TestAddUserLSPServerTo_ReplaceServer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")

	// Add initial server
	server1 := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		ExtensionToLanguage: map[string]string{".go": "go"},
	}
	_, err := AddUserLSPServerTo(path, server1)
	if err != nil {
		t.Fatalf("error adding first server: %v", err)
	}

	// Replace with updated config
	server2 := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		Args:                []string{"serve", "-rpc.trace"},
		ExtensionToLanguage: map[string]string{".go": "go"},
	}
	replaced, err := AddUserLSPServerTo(path, server2)
	if err != nil {
		t.Fatalf("error replacing server: %v", err)
	}
	if !replaced {
		t.Error("expected replaced=true for existing server")
	}

	// Verify update
	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("error reading back: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server, got %d", len(servers))
	}
	if len(servers[0].Args) != 2 || servers[0].Args[0] != "serve" {
		t.Errorf("expected updated args, got %v", servers[0].Args)
	}
}

func TestAddUserLSPServerTo_PreservesOtherServers(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "lsp-servers.yaml")

	// Add first server
	server1 := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		ExtensionToLanguage: map[string]string{".go": "go"},
	}
	_, err := AddUserLSPServerTo(path, server1)
	if err != nil {
		t.Fatalf("error adding first server: %v", err)
	}

	// Add second server
	server2 := plugin.LSPServer{
		Name:                "python",
		Command:             "pyright-langserver",
		Args:                []string{"--stdio"},
		ExtensionToLanguage: map[string]string{".py": "python"},
	}
	_, err = AddUserLSPServerTo(path, server2)
	if err != nil {
		t.Fatalf("error adding second server: %v", err)
	}

	// Verify both exist
	servers, err := LoadUserLSPServersFrom(path)
	if err != nil {
		t.Fatalf("error reading back: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	names := make(map[string]bool)
	for _, s := range servers {
		names[s.Name] = true
	}
	if !names["go"] || !names["python"] {
		t.Errorf("expected 'go' and 'python' servers, got %v", names)
	}
}

func TestAddUserLSPServerTo_CreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "nested", "dir", "lsp-servers.yaml")

	server := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		ExtensionToLanguage: map[string]string{".go": "go"},
	}

	_, err := AddUserLSPServerTo(path, server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}
}

func TestLspServerToYAML_OmitsDefaultTransport(t *testing.T) {
	server := plugin.LSPServer{
		Name:                "go",
		Command:             "gopls",
		Transport:           "stdio",
		ExtensionToLanguage: map[string]string{".go": "go"},
	}

	y := lspServerToYAML(server)
	if y.Transport != "" {
		t.Errorf("expected empty transport for default stdio, got %q", y.Transport)
	}
}

func TestLspServerToYAML_IncludesSocketTransport(t *testing.T) {
	server := plugin.LSPServer{
		Name:                "custom",
		Command:             "my-lsp",
		Transport:           "socket",
		ExtensionToLanguage: map[string]string{".xyz": "xyz"},
	}

	y := lspServerToYAML(server)
	if y.Transport != "socket" {
		t.Errorf("expected transport 'socket', got %q", y.Transport)
	}
}
