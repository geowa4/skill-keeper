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

// mcpExportJSON is the JSON structure for mcp export output.
type mcpExportJSON struct {
	MCPServers map[string]interface{} `json:"mcpServers"`
}

// resetMCPFlags resets flag values on MCP commands to prevent leakage between tests.
func resetMCPFlags(t *testing.T) {
	t.Helper()
	// Reset mcpExportCmd flags
	_ = mcpExportCmd.Flags().Set("output", "")
	_ = mcpExportCmd.Flags().Set("merge", "false")
	// For StringSlice flags, we need to look up the flag and reset its value directly
	// because Set("name", "") doesn't clear the slice properly
	if nameFlag := mcpExportCmd.Flags().Lookup("name"); nameFlag != nil {
		if ss, ok := nameFlag.Value.(interface{ Replace([]string) error }); ok {
			_ = ss.Replace(nil)
		}
	}
	// Reset mcpListCmd flags
	_ = mcpListCmd.Flags().Set("source", "")
	// Reset output/error writers to nil so they fall back to os.Stdout/os.Stderr
	// (tests will set their own writers)
	mcpExportCmd.SetOut(nil)
	mcpExportCmd.SetErr(nil)
	mcpListCmd.SetOut(nil)
	mcpListCmd.SetErr(nil)
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
}

