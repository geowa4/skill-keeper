package bundle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func TestLoadBundle(t *testing.T) {
	dir := t.TempDir()
	content := `name: test-bundle
description: A test bundle
skills:
  - repo-one/skills/skill-a
  - repo-two/skills/skill-b
`
	if err := os.WriteFile(filepath.Join(dir, "test-bundle.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := Load(dir, "test-bundle")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if b.Name != "test-bundle" {
		t.Errorf("Name = %q, want %q", b.Name, "test-bundle")
	}
	if b.Description != "A test bundle" {
		t.Errorf("Description = %q, want %q", b.Description, "A test bundle")
	}
	if len(b.Skills) != 2 {
		t.Fatalf("Skills count = %d, want 2", len(b.Skills))
	}
	if b.Skills[0] != "repo-one/skills/skill-a" {
		t.Errorf("Skills[0] = %q, want %q", b.Skills[0], "repo-one/skills/skill-a")
	}
}

func TestLoadBundleNotFound(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir, "nonexistent")
	if err == nil {
		t.Error("expected error for missing bundle")
	}
}

func TestListBundles(t *testing.T) {
	dir := t.TempDir()

	bundles := []struct {
		name    string
		content string
	}{
		{
			name: "bundle-a.yaml",
			content: `name: bundle-a
description: First bundle
skills:
  - repo/skills/s1
`,
		},
		{
			name: "bundle-b.yaml",
			content: `name: bundle-b
description: Second bundle
skills:
  - repo/skills/s2
  - repo/skills/s3
`,
		},
	}

	for _, b := range bundles {
		if err := os.WriteFile(filepath.Join(dir, b.name), []byte(b.content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Also create a non-yaml file that should be skipped
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not a bundle"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := List(dir)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}

	if len(result) != 2 {
		t.Fatalf("List() count = %d, want 2", len(result))
	}
}

func TestListBundlesEmptyDir(t *testing.T) {
	dir := t.TempDir()
	result, err := List(dir)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("List() count = %d, want 0", len(result))
	}
}

func TestListBundlesNonexistentDir(t *testing.T) {
	result, err := List("/nonexistent/path/bundles")
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}
	if result != nil {
		t.Errorf("List() = %v, want nil", result)
	}
}

func TestSaveBundle(t *testing.T) {
	dir := t.TempDir()
	b := Bundle{
		Name:        "my-bundle",
		Description: "A saved bundle",
		Skills:      []string{"repo/skills/a", "repo/skills/b"},
	}

	if err := Save(dir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Verify file exists
	path := filepath.Join(dir, "my-bundle.yaml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("bundle file not created")
	}

	// Verify we can load it back
	loaded, err := Load(dir, "my-bundle")
	if err != nil {
		t.Fatalf("Load() after Save() error: %v", err)
	}
	if loaded.Name != b.Name {
		t.Errorf("Name = %q, want %q", loaded.Name, b.Name)
	}
	if loaded.Description != b.Description {
		t.Errorf("Description = %q, want %q", loaded.Description, b.Description)
	}
	if len(loaded.Skills) != 2 {
		t.Fatalf("Skills count = %d, want 2", len(loaded.Skills))
	}
}

func TestSaveBundleCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "bundles")
	b := Bundle{
		Name:        "test",
		Description: "test",
		Skills:      []string{"repo/skills/a"},
	}

	if err := Save(dir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "test.yaml")); os.IsNotExist(err) {
		t.Fatal("bundle file not created in nested dir")
	}
}

func TestResolveSkillPaths(t *testing.T) {
	b := Bundle{
		Skills: []string{
			"anthropics-skills/skills/pdf",
			"my-repo/skills/custom",
		},
	}

	paths := ResolveSkillPaths(b, "/home/user/.local/share/skill-keeper/plugins")

	if len(paths) != 2 {
		t.Fatalf("paths count = %d, want 2", len(paths))
	}
	expected0 := "/home/user/.local/share/skill-keeper/plugins/anthropics-skills/skills/pdf"
	if paths[0] != expected0 {
		t.Errorf("paths[0] = %q, want %q", paths[0], expected0)
	}
	expected1 := "/home/user/.local/share/skill-keeper/plugins/my-repo/skills/custom"
	if paths[1] != expected1 {
		t.Errorf("paths[1] = %q, want %q", paths[1], expected1)
	}
}

