package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func setupLinkTestPluginsWithCommands(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
		filepath.Join(repoPath, "skills", "docx"),
		filepath.Join(repoPath, "skills", "commands"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "test-plugin",
				"description": "Test plugin",
				"source": "./skills",
				"skills": ["./pdf", "./docx"]
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "docx", "SKILL.md"), []byte("# DOCX\n\nDOCX tools"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "commands", "review.md"), []byte("# Review Command\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "commands", "test.md"), []byte("# Test Command\n\nRun tests"), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestFindCommandMatches_UniqueMatch(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}
	if matches[0].Name != "review" {
		t.Errorf("expected 'review', got '%s'", matches[0].Name)
	}
	if matches[0].RepoName != "test-repo" {
		t.Errorf("expected repo 'test-repo', got '%s'", matches[0].RepoName)
	}
}

func TestFindCommandMatches_NoMatch(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findCommandMatches(repos, "nonexistent", "")
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(matches))
	}
}

func TestFindCommandMatches_MultipleMatches(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)

	// Add second repo with same command name
	repoPath2 := filepath.Join(pluginsDir, "other-repo")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "other-source", "commands"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./other-source", "skills": []}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath2, "other-source", "commands", "review.md"), []byte("# Review\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
}

func TestFindCommandMatches_RepoFilter(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)

	// Add second repo with same command name
	repoPath2 := filepath.Join(pluginsDir, "other-repo")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "other-source", "commands"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./other-source", "skills": []}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath2, "other-source", "commands", "review.md"), []byte("# Review\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findCommandMatches(repos, "review", "test-repo")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match with repo filter, got %d", len(matches))
	}
	if matches[0].RepoName != "test-repo" {
		t.Errorf("expected repo 'test-repo', got '%s'", matches[0].RepoName)
	}
}

func TestAmbiguousCommandError(t *testing.T) {
	matches := []plugin.Command{
		{Name: "review", Path: "/a/commands/review.md", RepoName: "repo-a"},
		{Name: "review", Path: "/b/commands/review.md", RepoName: "repo-b"},
	}

	err := ambiguousCommandError("review", matches)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	if !contains(msg, "Multiple commands named 'review' found:") {
		t.Errorf("expected ambiguity message, got: %s", msg)
	}
	if !contains(msg, "repo-a") {
		t.Errorf("expected repo-a in message, got: %s", msg)
	}
	if !contains(msg, "repo-b") {
		t.Errorf("expected repo-b in message, got: %s", msg)
	}
	if !contains(msg, "--repo") {
		t.Errorf("expected --repo hint in message, got: %s", msg)
	}
}

func TestRunLinkNonInteractive_SingleSkill(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf"}, nil, nil, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	linkPath := filepath.Join(linkDir, "pdf")
	if _, err := os.Readlink(linkPath); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}
}

func TestRunLinkNonInteractive_SingleCommand(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, []string{"review"}, nil, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify command was linked
	linkPath := filepath.Join(commandsLinkDir, "review.md")
	if _, err := os.Readlink(linkPath); err != nil {
		t.Errorf("expected command link to exist, got error: %v", err)
	}
}

func TestRunLinkNonInteractive_MultipleSkillsAndCommands(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf", "docx"}, []string{"review", "test"}, nil, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skills were linked
	for _, skillName := range []string{"pdf", "docx"} {
		linkPath := filepath.Join(linkDir, skillName)
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected skill link for %s to exist, got error: %v", skillName, err)
		}
	}

	// Verify commands were linked
	for _, cmdName := range []string{"review", "test"} {
		linkPath := filepath.Join(commandsLinkDir, cmdName+".md")
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected command link for %s to exist, got error: %v", cmdName, err)
		}
	}
}

