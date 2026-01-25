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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, []string{"pdf"}, nil, nil, "", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, nil, []string{"review"}, nil, "", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, []string{"pdf", "docx"}, []string{"review", "test"}, nil, "", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, nil, nil, nil, "test-plugin", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, nil, nil, nil, "nonexistent", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, []string{"nonexistent"}, nil, nil, "", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, nil, []string{"nonexistent"}, nil, "", "", false)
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

	err := runLinkNonInteractive(pluginsDir, linkDir, commandsLinkDir, []string{"pdf"}, []string{"review"}, nil, "", "", true)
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
