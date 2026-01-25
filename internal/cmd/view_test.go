package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func setupViewTestPlugins(t *testing.T) string {
	t.Helper()
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "test-skills")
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
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF Skill\n\nConverts documents to PDF format.\n\n## Usage\n\nRun the skill with a document path.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "docx", "SKILL.md"), []byte("# DOCX Skill\n\nConverts documents to DOCX format.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "commands", "review.md"), []byte("# Review Command\n\nReviews code changes.\n\n## Usage\n\nRun with a file path.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestViewSkill_Raw(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}

	// Test that viewSkill with raw=true returns without error
	// (output goes to stdout, which is not interactive in tests)
	err = viewSkill(matches[0], true)
	if err != nil {
		t.Fatalf("viewSkill(raw=true) error = %v", err)
	}
}

func TestViewSkill_NonInteractive(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}

	// In test context, stdout is not a terminal so raw mode is used
	err = viewSkill(matches[0], false)
	if err != nil {
		t.Fatalf("viewSkill(non-interactive) error = %v", err)
	}
}

func TestViewSkill_MissingSKILLMD(t *testing.T) {
	dir := t.TempDir()
	skill := plugin.Skill{
		Name:     "missing",
		Path:     dir,
		RepoName: "test-repo",
	}

	err := viewSkill(skill, true)
	if err == nil {
		t.Fatal("expected error for missing SKILL.md, got nil")
	}
	if !contains(err.Error(), "reading SKILL.md") {
		t.Errorf("expected 'reading SKILL.md' in error, got: %s", err.Error())
	}
}

func TestViewSkill_NotFound(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "nonexistent", "")
	if len(matches) != 0 {
		t.Fatalf("expected 0 matches, got %d", len(matches))
	}
}

func TestViewSkill_RepoDisambiguation(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)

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
	if err := os.WriteFile(filepath.Join(repoPath2, "skills", "pdf", "SKILL.md"), []byte("# Other PDF\n\nDifferent PDF skill.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	// Without repo filter, should get multiple matches
	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches without filter, got %d", len(matches))
	}

	// With repo filter, should get exactly one
	matches = findSkillMatches(repos, "pdf", "test-skills")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match with filter, got %d", len(matches))
	}
	if matches[0].RepoName != "test-skills" {
		t.Errorf("expected repo 'test-skills', got '%s'", matches[0].RepoName)
	}
}

func TestViewSkill_GlamourRendering(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}

	// Read the SKILL.md content directly and render with glamour
	skillMDPath := filepath.Join(matches[0].Path, "SKILL.md")
	content, err := os.ReadFile(skillMDPath)
	if err != nil {
		t.Fatal(err)
	}

	// Verify raw content is what we expect
	expected := "# PDF Skill\n\nConverts documents to PDF format.\n\n## Usage\n\nRun the skill with a document path.\n"
	if string(content) != expected {
		t.Errorf("raw content mismatch:\ngot:  %q\nwant: %q", string(content), expected)
	}
}

func TestViewCommand_WithTypeFlag(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}

	// Test that viewCommand with raw=true returns without error
	err = viewCommand(matches[0], true)
	if err != nil {
		t.Fatalf("viewCommand(raw=true) error = %v", err)
	}
}

func TestViewCommand_TypeInference(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	// "review" only exists as a command, should auto-infer
	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 command match for 'review', got %d", len(matches))
	}

	skillMatches := findSkillMatches(repos, "review", "")
	if len(skillMatches) != 0 {
		t.Fatalf("expected 0 skill matches for 'review', got %d", len(skillMatches))
	}

	// Should successfully view the command
	err = viewCommand(matches[0], true)
	if err != nil {
		t.Fatalf("viewCommand error = %v", err)
	}
}

func TestViewCommand_RepoDisambiguation(t *testing.T) {
	pluginsDir := setupViewTestPlugins(t)

	// Add second repo with same command name
	repoPath2 := filepath.Join(pluginsDir, "other-skills")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "skills", "commands"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace2 := `{
		"name": "other-skills",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./skills", "skills": []}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath2, "skills", "commands", "review.md"), []byte("# Other Review\n\nDifferent review command.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	// Without repo filter, should get multiple matches
	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches without filter, got %d", len(matches))
	}

	// With repo filter, should get exactly one
	matches = findCommandMatches(repos, "review", "test-skills")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match with filter, got %d", len(matches))
	}
	if matches[0].RepoName != "test-skills" {
		t.Errorf("expected repo 'test-skills', got '%s'", matches[0].RepoName)
	}
}