func TestRunLinkNonInteractive_Plugin(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, nil, "test-plugin", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify all skills from plugin were linked
	for _, skillName := range []string{"pdf", "docx"} {
		linkPath := filepath.Join(linkDir, skillName)
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected skill link for %s to exist, got error: %v", skillName, err)
		}
	}

	// Verify all commands from plugin were linked
	for _, cmdName := range []string{"review", "test"} {
		linkPath := filepath.Join(commandsLinkDir, cmdName+".md")
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected command link for %s to exist, got error: %v", cmdName, err)
		}
	}
}

func TestRunLinkNonInteractive_PluginNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, nil, "nonexistent", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent plugin, got nil")
	}
	if !contains(err.Error(), "plugin 'nonexistent' not found") {
		t.Errorf("expected 'plugin not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_SkillNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"nonexistent"}, nil, nil, nil, nil, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent skill, got nil")
	}
	if !contains(err.Error(), "skill 'nonexistent' not found") {
		t.Errorf("expected 'skill not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_CommandNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, []string{"nonexistent"}, nil, nil, nil, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent command, got nil")
	}
	if !contains(err.Error(), "command 'nonexistent' not found") {
		t.Errorf("expected 'command not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_DryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithCommands(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf"}, []string{"review"}, nil, nil, nil, nil, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify nothing was actually linked
	linkPath := filepath.Join(linkDir, "pdf")
	if _, err := os.Stat(linkPath); err == nil {
		t.Error("expected no skill link in dry-run mode")
	}
	cmdLinkPath := filepath.Join(commandsLinkDir, "review.md")
	if _, err := os.Stat(cmdLinkPath); err == nil {
		t.Error("expected no command link in dry-run mode")
	}
}

// setupLinkTestPluginsWithMCP creates a test plugins directory with MCP servers
func setupLinkTestPluginsWithMCP(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": []
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	pluginJSON := `{
		"mcpServers": {
			"github-tools": {
				"type": "http",
				"url": "https://api.github.com/mcp"
			},
			"local-server": {
				"type": "stdio",
				"command": "node",
				"args": ["server.js"]
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestRunLinkNonInteractive_SingleMCPServer(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, []string{"github-tools"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was created
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}

	// Verify content includes the server
	content := string(data)
	if !contains(content, "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools', got: %s", content)
	}
	if !contains(content, "https://api.github.com/mcp") {
		t.Errorf("expected .mcp.json to contain server URL, got: %s", content)
	}
}

func TestRunLinkNonInteractive_MultipleMCPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, []string{"github-tools", "local-server"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was created with both servers
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}

	content := string(data)
	if !contains(content, "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools', got: %s", content)
	}
	if !contains(content, "local-server") {
		t.Errorf("expected .mcp.json to contain 'local-server', got: %s", content)
	}
}

func TestRunLinkNonInteractive_MCPServerNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, []string{"nonexistent"}, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent MCP server, got nil")
	}
	if !contains(err.Error(), "MCP server 'nonexistent' not found") {
		t.Errorf("expected 'MCP server not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_MCPServerDryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, []string{"github-tools"}, nil, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was NOT created in dry-run mode
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	if _, err := os.Stat(mcpPath); err == nil {
		t.Error("expected no .mcp.json in dry-run mode")
	}
}

func TestRunLinkNonInteractive_MixedSkillsCommandsMCP(t *testing.T) {
	// Setup plugins with both skills/commands and MCP servers
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
		filepath.Join(repoPath, "skills", "commands"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "test-plugin", "description": "Test", "source": "./skills", "skills": ["./pdf"]}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "commands", "review.md"), []byte("# Review\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}

	pluginJSON := `{"mcpServers": {"github-tools": {"type": "http", "url": "https://api.github.com/mcp"}}}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf"}, []string{"review"}, nil, nil, []string{"github-tools"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify command was linked
	if _, err := os.Readlink(filepath.Join(commandsLinkDir, "review.md")); err != nil {
		t.Errorf("expected command link to exist, got error: %v", err)
	}

	// Verify .mcp.json was created
	data, err := os.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}
	if !contains(string(data), "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools'")
	}
}

