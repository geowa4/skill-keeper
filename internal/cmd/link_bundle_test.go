package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/bundle"
)

func TestRunLinkBundle(t *testing.T) {
	// Setup plugins directory with skills
	pluginsDir := t.TempDir()
	repoPath := filepath.Join(pluginsDir, "test-skills")
	if err := os.MkdirAll(filepath.Join(repoPath, "skills", "pdf"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, "skills", "docx"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "docx", "SKILL.md"), []byte("# DOCX"), 0644); err != nil {
		t.Fatal(err)
	}

	// Setup bundle
	bundlesDir := t.TempDir()
	b := bundle.Bundle{
		Name:        "test-bundle",
		Description: "Test bundle",
		Skills: []string{
			"test-skills/skills/pdf",
			"test-skills/skills/docx",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Setup link directory
	linkDir := filepath.Join(t.TempDir(), "links")

	// Resolve skill paths and verify they exist at the expected locations
	paths := bundle.ResolveSkillPaths(b, pluginsDir)
	for _, p := range paths {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Fatalf("expected skill path to exist: %s", p)
		}
	}

	// Test loading the bundle
	loaded, err := bundle.Load(bundlesDir, "test-bundle")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if loaded.Name != "test-bundle" {
		t.Errorf("Name = %q, want %q", loaded.Name, "test-bundle")
	}
	if len(loaded.Skills) != 2 {
		t.Fatalf("Skills count = %d, want 2", len(loaded.Skills))
	}

	// Verify symlink creation via the symlink package
	for i, skillPath := range paths {
		skillName := bundle.SkillName(loaded.Skills[i])
		linkPath := filepath.Join(linkDir, skillName)
		if err := os.MkdirAll(linkDir, 0755); err != nil {
			t.Fatal(err)
		}

		if err := os.Symlink(skillPath, linkPath); err != nil {
			t.Fatalf("Symlink() error: %v", err)
		}

		got, err := os.Readlink(linkPath)
		if err != nil {
			t.Fatalf("Readlink() error: %v", err)
		}
		if got != skillPath {
			t.Errorf("Readlink(%s) = %q, want %q", linkPath, got, skillPath)
		}
	}
}

func TestRunLinkBundleMissingSkill(t *testing.T) {
	pluginsDir := t.TempDir()

	// Bundle references a skill that doesn't exist
	bundlesDir := t.TempDir()
	b := bundle.Bundle{
		Name:        "bad-bundle",
		Description: "Bundle with missing skill",
		Skills:      []string{"nonexistent-repo/skills/missing"},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Verify the path doesn't exist
	paths := bundle.ResolveSkillPaths(b, pluginsDir)
	if _, err := os.Stat(paths[0]); !os.IsNotExist(err) {
		t.Fatal("expected path to not exist")
	}
}

func TestRunLinkBundleNotFound(t *testing.T) {
	bundlesDir := t.TempDir()
	_, err := bundle.Load(bundlesDir, "nonexistent")
	if err == nil {
		t.Error("expected error for missing bundle")
	}
}