func TestSkillName(t *testing.T) {
	tests := []struct {
		ref  string
		want string
	}{
		{"anthropics-skills/skills/pdf", "pdf"},
		{"repo/skills/my-skill", "my-skill"},
		{"simple", "simple"},
	}

	for _, tt := range tests {
		got := SkillName(tt.ref)
		if got != tt.want {
			t.Errorf("SkillName(%q) = %q, want %q", tt.ref, got, tt.want)
		}
	}
}

func TestResolveCommandPaths(t *testing.T) {
	b := Bundle{
		Commands: []string{
			"anthropics-skills/commands/review.md",
			"my-repo/commands/custom.md",
		},
	}

	paths := ResolveCommandPaths(b, "/home/user/.local/share/skill-keeper/plugins")

	if len(paths) != 2 {
		t.Fatalf("paths count = %d, want 2", len(paths))
	}
	expected0 := "/home/user/.local/share/skill-keeper/plugins/anthropics-skills/commands/review.md"
	if paths[0] != expected0 {
		t.Errorf("paths[0] = %q, want %q", paths[0], expected0)
	}
	expected1 := "/home/user/.local/share/skill-keeper/plugins/my-repo/commands/custom.md"
	if paths[1] != expected1 {
		t.Errorf("paths[1] = %q, want %q", paths[1], expected1)
	}
}

func TestCommandName(t *testing.T) {
	tests := []struct {
		ref  string
		want string
	}{
		{"anthropics-skills/commands/review.md", "review"},
		{"repo/commands/my-command.md", "my-command"},
		{"simple.md", "simple"},
	}

	for _, tt := range tests {
		got := CommandName(tt.ref)
		if got != tt.want {
			t.Errorf("CommandName(%q) = %q, want %q", tt.ref, got, tt.want)
		}
	}
}