func TestFindMCPServerByName(t *testing.T) {
	servers := []plugin.MCPServer{
		{Name: "server1", Type: plugin.MCPServerTypeHTTP, URL: "http://example.com"},
		{Name: "server2", Type: plugin.MCPServerTypeStdio, Command: "node"},
	}

	// Test found
	server, found := findMCPServerByName(servers, "server1")
	if !found {
		t.Error("expected to find server1")
	}
	if server.Name != "server1" {
		t.Errorf("expected name 'server1', got '%s'", server.Name)
	}

	// Test not found
	_, found = findMCPServerByName(servers, "nonexistent")
	if found {
		t.Error("expected not to find nonexistent server")
	}
}

func TestFindMCPServerByName_Empty(t *testing.T) {
	servers := []plugin.MCPServer{}

	_, found := findMCPServerByName(servers, "anything")
	if found {
		t.Error("expected not to find anything in empty list")
	}
}

// setupLinkTestPluginsWithMCPAndSkills creates a test plugins directory with both skills and MCP servers
func setupLinkTestPluginsWithMCPAndSkills(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
		filepath.Join(repoPath, "skills", "commands"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "test-plugin", "description": "Test", "source": "./skills", "skills": ["./pdf"]}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "commands", "review.md"), []byte("# Review\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}

	pluginJSON := `{
		"mcpServers": {
			"github-tools": {
				"type": "http",
				"url": "https://api.github.com/mcp"
			},
			"slack-bot": {
				"type": "stdio",
				"command": "slack-mcp",
				"args": ["--token", "xxx"]
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestRunLinkNonInteractive_BundleWithMCPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with MCP servers
	bundleContent := `name: test-bundle
description: Test bundle with MCP servers
skills:
  - test-repo/skills/pdf
mcpServers:
  - github-tools
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "test-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"test-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify .mcp.json was created with the bundle's MCP server
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools', got: %s", content)
	}
}

func TestRunLinkNonInteractive_BundleWithMultipleMCPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with multiple MCP servers
	bundleContent := `name: multi-mcp-bundle
description: Bundle with multiple MCP servers
skills: []
mcpServers:
  - github-tools
  - slack-bot
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "multi-mcp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"multi-mcp-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was created with both MCP servers
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools', got: %s", content)
	}
	if !contains(content, "slack-bot") {
		t.Errorf("expected .mcp.json to contain 'slack-bot', got: %s", content)
	}
}

func TestRunLinkNonInteractive_BundleMCPServerNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with a nonexistent MCP server
	bundleContent := `name: bad-mcp-bundle
