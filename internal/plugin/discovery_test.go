package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestRepo(t *testing.T, pluginsDir, repoName string, marketplace string, skills map[string]string) string {
	t.Helper()
	repoPath := filepath.Join(pluginsDir, repoName)
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	for skillPath, content := range skills {
		dir := filepath.Join(repoPath, skillPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if content != "" {
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return repoPath
}

func TestDiscoverSkills(t *testing.T) {
	pluginsDir := t.TempDir()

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
	setupTestRepo(t, pluginsDir, "test-skills", marketplace, map[string]string{
		"skills/pdf":  "# PDF\n\nPDF manipulation and form filling",
		"skills/docx": "# DOCX\n\nDocument creation and editing",
	})

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	if repos[0].Name != "test-skills" {
		t.Errorf("expected repo name 'test-skills', got '%s'", repos[0].Name)
	}

	if len(repos[0].Marketplace.Plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(repos[0].Marketplace.Plugins))
	}

	if repos[0].Marketplace.Plugins[0].Name != "doc-skills" {
		t.Errorf("expected plugin name 'doc-skills', got '%s'", repos[0].Marketplace.Plugins[0].Name)
	}
}

func TestDiscoverSkills_NoRepos(t *testing.T) {
	pluginsDir := t.TempDir()

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
}

func TestDiscoverSkills_SkipsReposWithoutMarketplace(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create a git repo without marketplace.json
	repoPath := filepath.Join(pluginsDir, "no-marketplace")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 0 {
		t.Errorf("expected 0 repos, got %d", len(repos))
	}
}

func TestDiscoverSkills_MultipleRepos(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace1 := `{
		"name": "repo-one",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "p1", "description": "Plugin 1", "source": "./skills", "skills": ["./a"]}]
	}`
	marketplace2 := `{
		"name": "repo-two",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "p2", "description": "Plugin 2", "source": "./skills", "skills": ["./b"]}]
	}`

	setupTestRepo(t, pluginsDir, "repo-one", marketplace1, map[string]string{"skills/a": ""})
	setupTestRepo(t, pluginsDir, "repo-two", marketplace2, map[string]string{"skills/b": ""})

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(repos))
	}
}

func TestResolveSkills(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool skills",
				"source": "./skills",
				"skills": ["./pdf", "./docx"]
			}
		]
	}`
	repoPath := setupTestRepo(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"skills/pdf":  "# PDF Skill\n\nPDF manipulation and form filling",
		"skills/docx": "# DOCX Skill\n\nDocument creation and editing",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	skills := ResolveSkills(repo)

	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(skills))
	}

	if skills[0].Name != "pdf" {
		t.Errorf("expected skill name 'pdf', got '%s'", skills[0].Name)
	}
	if skills[0].Description != "PDF manipulation and form filling" {
		t.Errorf("expected description 'PDF manipulation and form filling', got '%s'", skills[0].Description)
	}
	if skills[0].RepoName != "test-repo" {
		t.Errorf("expected repo name 'test-repo', got '%s'", skills[0].RepoName)
	}
	if skills[0].PluginName != "tools" {
		t.Errorf("expected plugin name 'tools', got '%s'", skills[0].PluginName)
	}

	if skills[1].Name != "docx" {
		t.Errorf("expected skill name 'docx', got '%s'", skills[1].Name)
	}
	if skills[1].Description != "Document creation and editing" {
		t.Errorf("expected description 'Document creation and editing', got '%s'", skills[1].Description)
	}
}

func TestResolveSkills_NoSkillMD(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool skills",
				"source": "./skills",
				"skills": ["./nodesc"]
			}
		]
	}`
	repoPath := setupTestRepo(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"skills/nodesc": "",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	skills := ResolveSkills(repo)

	if len(skills) != 1 {
		t.Fatalf("expected 1 skill, got %d", len(skills))
	}

	if skills[0].Description != "" {
		t.Errorf("expected empty description, got '%s'", skills[0].Description)
	}
}

func TestParseSkillDescription(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "heading then description",
			content:  "# My Skill\n\nThis is a skill description.",
			expected: "This is a skill description.",
		},
		{
			name:     "multiple headings then description",
			content:  "# Title\n## Subtitle\n\nActual description here.",
			expected: "Actual description here.",
		},
		{
			name:     "no heading just text",
			content:  "Direct description text.",
			expected: "Direct description text.",
		},
		{
			name:     "empty file",
			content:  "",
			expected: "",
		},
		{
			name:     "only headings",
			content:  "# Heading\n## Another\n### Third",
			expected: "",
		},
		{
			name:     "long description truncated",
			content:  "# Skill\n\nThis is a very long description that exceeds eighty characters and should be truncated to keep output clean.",
			expected: "This is a very long description that exceeds eighty characters and should be...",
		},
		{
			name:     "exactly 80 chars not truncated",
			content:  "# Skill\n\n12345678901234567890123456789012345678901234567890123456789012345678901234567890",
			expected: "12345678901234567890123456789012345678901234567890123456789012345678901234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.content != "" {
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(tt.content), 0644); err != nil {
					t.Fatal(err)
				}
			}

			got := parseSkillDescription(dir)
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestParseSkillDescription_MissingFile(t *testing.T) {
	dir := t.TempDir()
	got := parseSkillDescription(dir)
	if got != "" {
		t.Errorf("expected empty string for missing file, got %q", got)
	}
}
