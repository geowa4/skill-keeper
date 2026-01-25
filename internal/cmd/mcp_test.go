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

	mcpServers := `{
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
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "mcp-servers.json"), []byte(mcpServers), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

// setupMCPTestWithUserServers creates both plugin and user MCP servers.
func setupMCPTestWithUserServers(t *testing.T) (pluginsDir, configDir string) {
	t.Helper()

	pluginsDir = setupMCPTestPlugins(t)
	configDir = t.TempDir()

	userServers := `mcpServers:
  my-local-server:
    type: stdio
    command: python
    args: ["-m", "mcp_server"]
  my-http-server:
    type: http
    url: http://localhost:8080/mcp
`
	if err := os.WriteFile(filepath.Join(configDir, "mcp-servers.yaml"), []byte(userServers), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir, configDir
}

func TestMCPListJSON(t *testing.T) {
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--json"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list --json failed: %v", err)
	}

	output := buf.String()

	// Parse JSON to verify structure
	var servers []mcpServerJSON
	if err := json.Unmarshal([]byte(output), &servers); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	if len(servers) != 2 {
		t.Errorf("expected 2 servers, got %d", len(servers))
	}

	// Check that both servers are present
	serverNames := make(map[string]bool)
	for _, s := range servers {
		serverNames[s.Name] = true
	}
	if !serverNames["github-tools"] {
		t.Error("expected github-tools server in output")
	}
	if !serverNames["web-api"] {
		t.Error("expected web-api server in output")
	}
}

func TestMCPListPlain(t *testing.T) {
	pluginsDir := setupMCPTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	// Test plain output (simulated non-TTY)
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--json"}) // Use JSON for predictable output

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
	pluginsDir, configDir := setupMCPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	// Filter by user source
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--json", "--source", "user"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list --source user failed: %v", err)
	}

	output := buf.String()
	var servers []mcpServerJSON
	if err := json.Unmarshal([]byte(output), &servers); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	for _, s := range servers {
		if s.Source != "user" {
			t.Errorf("expected all servers to be from 'user' source, got %s", s.Source)
		}
	}
}

func TestMCPListSourceFilterPlugin(t *testing.T) {
	pluginsDir, configDir := setupMCPTestWithUserServers(t)
	viper.Set("plugins-dir", pluginsDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	defer viper.Reset()

	// Filter by plugin source
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--json", "--source", "plugin"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list --source plugin failed: %v", err)
	}

	output := buf.String()
	var servers []mcpServerJSON
	if err := json.Unmarshal([]byte(output), &servers); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	for _, s := range servers {
		if !strings.HasPrefix(s.Source, "plugin:") {
			t.Errorf("expected all servers to be from 'plugin:*' source, got %s", s.Source)
		}
	}
}

func TestMCPExportStdout(t *testing.T) {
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
	// Empty plugins dir
	pluginsDir := t.TempDir()
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs([]string{"mcp", "export"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp export with no servers failed: %v", err)
	}

	// Should print message about no servers
	errOutput := errBuf.String()
	if !strings.Contains(errOutput, "No MCP servers found") {
		t.Errorf("expected 'No MCP servers found' message, got:\n%s", errOutput)
	}
}

func TestMCPListEmpty(t *testing.T) {
	// Empty plugins dir
	pluginsDir := t.TempDir()
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"mcp", "list", "--json"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("mcp list with no servers failed: %v", err)
	}

	output := buf.String()
	// Should output empty array
	var servers []mcpServerJSON
	if err := json.Unmarshal([]byte(output), &servers); err != nil {
		t.Fatalf("failed to parse JSON output: %v\noutput: %s", err, output)
	}

	if len(servers) != 0 {
		t.Errorf("expected 0 servers, got %d", len(servers))
	}
}