description: Bundle with nonexistent MCP server
skills: []
mcpServers:
  - nonexistent-server
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "bad-mcp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"bad-mcp-bundle"}, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent MCP server in bundle, got nil")
	}
	if !contains(err.Error(), "MCP server 'nonexistent-server' not found") {
		t.Errorf("expected 'MCP server not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_BundleOnlyMCPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with ONLY MCP servers (no skills/commands)
	bundleContent := `name: mcp-only-bundle
description: Bundle with only MCP servers
mcpServers:
  - github-tools
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "mcp-only-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"mcp-only-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was created
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}
	if !contains(string(data), "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools'")
	}
}

func TestRunLinkNonInteractive_BundleMCPWithExplicitMCP(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with one MCP server
	bundleContent := `name: partial-mcp-bundle
description: Bundle with one MCP server
mcpServers:
  - github-tools
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "partial-mcp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Link both bundle and explicit --mcp flag
	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, []string{"slack-bot"}, nil, []string{"partial-mcp-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was created with both servers
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools' from bundle, got: %s", content)
	}
	if !contains(content, "slack-bot") {
		t.Errorf("expected .mcp.json to contain 'slack-bot' from --mcp flag, got: %s", content)
	}
}

func TestRunLinkNonInteractive_BundleMCPDuplicateWithExplicitMCP(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with github-tools
	bundleContent := `name: dup-mcp-bundle
description: Bundle with github-tools
mcpServers:
  - github-tools
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "dup-mcp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Link same MCP server via both bundle and explicit --mcp flag (should dedupe)
	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, []string{"github-tools"}, nil, []string{"dup-mcp-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was created (no error from duplicate)
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	data, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("expected .mcp.json to exist, got error: %v", err)
	}
	if !contains(string(data), "github-tools") {
		t.Errorf("expected .mcp.json to contain 'github-tools'")
	}
}

func TestRunLinkNonInteractive_BundleMCPDryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithMCPAndSkills(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with MCP servers
	bundleContent := `name: dryrun-bundle
description: Bundle for dry-run test
mcpServers:
  - github-tools
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "dryrun-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"dryrun-bundle"}, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .mcp.json was NOT created in dry-run mode
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	if _, err := os.Stat(mcpPath); err == nil {
		t.Error("expected no .mcp.json in dry-run mode")
	}
}

// --- Agent Tests ---

func setupLinkTestPluginsWithAgents(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
		filepath.Join(repoPath, "skills", "agents"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "test-plugin",
				"description": "Test plugin",
				"source": "./skills",
				"skills": ["./pdf"]
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "agents", "researcher.md"), []byte("---\ndescription: Research and analyze topics\n---\n# Researcher Agent"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "agents", "coder.md"), []byte("---\ndescription: Write and debug code\n---\n# Coder Agent"), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestFindAgentMatches_UniqueMatch(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findAgentMatches(repos, "researcher", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}
	if matches[0].Name != "researcher" {
		t.Errorf("expected 'researcher', got '%s'", matches[0].Name)
	}
	if matches[0].RepoName != "test-repo" {
		t.Errorf("expected repo 'test-repo', got '%s'", matches[0].RepoName)
	}
}

func TestFindAgentMatches_NoMatch(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findAgentMatches(repos, "nonexistent", "")
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(matches))
	}
}

func TestFindAgentMatches_MultipleMatches(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)

	// Add second repo with same agent name
	repoPath2 := filepath.Join(pluginsDir, "other-repo")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "other-source", "agents"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./other-source", "skills": []}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath2, "other-source", "agents", "researcher.md"), []byte("---\ndescription: Another researcher\n---\n# Researcher"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findAgentMatches(repos, "researcher", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
}

func TestFindAgentMatches_RepoFilter(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)

	// Add second repo with same agent name
	repoPath2 := filepath.Join(pluginsDir, "other-repo")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "other-source", "agents"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./other-source", "skills": []}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath2, "other-source", "agents", "researcher.md"), []byte("---\ndescription: Another researcher\n---\n# Researcher"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findAgentMatches(repos, "researcher", "test-repo")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match with repo filter, got %d", len(matches))
	}
	if matches[0].RepoName != "test-repo" {
		t.Errorf("expected repo 'test-repo', got '%s'", matches[0].RepoName)
	}
}

func TestAmbiguousAgentError(t *testing.T) {
	matches := []plugin.Agent{
		{Name: "researcher", Path: "/a/agents/researcher.md", RepoName: "repo-a"},
		{Name: "researcher", Path: "/b/agents/researcher.md", RepoName: "repo-b"},
	}

	err := ambiguousAgentError("researcher", matches)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	if !contains(msg, "Multiple agents named 'researcher' found:") {
		t.Errorf("expected ambiguity message, got: %s", msg)
	}
	if !contains(msg, "repo-a") {
		t.Errorf("expected repo-a in message, got: %s", msg)
	}
	if !contains(msg, "repo-b") {
		t.Errorf("expected repo-b in message, got: %s", msg)
	}
	if !contains(msg, "--repo") {
		t.Errorf("expected --repo hint in message, got: %s", msg)
	}
}

