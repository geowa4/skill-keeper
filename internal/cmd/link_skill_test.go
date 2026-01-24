package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func setupLinkTestPlugins(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-skills")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "pdf"),
		filepath.Join(repoPath, "skills", "docx"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "test-skills",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "doc-skills",
				"description": "Document skills",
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

	return pluginsDir
}

func TestFindSkillMatches_UniqueMatch(t *testing.T) {
	pluginsDir := setupLinkTestPlugins(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}
	if matches[0].Name != "pdf" {
		t.Errorf("expected 'pdf', got '%s'", matches[0].Name)
	}
	if matches[0].RepoName != "test-skills" {
		t.Errorf("expected repo 'test-skills', got '%s'", matches[0].RepoName)
	}
}

func TestFindSkillMatches_NoMatch(t *testing.T) {
	pluginsDir := setupLinkTestPlugins(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "nonexistent", "")
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(matches))
	}
}

func TestFindSkillMatches_MultipleMatches(t *testing.T) {
	pluginsDir := setupLinkTestPlugins(t)

	// Add second repo with same skill name
	repoPath2 := filepath.Join(pluginsDir, "other-skills")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "skills", "pdf"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-skills",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./skills", "skills": ["./pdf"]}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
}

func TestFindSkillMatches_RepoFilter(t *testing.T) {
	pluginsDir := setupLinkTestPlugins(t)

	// Add second repo with same skill name
	repoPath2 := filepath.Join(pluginsDir, "other-skills")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "skills", "pdf"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-skills",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./skills", "skills": ["./pdf"]}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "pdf", "test-skills")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match with repo filter, got %d", len(matches))
	}
	if matches[0].RepoName != "test-skills" {
		t.Errorf("expected repo 'test-skills', got '%s'", matches[0].RepoName)
	}
}

func TestLinkSingleSkill(t *testing.T) {
	dir := t.TempDir()
	linkDir := filepath.Join(dir, "links")
	targetDir := filepath.Join(dir, "target-skill")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatal(err)
	}

	skill := plugin.Skill{
		Name:     "pdf",
		Path:     targetDir,
		RepoName: "test-skills",
	}

	if err := linkSingleSkill(skill, linkDir); err != nil {
		t.Fatalf("linkSingleSkill() error = %v", err)
	}

	linkPath := filepath.Join(linkDir, "pdf")
	got, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink() error = %v", err)
	}
	if got != targetDir {
		t.Errorf("Readlink() = %q, want %q", got, targetDir)
	}
}

func TestAmbiguousSkillError(t *testing.T) {
	matches := []plugin.Skill{
		{Name: "pdf", Path: "/a/skills/pdf", RepoName: "repo-a"},
		{Name: "pdf", Path: "/b/skills/pdf", RepoName: "repo-b"},
	}

	err := ambiguousSkillError("pdf", matches)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	msg := err.Error()
	if !contains(msg, "Multiple skills named 'pdf' found:") {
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