// setupMCPTestPlugins creates a test plugin repository with MCP servers.
func setupMCPTestPlugins(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-mcp-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-mcp-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": []
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Write MCP servers as inline mcpServers in plugin.json (per official spec)
	pluginJSON := `{
		"mcpServers": {
			"github-tools": {
				"type": "stdio",
				"command": "npx",
				"args": ["-y", "@modelcontextprotocol/server-github"],
				"env": {"GITHUB_TOKEN": "test-token"}
			},
			"web-api": {
				"type": "http",
				"url": "https://api.example.com/mcp",
				"headers": {"Authorization": "Bearer test"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

// setupMCPTestWithUserServers creates both plugin and user MCP servers.
func setupMCPTestWithUserServers(t *testing.T) (pluginsDir, configDir string) {
	t.Helper()

	pluginsDir = setupMCPTestPlugins(t)
	configDir = t.TempDir()

	// ConfigDir() returns XDG_CONFIG_HOME/skill-keeper, so we need to create that subdirectory
	skillKeeperConfigDir := filepath.Join(configDir, "skill-keeper")
	if err := os.MkdirAll(skillKeeperConfigDir, 0755); err != nil {
		t.Fatal(err)
	}

	userServers := `mcpServers:
  my-local-server:
    type: stdio
    command: python
    args: ["-m", "mcp_server"]
  my-http-server:
    type: http
    url: http://localhost:8080/mcp
`
	if err := os.WriteFile(filepath.Join(skillKeeperConfigDir, "mcp-servers.yaml"), []byte(userServers), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir, configDir
}

func TestMCPListPlain(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	// Test plain output (piped mode)
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "github-tools") {
		t.Errorf("expected github-tools in output, got:\n%s", output)
	}
	if !strings.Contains(output, "web-api") {
		t.Errorf("expected web-api in output, got:\n%s", output)
	}
}

func TestMCPListSourceFilter(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir, configDir := setupMCPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	// Filter by user source
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--source", "user"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list --source user failed: %v", err)
	}

	output := buf.String()
	// Should contain user servers
	if !strings.Contains(output, "my-local-server") {
		t.Errorf("expected my-local-server in output, got:\n%s", output)
	}
	if !strings.Contains(output, "my-http-server") {
		t.Errorf("expected my-http-server in output, got:\n%s", output)
	}
	// Should NOT contain plugin servers
	if strings.Contains(output, "github-tools") {
		t.Errorf("expected github-tools NOT in output when filtering by user, got:\n%s", output)
	}
}

func TestMCPListSourceFilterPlugin(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir, configDir := setupMCPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	// Filter by plugin source
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--source", "plugin"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list --source plugin failed: %v", err)
	}

	output := buf.String()
	// Should contain plugin servers
	if !strings.Contains(output, "github-tools") {
		t.Errorf("expected github-tools in output, got:\n%s", output)
	}
	if !strings.Contains(output, "web-api") {
		t.Errorf("expected web-api in output, got:\n%s", output)
	}
	// Should NOT contain user servers
	if strings.Contains(output, "my-local-server") {
		t.Errorf("expected my-local-server NOT in output when filtering by plugin, got:\n%s", output)
	}
}

func TestMCPExportStdout(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"mcp", "export"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export failed: %v", err)
	}

	output := buf.String()

	// Should have mcpServers key
	if !strings.Contains(output, `"mcpServers"`) {
		t.Errorf("expected mcpServers key in output, got:\n%s", output)
	}
	if !strings.Contains(output, `"github-tools"`) {
		t.Errorf("expected github-tools in output, got:\n%s", output)
	}
	if !strings.Contains(output, `"web-api"`) {
		t.Errorf("expected web-api in output, got:\n%s", output)
	}
}

func TestMCPExportToFile(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	outputDir := t.TempDir()
	outputPath := filepath.Join(outputDir, ".mcp.json")

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"mcp", "export", "-o", outputPath})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export -o failed: %v", err)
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

	servers, ok := result["mcpServers"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected mcpServers key in output")
	}

	if _, exists := servers["github-tools"]; !exists {
		t.Error("expected github-tools in output file")
	}
	if _, exists := servers["web-api"]; !exists {
		t.Error("expected web-api in output file")
	}
}

func TestMCPExportMerge(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	outputDir := t.TempDir()
	outputPath := filepath.Join(outputDir, ".mcp.json")

	// Create existing file with different server
	existing := `{
  "mcpServers": {
    "existing-server": {
      "type": "stdio",
      "command": "existing-cmd"
    }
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
	rootCmd.SetArgs([]string{"mcp", "export", "-o", outputPath, "--merge"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export --merge failed: %v", err)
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

	servers, ok := result["mcpServers"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected mcpServers key in output")
	}

	// Should have both existing and new servers
	if _, exists := servers["existing-server"]; !exists {
		t.Error("expected existing-server to be preserved in output file")
	}
	if _, exists := servers["github-tools"]; !exists {
		t.Error("expected github-tools in output file")
	}
	if _, exists := servers["web-api"]; !exists {
		t.Error("expected web-api in output file")
	}
}

func TestMCPExportNoServers(t *testing.T) {
	resetMCPFlags(t)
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
	mcpExportCmd.SetErr(errBuf)
	mcpExportCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"mcp", "export"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export with no servers failed: %v", err)
	}

	// Should print message about no servers
	errOutput := errBuf.String()
	stdOutput := buf.String()
	output := errOutput + stdOutput
	if !strings.Contains(output, "No MCP servers found") {
		t.Errorf("expected 'No MCP servers found' message, got stdout:\n%s\nstderr:\n%s", stdOutput, errOutput)
	}
}

func TestMCPListEmpty(t *testing.T) {
	resetMCPFlags(t)
	// Empty plugins dir and config dir (no user servers)
	pluginsDir := t.TempDir()
	configDir := t.TempDir()
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list with no servers failed: %v", err)
	}

	// Plain output should be empty or show no servers message
	output := buf.String()
	// In non-TTY mode, empty server list produces no output
	// The output should not contain any server names
	if strings.Contains(output, "github-tools") {
		t.Errorf("expected no servers in output, got:\n%s", output)
	}
}

func TestMCPExportFilterByName(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"mcp", "export", "--name", "github-tools"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export --name failed: %v", err)
	}

	output := buf.String()

	// Parse JSON to verify
	var result mcpExportJSON
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	// Should only have github-tools
	if len(result.MCPServers) != 1 {
		t.Errorf("expected 1 server, got %d", len(result.MCPServers))
	}
	if _, exists := result.MCPServers["github-tools"]; !exists {
		t.Error("expected github-tools in output")
	}
	if _, exists := result.MCPServers["web-api"]; exists {
		t.Error("expected web-api NOT in output")
	}
}

func TestMCPExportFilterByMultipleNames(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir, configDir := setupMCPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"mcp", "export", "--name", "github-tools", "--name", "my-local-server"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export --name (multiple) failed: %v", err)
	}

	output := buf.String()

	// Parse JSON to verify
	var result mcpExportJSON
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	// Should have exactly 2 servers
	if len(result.MCPServers) != 2 {
		t.Errorf("expected 2 servers, got %d", len(result.MCPServers))
	}
	if _, exists := result.MCPServers["github-tools"]; !exists {
		t.Error("expected github-tools in output")
	}
	if _, exists := result.MCPServers["my-local-server"]; !exists {
		t.Error("expected my-local-server in output")
	}
	if _, exists := result.MCPServers["web-api"]; exists {
		t.Error("expected web-api NOT in output")
	}
}