func TestRunLinkNonInteractive_SingleAgent(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, []string{"researcher"}, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify agent was linked
	linkPath := filepath.Join(agentsLinkDir, "researcher.md")
	if _, err := os.Readlink(linkPath); err != nil {
		t.Errorf("expected agent link to exist, got error: %v", err)
	}
}

func TestRunLinkNonInteractive_MultipleAgents(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, []string{"researcher", "coder"}, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify agents were linked
	for _, agentName := range []string{"researcher", "coder"} {
		linkPath := filepath.Join(agentsLinkDir, agentName+".md")
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected agent link for %s to exist, got error: %v", agentName, err)
		}
	}
}

func TestRunLinkNonInteractive_AgentNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, []string{"nonexistent"}, nil, nil, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent agent, got nil")
	}
	if !contains(err.Error(), "agent 'nonexistent' not found") {
		t.Errorf("expected 'agent not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_AgentDryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, []string{"researcher"}, nil, nil, nil, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify nothing was actually linked
	linkPath := filepath.Join(agentsLinkDir, "researcher.md")
	if _, err := os.Stat(linkPath); err == nil {
		t.Error("expected no agent link in dry-run mode")
	}
}

func TestRunLinkNonInteractive_MixedSkillsCommandsAgents(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)

	// Add a command to the existing test repo
	commandsDir := filepath.Join(pluginsDir, "test-repo", "skills", "commands")
	if err := os.MkdirAll(commandsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(commandsDir, "review.md"), []byte("# Review\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf"}, []string{"review"}, []string{"researcher"}, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify command was linked
	if _, err := os.Readlink(filepath.Join(commandsLinkDir, "review.md")); err != nil {
		t.Errorf("expected command link to exist, got error: %v", err)
	}

	// Verify agent was linked
	if _, err := os.Readlink(filepath.Join(agentsLinkDir, "researcher.md")); err != nil {
		t.Errorf("expected agent link to exist, got error: %v", err)
	}
}

func TestRunLinkNonInteractive_PluginWithAgents(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)

	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, nil, "test-plugin", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill from plugin was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify agents from plugin were linked
	for _, agentName := range []string{"researcher", "coder"} {
		linkPath := filepath.Join(agentsLinkDir, agentName+".md")
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected agent link for %s to exist, got error: %v", agentName, err)
		}
	}
}

