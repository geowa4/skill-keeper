package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// resetLSPFlags resets flag values on LSP commands to prevent leakage between tests.
func resetLSPFlags(t *testing.T) {
	t.Helper()
	// Reset lspExportCmd flags
	_ = lspExportCmd.Flags().Set("output", "")
	_ = lspExportCmd.Flags().Set("merge", "false")
	// For StringSlice flags, we need to look up the flag and reset its value directly
	// because Set("name", "") doesn't clear the slice properly
	if nameFlag := lspExportCmd.Flags().Lookup("name"); nameFlag != nil {
		if ss, ok := nameFlag.Value.(interface{ Replace([]string) error }); ok {
			_ = ss.Replace(nil)
		}
	}
	// Reset lspListCmd flags
	_ = lspListCmd.Flags().Set("source", "")
	// Reset output/error writers to nil so they fall back to os.Stdout/os.Stderr
	// (tests will set their own writers)
	lspExportCmd.SetOut(nil)
	lspExportCmd.SetErr(nil)
	lspListCmd.SetOut(nil)
	lspListCmd.SetErr(nil)
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
}

// setupLSPTestPlugins creates a test plugin repository with LSP servers.
func setupLSPTestPlugins(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-lsp-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-lsp-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": []
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Define LSP servers in plugin.json (spec-compliant)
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

	return pluginsDir
}

// setupLSPTestWithUserServers creates both plugin and user LSP servers.
func setupLSPTestWithUserServers(t *testing.T) (pluginsDir, configDir string) {
	t.Helper()

	pluginsDir = setupLSPTestPlugins(t)
	configDir = t.TempDir()

	// ConfigDir() returns XDG_CONFIG_HOME/skill-keeper, so we need to create that subdirectory
	skillKeeperConfigDir := filepath.Join(configDir, "skill-keeper")
	if err := os.MkdirAll(skillKeeperConfigDir, 0755); err != nil {
		t.Fatal(err)
	}

	userServers := `lspServers:
  typescript:
    command: typescript-language-server
    args: ["--stdio"]
    extensionToLanguage:
      ".ts": typescript
      ".tsx": typescriptreact
  rust:
    command: rust-analyzer
    extensionToLanguage:
      ".rs": rust
`
	if err := os.WriteFile(filepath.Join(skillKeeperConfigDir, "lsp-servers.yaml"), []byte(userServers), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir, configDir
}

func TestLSPListPlain(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir := setupLSPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	// Test plain output (piped mode)
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"lsp", "list"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp list failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "go") {
		t.Errorf("expected go in output, got:\n%s", output)
	}
	if !strings.Contains(output, "python") {
		t.Errorf("expected python in output, got:\n%s", output)
	}
}

func TestLSPListSourceFilter(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir, configDir := setupLSPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	// Filter by user source
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"lsp", "list", "--source", "user"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp list --source user failed: %v", err)
	}

	output := buf.String()
	// Should contain user servers
	if !strings.Contains(output, "typescript") {
		t.Errorf("expected typescript in output, got:\n%s", output)
	}
	if !strings.Contains(output, "rust") {
		t.Errorf("expected rust in output, got:\n%s", output)
	}
	// Should NOT contain plugin servers (go, python)
	// We need to be careful here - "go" might appear in other contexts
	// Check for the actual server line pattern
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "go\t") || strings.Contains(line, "\tgo\t") {
			t.Errorf("expected go server NOT in output when filtering by user, got:\n%s", output)
		}
	}
}

func TestLSPListSourceFilterPlugin(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir, configDir := setupLSPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	// Filter by plugin source
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"lsp", "list", "--source", "plugin"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp list --source plugin failed: %v", err)
	}

	output := buf.String()
	// Should contain plugin servers
	if !strings.Contains(output, "gopls") {
		t.Errorf("expected gopls (go server) in output, got:\n%s", output)
	}
	if !strings.Contains(output, "pyright") {
		t.Errorf("expected pyright (python server) in output, got:\n%s", output)
	}
	// Should NOT contain user servers
	if strings.Contains(output, "typescript") {
		t.Errorf("expected typescript NOT in output when filtering by plugin, got:\n%s", output)
	}
}

func TestLSPExportStdout(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir := setupLSPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"lsp", "export"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export failed: %v", err)
	}

	output := buf.String()

	// LSP json is a flat object (no wrapper like mcpServers)
	if !strings.Contains(output, `"go"`) {
		t.Errorf("expected go in output, got:\n%s", output)
	}
	if !strings.Contains(output, `"python"`) {
		t.Errorf("expected python in output, got:\n%s", output)
	}
	if !strings.Contains(output, `"gopls"`) {
		t.Errorf("expected gopls command in output, got:\n%s", output)
	}
}

func TestLSPExportToFile(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir := setupLSPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	outputDir := t.TempDir()
	outputPath := filepath.Join(outputDir, ".lsp.json")

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"lsp", "export", "-o", outputPath})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export -o failed: %v", err)
	}

	// Check file was created
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	// Parse JSON to verify
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to parse output file: %v\ncontent: %s", err, data)
	}

	if _, exists := result["go"]; !exists {
		t.Error("expected go in output file")
	}
	if _, exists := result["python"]; !exists {
		t.Error("expected python in output file")
	}
}