func TestMCPExportFilterByNameNotFound(t *testing.T) {
	resetMCPFlags(t)
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	// Set stderr on subcommand too (Cobra doesn't propagate to subcommands)
	mcpExportCmd.SetErr(errBuf)
	mcpExportCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"mcp", "export", "--name", "nonexistent-server"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export --name (not found) failed: %v", err)
	}

	// Should print no servers found message
	errOutput := errBuf.String()
	stdOutput := buf.String()
	output := errOutput + stdOutput
	if !strings.Contains(output, "No MCP servers found") {
		t.Errorf("expected 'No MCP servers found' message, got stdout:\n%s\nstderr:\n%s", stdOutput, errOutput)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"empty", "", nil},
		{"whitespace only", "   ", nil},
		{"single arg", "foo", []string{"foo"}},
		{"multiple args", "foo bar baz", []string{"foo", "bar", "baz"}},
		{"extra whitespace", "  foo   bar  ", []string{"foo", "bar"}},
		{"with flags", "-y @modelcontextprotocol/server-github", []string{"-y", "@modelcontextprotocol/server-github"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseArgs(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d args, got %d: %v", len(tt.expected), len(result), result)
				return
			}
			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("arg %d: expected %q, got %q", i, tt.expected[i], v)
				}
			}
		})
	}
}

func TestParseKeyValuePairs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]string
	}{
		{"empty", "", nil},
		{"whitespace only", "   \n   ", nil},
		{"single pair", "KEY=value", map[string]string{"KEY": "value"}},
		{"multiple pairs", "KEY1=val1\nKEY2=val2", map[string]string{"KEY1": "val1", "KEY2": "val2"}},
		{"with empty lines", "KEY1=val1\n\nKEY2=val2\n", map[string]string{"KEY1": "val1", "KEY2": "val2"}},
		{"value with equals", "URL=https://example.com?a=b", map[string]string{"URL": "https://example.com?a=b"}},
		{"trimmed whitespace", "  KEY = value  ", map[string]string{"KEY": "value"}},
		{"no value", "KEY=", map[string]string{"KEY": ""}},
		{"invalid line skipped", "invalid\nKEY=value", map[string]string{"KEY": "value"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseKeyValuePairs(tt.input)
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

func TestParseKeyValueSlice(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected map[string]string
	}{
		{"empty", nil, nil},
		{"empty slice", []string{}, nil},
		{"single pair", []string{"KEY=value"}, map[string]string{"KEY": "value"}},
		{"multiple pairs", []string{"KEY1=val1", "KEY2=val2"}, map[string]string{"KEY1": "val1", "KEY2": "val2"}},
		{"value with equals", []string{"URL=https://example.com?a=b"}, map[string]string{"URL": "https://example.com?a=b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseKeyValueSlice(tt.input)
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

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expectErr bool
	}{
		{"valid http", "http://example.com", false},
		{"valid https", "https://example.com", false},
		{"https with path", "https://api.example.com/mcp", false},
		{"empty", "", true},
		{"no scheme", "example.com", true},
		{"ftp scheme", "ftp://example.com", true},
		{"no host", "http://", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateURL(tt.input)
			if tt.expectErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("expected no error, got: %v", err)
			}
		})
	}
}