func TestRunLinkNonInteractive_BundleWithAgents(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithAgents(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with agents
	bundleContent := `name: agent-bundle
description: Bundle with agents
skills:
  - test-repo/skills/pdf
agents:
  - test-repo/skills/agents/researcher.md
  - test-repo/skills/agents/coder.md
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "agent-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"agent-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify agents were linked
	for _, agentName := range []string{"researcher", "coder"} {
		linkPath := filepath.Join(agentsLinkDir, agentName+".md")
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("expected agent link for %s to exist, got error: %v", agentName, err)
		}
	}
}

// --- Hook Tests ---

func setupLinkTestPluginsWithHooks(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
		filepath.Join(repoPath, "hooks"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "test-plugin",
				"description": "Test plugin",
				"source": "./skills",
				"skills": ["./pdf"]
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
		t.Fatal(err)
	}

	hooksJSON := `{
		"description": "Test hooks for quality control",
		"hooks": {
			"PreToolUse": [
				{
					"matcher": "Bash",
					"hooks": [
						{"type": "command", "command": "echo 'pre-bash hook'", "timeout": 5}
					]
				}
			],
			"Stop": [
				{
					"hooks": [
						{"type": "command", "command": "./verify.sh", "timeout": 30}
					]
				}
			]
		}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, "hooks", "hooks.json"), []byte(hooksJSON), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestRunLinkNonInteractive_SingleHooksRepo(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, []string{"test-repo"}, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify settings.local.json was created
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("expected settings.local.json to exist, got error: %v", err)
	}

	// Verify content includes hooks
	content := string(data)
	if !contains(content, "PreToolUse") {
		t.Errorf("expected settings.local.json to contain 'PreToolUse', got: %s", content)
	}
	if !contains(content, "Stop") {
		t.Errorf("expected settings.local.json to contain 'Stop', got: %s", content)
	}
	if !contains(content, "Bash") {
		t.Errorf("expected settings.local.json to contain 'Bash' matcher, got: %s", content)
	}
}

func TestRunLinkNonInteractive_HooksSharedScope(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, []string{"test-repo"}, nil, nil, nil, "", "", "shared", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify settings.json was created (not settings.local.json)
	settingsPath := filepath.Join(hooksTargetDir, "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("expected settings.json to exist, got error: %v", err)
	}

	// Verify content includes hooks
	content := string(data)
	if !contains(content, "PreToolUse") {
		t.Errorf("expected settings.json to contain 'PreToolUse', got: %s", content)
	}

	// Verify settings.local.json was NOT created
	localSettingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	if _, err := os.Stat(localSettingsPath); err == nil {
		t.Error("expected settings.local.json to NOT exist when using shared scope")
	}
}

func TestRunLinkNonInteractive_HooksRepoNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, []string{"nonexistent-repo"}, nil, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent hooks repo, got nil")
	}
	if !contains(err.Error(), "hooks repository 'nonexistent-repo' not found") {
		t.Errorf("expected 'hooks repository not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_HooksDryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, []string{"test-repo"}, nil, nil, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify settings.local.json was NOT created in dry-run mode
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	if _, err := os.Stat(settingsPath); err == nil {
		t.Error("expected no settings.local.json in dry-run mode")
	}
}

func TestRunLinkNonInteractive_MixedSkillsAndHooks(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf"}, nil, nil, []string{"test-repo"}, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify settings.local.json was created with hooks
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("expected settings.local.json to exist, got error: %v", err)
	}
	if !contains(string(data), "PreToolUse") {
		t.Errorf("expected settings.local.json to contain 'PreToolUse'")
	}
}

func TestRunLinkNonInteractive_BundleWithHooks(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with hooks
	bundleContent := `name: hooks-bundle
description: Bundle with hooks
skills:
  - test-repo/skills/pdf
hooks:
  - test-repo
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "hooks-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"hooks-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify hooks were linked
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("expected settings.local.json to exist, got error: %v", err)
	}
	if !contains(string(data), "PreToolUse") {
		t.Errorf("expected settings.local.json to contain 'PreToolUse'")
	}
}

func TestRunLinkNonInteractive_BundleOnlyHooks(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with ONLY hooks (no skills/commands)
	bundleContent := `name: hooks-only-bundle
description: Bundle with only hooks
hooks:
  - test-repo
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "hooks-only-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"hooks-only-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify hooks were linked
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("expected settings.local.json to exist, got error: %v", err)
	}
	if !contains(string(data), "PreToolUse") {
		t.Errorf("expected settings.local.json to contain 'PreToolUse'")
	}
}