func TestLoadBundleWithCommands(t *testing.T) {
	dir := t.TempDir()
	content := `name: full-bundle
description: A bundle with skills and commands
skills:
  - repo-one/skills/skill-a
commands:
  - repo-one/commands/cmd-a.md
  - repo-two/commands/cmd-b.md
`
	if err := os.WriteFile(filepath.Join(dir, "full-bundle.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := Load(dir, "full-bundle")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if b.Name != "full-bundle" {
		t.Errorf("Name = %q, want %q", b.Name, "full-bundle")
	}
	if len(b.Skills) != 1 {
		t.Fatalf("Skills count = %d, want 1", len(b.Skills))
	}
	if len(b.Commands) != 2 {
		t.Fatalf("Commands count = %d, want 2", len(b.Commands))
	}
	if b.Commands[0] != "repo-one/commands/cmd-a.md" {
		t.Errorf("Commands[0] = %q, want %q", b.Commands[0], "repo-one/commands/cmd-a.md")
	}
	if b.Commands[1] != "repo-two/commands/cmd-b.md" {
		t.Errorf("Commands[1] = %q, want %q", b.Commands[1], "repo-two/commands/cmd-b.md")
	}
}

func TestSaveBundleWithCommands(t *testing.T) {
	dir := t.TempDir()
	b := Bundle{
		Name:        "mixed-bundle",
		Description: "A bundle with both skills and commands",
		Skills:      []string{"repo/skills/a"},
		Commands:    []string{"repo/commands/x.md", "repo/commands/y.md"},
	}

	if err := Save(dir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Verify we can load it back with commands intact
	loaded, err := Load(dir, "mixed-bundle")
	if err != nil {
		t.Fatalf("Load() after Save() error: %v", err)
	}
	if len(loaded.Skills) != 1 {
		t.Fatalf("Skills count = %d, want 1", len(loaded.Skills))
	}
	if len(loaded.Commands) != 2 {
		t.Fatalf("Commands count = %d, want 2", len(loaded.Commands))
	}
	if loaded.Commands[0] != "repo/commands/x.md" {
		t.Errorf("Commands[0] = %q, want %q", loaded.Commands[0], "repo/commands/x.md")
	}
}

func TestSaveBundleOmitsEmptyCommands(t *testing.T) {
	dir := t.TempDir()
	b := Bundle{
		Name:        "skills-only",
		Description: "A bundle with only skills",
		Skills:      []string{"repo/skills/a"},
		Commands:    []string{}, // Empty commands should be omitted in YAML
	}

	if err := Save(dir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Read raw file content to verify commands field is omitted
	data, err := os.ReadFile(filepath.Join(dir, "skills-only.yaml"))
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}

	content := string(data)
	// The omitempty tag should prevent "commands: []" from appearing
	if containsStr(content, "commands:") {
		t.Error("expected commands field to be omitted when empty, but found it in YAML")
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && contains(s, substr)
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestLoadBundleWithMCPServers(t *testing.T) {
	dir := t.TempDir()
	content := `name: mcp-bundle
description: A bundle with MCP servers
skills:
  - repo-one/skills/skill-a
mcpServers:
  - github-tools
  - slack-bot
`
	if err := os.WriteFile(filepath.Join(dir, "mcp-bundle.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := Load(dir, "mcp-bundle")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if b.Name != "mcp-bundle" {
		t.Errorf("Name = %q, want %q", b.Name, "mcp-bundle")
	}
	if len(b.Skills) != 1 {
		t.Fatalf("Skills count = %d, want 1", len(b.Skills))
	}
	if len(b.MCPServers) != 2 {
		t.Fatalf("MCPServers count = %d, want 2", len(b.MCPServers))
	}
	if b.MCPServers[0] != "github-tools" {
		t.Errorf("MCPServers[0] = %q, want %q", b.MCPServers[0], "github-tools")
	}
	if b.MCPServers[1] != "slack-bot" {
		t.Errorf("MCPServers[1] = %q, want %q", b.MCPServers[1], "slack-bot")
	}
}

func TestSaveBundleWithMCPServers(t *testing.T) {
	dir := t.TempDir()
	b := Bundle{
		Name:        "full-bundle",
		Description: "A bundle with skills, commands, and MCP servers",
		Skills:      []string{"repo/skills/a"},
		Commands:    []string{"repo/commands/x.md"},
		MCPServers:  []string{"my-api", "local-tool"},
	}

	if err := Save(dir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Verify we can load it back with MCP servers intact
	loaded, err := Load(dir, "full-bundle")
	if err != nil {
		t.Fatalf("Load() after Save() error: %v", err)
	}
	if len(loaded.Skills) != 1 {
		t.Fatalf("Skills count = %d, want 1", len(loaded.Skills))
	}
	if len(loaded.Commands) != 1 {
		t.Fatalf("Commands count = %d, want 1", len(loaded.Commands))
	}
	if len(loaded.MCPServers) != 2 {
		t.Fatalf("MCPServers count = %d, want 2", len(loaded.MCPServers))
	}
	if loaded.MCPServers[0] != "my-api" {
		t.Errorf("MCPServers[0] = %q, want %q", loaded.MCPServers[0], "my-api")
	}
	if loaded.MCPServers[1] != "local-tool" {
		t.Errorf("MCPServers[1] = %q, want %q", loaded.MCPServers[1], "local-tool")
	}
}

func TestSaveBundleOmitsEmptyMCPServers(t *testing.T) {
	dir := t.TempDir()
	b := Bundle{
		Name:        "skills-only",
		Description: "A bundle with only skills",
		Skills:      []string{"repo/skills/a"},
		MCPServers:  []string{}, // Empty MCP servers should be omitted in YAML
	}

	if err := Save(dir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Read raw file content to verify mcpServers field is omitted
	data, err := os.ReadFile(filepath.Join(dir, "skills-only.yaml"))
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}

	content := string(data)
	// The omitempty tag should prevent "mcpServers: []" from appearing
	if containsStr(content, "mcpServers:") {
		t.Error("expected mcpServers field to be omitted when empty, but found it in YAML")
	}
}

func TestResolveMCPServers(t *testing.T) {
	allServers := []plugin.MCPServer{
		{Name: "github-tools", Type: plugin.MCPServerTypeHTTP, URL: "https://github.example.com/mcp"},
		{Name: "slack-bot", Type: plugin.MCPServerTypeStdio, Command: "slack-mcp"},
		{Name: "unused-server", Type: plugin.MCPServerTypeSSE, URL: "https://unused.example.com/sse"},
	}

	b := Bundle{
		Name:       "test-bundle",
		MCPServers: []string{"github-tools", "slack-bot"},
	}

	result := ResolveMCPServers(b, allServers)

	if len(result) != 2 {
		t.Fatalf("ResolveMCPServers() count = %d, want 2", len(result))
	}

	// Check that the correct servers were returned
	names := make(map[string]bool)
	for _, s := range result {
		names[s.Name] = true
	}
	if !names["github-tools"] {
		t.Error("expected github-tools in result")
	}
	if !names["slack-bot"] {
		t.Error("expected slack-bot in result")
	}
	if names["unused-server"] {
		t.Error("did not expect unused-server in result")
	}
}

func TestResolveMCPServersEmpty(t *testing.T) {
	allServers := []plugin.MCPServer{
		{Name: "github-tools", Type: plugin.MCPServerTypeHTTP, URL: "https://github.example.com/mcp"},
	}

	b := Bundle{
		Name:       "test-bundle",
		MCPServers: []string{}, // Empty
	}

	result := ResolveMCPServers(b, allServers)

	if result != nil {
		t.Errorf("ResolveMCPServers() with empty bundle = %v, want nil", result)
	}
}

func TestResolveMCPServersNoMatch(t *testing.T) {
	allServers := []plugin.MCPServer{
		{Name: "github-tools", Type: plugin.MCPServerTypeHTTP, URL: "https://github.example.com/mcp"},
	}

	b := Bundle{
		Name:       "test-bundle",
		MCPServers: []string{"nonexistent-server"},
	}

	result := ResolveMCPServers(b, allServers)

	if len(result) != 0 {
		t.Errorf("ResolveMCPServers() with no match count = %d, want 0", len(result))
	}
}

func TestResolveMCPServersPartialMatch(t *testing.T) {
	allServers := []plugin.MCPServer{
		{Name: "github-tools", Type: plugin.MCPServerTypeHTTP, URL: "https://github.example.com/mcp"},
		{Name: "slack-bot", Type: plugin.MCPServerTypeStdio, Command: "slack-mcp"},
	}

	b := Bundle{
		Name:       "test-bundle",
		MCPServers: []string{"github-tools", "nonexistent-server"},
	}

	result := ResolveMCPServers(b, allServers)

	if len(result) != 1 {
		t.Fatalf("ResolveMCPServers() count = %d, want 1", len(result))
	}
	if result[0].Name != "github-tools" {
		t.Errorf("result[0].Name = %q, want %q", result[0].Name, "github-tools")
	}
}

func TestResolveMCPServersPreservesOrder(t *testing.T) {
	allServers := []plugin.MCPServer{
		{Name: "server-c", Type: plugin.MCPServerTypeHTTP, URL: "https://c.example.com"},
		{Name: "server-a", Type: plugin.MCPServerTypeHTTP, URL: "https://a.example.com"},
		{Name: "server-b", Type: plugin.MCPServerTypeHTTP, URL: "https://b.example.com"},
	}

	b := Bundle{
		Name:       "test-bundle",
		MCPServers: []string{"server-b", "server-a", "server-c"},
	}

	result := ResolveMCPServers(b, allServers)

	if len(result) != 3 {
		t.Fatalf("ResolveMCPServers() count = %d, want 3", len(result))
	}
	// Should preserve the order from the bundle
	if result[0].Name != "server-b" {
		t.Errorf("result[0].Name = %q, want %q", result[0].Name, "server-b")
	}
	if result[1].Name != "server-a" {
		t.Errorf("result[1].Name = %q, want %q", result[1].Name, "server-a")
	}
	if result[2].Name != "server-c" {
		t.Errorf("result[2].Name = %q, want %q", result[2].Name, "server-c")
	}
}