func TestLSPExportMerge(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir := setupLSPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	outputDir := t.TempDir()
	outputPath := filepath.Join(outputDir, ".lsp.json")

	// Create existing file with different server
	existing := `{
  "existing-lsp": {
    "command": "existing-cmd",
    "extensionToLanguage": {".xyz": "xyz"}
  }
}
`
	if err := os.WriteFile(outputPath, []byte(existing), 0644); err != nil {
		t.Fatal(err)
	}

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"lsp", "export", "-o", outputPath, "--merge"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export --merge failed: %v", err)
	}

	// Check file was updated
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	// Parse JSON to verify
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to parse output file: %v\ncontent: %s", err, data)
	}

	// Should have both existing and new servers
	if _, exists := result["existing-lsp"]; !exists {
		t.Error("expected existing-lsp to be preserved in output file")
	}
	if _, exists := result["go"]; !exists {
		t.Error("expected go in output file")
	}
	if _, exists := result["python"]; !exists {
		t.Error("expected python in output file")
	}
}

func TestLSPExportNoServers(t *testing.T) {
	resetLSPFlags(t)
	// Empty plugins dir and config dir (no user servers)
	pluginsDir := t.TempDir()
	configDir := t.TempDir()
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	// Set stderr on subcommand too (Cobra doesn't propagate to subcommands)
	lspExportCmd.SetErr(errBuf)
	lspExportCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"lsp", "export"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export with no servers failed: %v", err)
	}

	// Should print message about no servers
	errOutput := errBuf.String()
	stdOutput := buf.String()
	output := errOutput + stdOutput
	if !strings.Contains(output, "No LSP servers found") {
		t.Errorf("expected 'No LSP servers found' message, got stdout:\n%s\nstderr:\n%s", stdOutput, errOutput)
	}
}

func TestLSPListEmpty(t *testing.T) {
	resetLSPFlags(t)
	// Empty plugins dir and config dir (no user servers)
	pluginsDir := t.TempDir()
	configDir := t.TempDir()
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"lsp", "list"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp list with no servers failed: %v", err)
	}

	// Plain output should be empty or show no servers message
	output := buf.String()
	// In non-TTY mode, empty server list produces no output
	// The output should not contain any server names
	if strings.Contains(output, "gopls") {
		t.Errorf("expected no servers in output, got:\n%s", output)
	}
}

func TestLSPExportFilterByName(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir := setupLSPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"lsp", "export", "--name", "go"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export --name failed: %v", err)
	}

	output := buf.String()

	// Parse JSON to verify
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	// Should only have go
	if len(result) != 1 {
		t.Errorf("expected 1 server, got %d", len(result))
	}
	if _, exists := result["go"]; !exists {
		t.Error("expected go in output")
	}
	if _, exists := result["python"]; exists {
		t.Error("expected python NOT in output")
	}
}

func TestLSPExportFilterByMultipleNames(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir, configDir := setupLSPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"lsp", "export", "--name", "go", "--name", "typescript"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export --name (multiple) failed: %v", err)
	}

	output := buf.String()

	// Parse JSON to verify
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	// Should have exactly 2 servers
	if len(result) != 2 {
		t.Errorf("expected 2 servers, got %d", len(result))
	}
	if _, exists := result["go"]; !exists {
		t.Error("expected go in output")
	}
	if _, exists := result["typescript"]; !exists {
		t.Error("expected typescript in output")
	}
	if _, exists := result["python"]; exists {
		t.Error("expected python NOT in output")
	}
}

func TestLSPExportFilterByNameNotFound(t *testing.T) {
	resetLSPFlags(t)
	pluginsDir := setupLSPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	// Set stderr on subcommand too (Cobra doesn't propagate to subcommands)
	lspExportCmd.SetErr(errBuf)
	lspExportCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"lsp", "export", "--name", "nonexistent-server"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("lsp export --name (not found) failed: %v", err)
	}

	// Should print no servers found message
	errOutput := errBuf.String()
	stdOutput := buf.String()
	output := errOutput + stdOutput
	if !strings.Contains(output, "No LSP servers found") {
		t.Errorf("expected 'No LSP servers found' message, got stdout:\n%s\nstderr:\n%s", stdOutput, errOutput)
	}
}

func TestParseExtLangSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected map[string]string
	}{
		{"empty", nil, nil},
		{"empty slice", []string{}, nil},
		{"single pair", []string{".go=go"}, map[string]string{".go": "go"}},
		{"multiple pairs", []string{".go=go", ".py=python"}, map[string]string{".go": "go", ".py": "python"}},
		{"tsx and ts", []string{".ts=typescript", ".tsx=typescriptreact"}, map[string]string{".ts": "typescript", ".tsx": "typescriptreact"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseExtLangSlice(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d pairs, got %d: %v", len(tt.expected), len(result), result)
				return
			}
			for k, v := range tt.expected {
				if result[k] != v {
					t.Errorf("key %q: expected %q, got %q", k, v, result[k])
				}
			}
		})
	}
}

func TestParseExtLangPairs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]string
	}{
		{"empty", "", nil},
		{"whitespace only", "   \n   ", nil},
		{"single pair", ".go=go", map[string]string{".go": "go"}},
		{"multiple pairs", ".go=go\n.py=python", map[string]string{".go": "go", ".py": "python"}},
		{"with empty lines", ".go=go\n\n.py=python\n", map[string]string{".go": "go", ".py": "python"}},
		{"trimmed whitespace", "  .go = go  ", map[string]string{".go": "go"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseExtLangPairs(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d pairs, got %d: %v", len(tt.expected), len(result), result)
				return
			}
			for k, v := range tt.expected {
				if result[k] != v {
					t.Errorf("key %q: expected %q, got %q", k, v, result[k])
				}
			}
		})
	}
}