func TestRunLinkNonInteractive_BundleHooksWithExplicitHooks(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithHooks(t)

	// Add a second repo with different hooks
	repoPath2 := filepath.Join(pluginsDir, "other-repo")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "hooks"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	marketplace2 := `{"name": "other-repo", "owner": {"name": "Test", "email": "test@example.com"}, "plugins": []}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	hooksJSON2 := `{"hooks": {"PostToolUse": [{"hooks": [{"type": "command", "command": "echo 'post'"}]}]}}`
	if err := os.WriteFile(filepath.Join(repoPath2, "hooks", "hooks.json"), []byte(hooksJSON2), 0644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with test-repo hooks
	bundleContent := `name: partial-hooks-bundle
description: Bundle with one hooks repo
hooks:
  - test-repo
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "partial-hooks-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Link both bundle and explicit --hooks flag
	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, []string{"other-repo"}, nil, nil, []string{"partial-hooks-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify settings.local.json was created with hooks from both repos
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("expected settings.local.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "PreToolUse") {
		t.Errorf("expected settings.local.json to contain 'PreToolUse' from bundle, got: %s", content)
	}
	if !contains(content, "PostToolUse") {
		t.Errorf("expected settings.local.json to contain 'PostToolUse' from --hooks flag, got: %s", content)
	}
}

// --- LSP Server Tests ---

func setupLinkTestPluginsWithLSP(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-repo")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "test-plugin",
				"description": "Test plugin",
				"source": "./skills",
				"skills": ["./pdf"]
			}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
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

func TestRunLinkNonInteractive_SingleLSPServer(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, []string{"go"}, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .lsp.json was created
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	data, err := os.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("expected .lsp.json to exist, got error: %v", err)
	}

	// Verify content includes the server
	content := string(data)
	if !contains(content, "go") {
		t.Errorf("expected .lsp.json to contain 'go', got: %s", content)
	}
	if !contains(content, "gopls") {
		t.Errorf("expected .lsp.json to contain 'gopls', got: %s", content)
	}
}

func TestRunLinkNonInteractive_MultipleLSPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, []string{"go", "python"}, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .lsp.json was created with both servers
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	data, err := os.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("expected .lsp.json to exist, got error: %v", err)
	}

	content := string(data)
	if !contains(content, "go") {
		t.Errorf("expected .lsp.json to contain 'go', got: %s", content)
	}
	if !contains(content, "python") {
		t.Errorf("expected .lsp.json to contain 'python', got: %s", content)
	}
}

func TestRunLinkNonInteractive_LSPServerNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, []string{"nonexistent"}, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent LSP server, got nil")
	}
	if !contains(err.Error(), "LSP server 'nonexistent' not found") {
		t.Errorf("expected 'LSP server not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_LSPServerDryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, []string{"go"}, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .lsp.json was NOT created in dry-run mode
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	if _, err := os.Stat(lspPath); err == nil {
		t.Error("expected no .lsp.json in dry-run mode")
	}
}

func TestRunLinkNonInteractive_MixedSkillsCommandsLSP(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)

	// Add a command to the existing test repo
	commandsDir := filepath.Join(pluginsDir, "test-repo", "skills", "commands")
	if err := os.MkdirAll(commandsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(commandsDir, "review.md"), []byte("# Review\n\nReview code"), 0644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, []string{"pdf"}, []string{"review"}, nil, nil, nil, []string{"go"}, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify command was linked
	if _, err := os.Readlink(filepath.Join(commandsLinkDir, "review.md")); err != nil {
		t.Errorf("expected command link to exist, got error: %v", err)
	}

	// Verify .lsp.json was created
	data, err := os.ReadFile(filepath.Join(lspTargetDir, ".lsp.json"))
	if err != nil {
		t.Fatalf("expected .lsp.json to exist, got error: %v", err)
	}
	if !contains(string(data), "go") {
		t.Errorf("expected .lsp.json to contain 'go'")
	}
}

func TestRunLinkNonInteractive_BundleWithLSPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with LSP servers
	bundleContent := `name: lsp-bundle
description: Bundle with LSP servers
skills:
  - test-repo/skills/pdf
lspServers:
  - go
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "lsp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"lsp-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify skill was linked
	if _, err := os.Readlink(filepath.Join(linkDir, "pdf")); err != nil {
		t.Errorf("expected skill link to exist, got error: %v", err)
	}

	// Verify .lsp.json was created with the bundle's LSP server
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	data, err := os.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("expected .lsp.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "go") {
		t.Errorf("expected .lsp.json to contain 'go', got: %s", content)
	}
}

func TestRunLinkNonInteractive_BundleOnlyLSPServers(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with ONLY LSP servers (no skills/commands)
	bundleContent := `name: lsp-only-bundle
description: Bundle with only LSP servers
lspServers:
  - go
  - python
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "lsp-only-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"lsp-only-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .lsp.json was created
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	data, err := os.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("expected .lsp.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "go") {
		t.Errorf("expected .lsp.json to contain 'go'")
	}
	if !contains(content, "python") {
		t.Errorf("expected .lsp.json to contain 'python'")
	}
}

func TestRunLinkNonInteractive_BundleLSPWithExplicitLSP(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with one LSP server
	bundleContent := `name: partial-lsp-bundle
description: Bundle with one LSP server
lspServers:
  - go
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "partial-lsp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Link both bundle and explicit --lsp flag
	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, []string{"python"}, []string{"partial-lsp-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .lsp.json was created with both servers
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	data, err := os.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("expected .lsp.json to exist, got error: %v", err)
	}
	content := string(data)
	if !contains(content, "go") {
		t.Errorf("expected .lsp.json to contain 'go' from bundle, got: %s", content)
	}
	if !contains(content, "python") {
		t.Errorf("expected .lsp.json to contain 'python' from --lsp flag, got: %s", content)
	}
}

func TestRunLinkNonInteractive_BundleLSPServerNotFound(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with a nonexistent LSP server
	bundleContent := `name: bad-lsp-bundle
description: Bundle with nonexistent LSP server
lspServers:
  - nonexistent-server
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "bad-lsp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"bad-lsp-bundle"}, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for nonexistent LSP server in bundle, got nil")
	}
	if !contains(err.Error(), "LSP server 'nonexistent-server' not found") {
		t.Errorf("expected 'LSP server not found' error, got: %v", err)
	}
}

func TestRunLinkNonInteractive_BundleLSPDryRun(t *testing.T) {
	pluginsDir := setupLinkTestPluginsWithLSP(t)
	linkDir := filepath.Join(t.TempDir(), "skills")
	commandsLinkDir := filepath.Join(t.TempDir(), "commands")
	agentsLinkDir := filepath.Join(t.TempDir(), "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Set up bundles directory via XDG_CONFIG_HOME
	configHome := t.TempDir()
	bundlesDir := filepath.Join(configHome, "skill-keeper", "bundles")
	if err := os.MkdirAll(bundlesDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", configHome)

	// Create a bundle with LSP servers
	bundleContent := `name: dryrun-lsp-bundle
description: Bundle for dry-run test
lspServers:
  - go
`
	if err := os.WriteFile(filepath.Join(bundlesDir, "dryrun-lsp-bundle.yaml"), []byte(bundleContent), 0644); err != nil {
		t.Fatal(err)
	}

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, agentsLinkDir, mcpTargetDir, lspTargetDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"dryrun-lsp-bundle"}, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error = %v", err)
	}

	// Verify .lsp.json was NOT created in dry-run mode
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	if _, err := os.Stat(lspPath); err == nil {
		t.Error("expected no .lsp.json in dry-run mode")
	}
}

func TestFindLSPServerByName(t *testing.T) {
	servers := []plugin.LSPServer{
		{Name: "go", Command: "gopls"},
		{Name: "python", Command: "pyright-langserver"},
	}

	// Test found
	server, found := findLSPServerByName(servers, "go")
	if !found {
		t.Error("expected to find go")
	}
	if server.Name != "go" {
		t.Errorf("expected name 'go', got '%s'", server.Name)
	}

	// Test not found
	_, found = findLSPServerByName(servers, "nonexistent")
	if found {
		t.Error("expected not to find nonexistent server")
	}
}

func TestFindLSPServerByName_Empty(t *testing.T) {
	servers := []plugin.LSPServer{}

	_, found := findLSPServerByName(servers, "anything")
	if found {
		t.Error("expected not to find anything in empty list")
	}
}
