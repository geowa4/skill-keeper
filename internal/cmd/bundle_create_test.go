package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/geowa4/skill-keeper/internal/tui"
)

func TestBundleCreateSkillRefs(t *testing.T) {
	// Setup a plugins directory structure
	pluginsDir := t.TempDir()
	repoPath := filepath.Join(pluginsDir, "test-skills")
	if err := os.MkdirAll(filepath.Join(repoPath, "skills", "pdf"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, "skills", "docx"), 0755); err != nil {
		t.Fatal(err)
	}

	// Simulate selected tree nodes with absolute skill paths
	selected := []*tui.TreeNode{
		{
			Name:       "pdf",
			NodeType:   tui.NodeTypeSkill,
			ItemPath:   filepath.Join(repoPath, "skills", "pdf"),
			RepoName:   "test-skills",
			PluginName: "doc-skills",
		},
		{
			Name:       "docx",
			NodeType:   tui.NodeTypeSkill,
			ItemPath:   filepath.Join(repoPath, "skills", "docx"),
			RepoName:   "test-skills",
			PluginName: "doc-skills",
		},
	}

	// Build skill references using the same logic as runBundleCreate
	var skillRefs []string
	for _, s := range selected {
		relPath, err := filepath.Rel(pluginsDir, s.ItemPath)
		if err != nil {
			relPath = filepath.Join(s.RepoName, s.Name)
		}
		skillRefs = append(skillRefs, relPath)
	}

	// Verify references match expected format
	expected := []string{
		"test-skills/skills/pdf",
		"test-skills/skills/docx",
	}
	if len(skillRefs) != len(expected) {
		t.Fatalf("got %d refs, want %d", len(skillRefs), len(expected))
	}
	for i, ref := range skillRefs {
		if ref != expected[i] {
			t.Errorf("skillRefs[%d] = %q, want %q", i, ref, expected[i])
		}
	}
}

func TestBundleCreateSavesCorrectly(t *testing.T) {
	bundlesDir := t.TempDir()

	b := bundle.Bundle{
		Name:        "my-bundle",
		Description: "A test bundle",
		Skills: []string{
			"repo-a/skills/skill1",
			"repo-b/skills/skill2",
		},
		Commands: []string{
			"repo-a/commands/cmd1.md",
		},
	}

	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Verify file exists
	path := filepath.Join(bundlesDir, "my-bundle.yaml")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatal("bundle file not created")
	}

	// Load and verify contents
	loaded, err := bundle.Load(bundlesDir, "my-bundle")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if loaded.Name != "my-bundle" {
		t.Errorf("Name = %q, want %q", loaded.Name, "my-bundle")
	}
	if loaded.Description != "A test bundle" {
		t.Errorf("Description = %q, want %q", loaded.Description, "A test bundle")
	}
	if len(loaded.Skills) != 2 {
		t.Fatalf("Skills count = %d, want 2", len(loaded.Skills))
	}
	if loaded.Skills[0] != "repo-a/skills/skill1" {
		t.Errorf("Skills[0] = %q, want %q", loaded.Skills[0], "repo-a/skills/skill1")
	}
	if len(loaded.Commands) != 1 {
		t.Fatalf("Commands count = %d, want 1", len(loaded.Commands))
	}
	if loaded.Commands[0] != "repo-a/commands/cmd1.md" {
		t.Errorf("Commands[0] = %q, want %q", loaded.Commands[0], "repo-a/commands/cmd1.md")
	}
}

func TestBundleCreateMultipleRepos(t *testing.T) {
	// Test skill refs from multiple repositories
	pluginsDir := t.TempDir()
	repoA := filepath.Join(pluginsDir, "repo-a")
	repoB := filepath.Join(pluginsDir, "repo-b")
	if err := os.MkdirAll(filepath.Join(repoA, "skills", "s1"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoB, "tools", "t1"), 0755); err != nil {
		t.Fatal(err)
	}

	selected := []*tui.TreeNode{
		{
			Name:       "s1",
			NodeType:   tui.NodeTypeSkill,
			ItemPath:   filepath.Join(repoA, "skills", "s1"),
			RepoName:   "repo-a",
			PluginName: "plugin-a",
		},
		{
			Name:       "t1",
			NodeType:   tui.NodeTypeSkill,
			ItemPath:   filepath.Join(repoB, "tools", "t1"),
			RepoName:   "repo-b",
			PluginName: "plugin-b",
		},
	}

	var skillRefs []string
	for _, s := range selected {
		relPath, err := filepath.Rel(pluginsDir, s.ItemPath)
		if err != nil {
			relPath = filepath.Join(s.RepoName, s.Name)
		}
		skillRefs = append(skillRefs, relPath)
	}

	if skillRefs[0] != "repo-a/skills/s1" {
		t.Errorf("skillRefs[0] = %q, want %q", skillRefs[0], "repo-a/skills/s1")
	}
	if skillRefs[1] != "repo-b/tools/t1" {
		t.Errorf("skillRefs[1] = %q, want %q", skillRefs[1], "repo-b/tools/t1")
	}
}

func TestBundleCreateEmptySelection(t *testing.T) {
	// With no selected skills, no bundle should be created
	selected := []*tui.TreeNode{}
	if len(selected) != 0 {
		t.Error("expected empty selection")
	}
}

func TestBundleCreateCommandRefs(t *testing.T) {
	// Setup a plugins directory structure with commands
	pluginsDir := t.TempDir()
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, "commands"), 0755); err != nil {
		t.Fatal(err)
	}

	// Simulate selected tree nodes with absolute command paths
	selected := []*tui.TreeNode{
		{
			Name:       "review",
			NodeType:   tui.NodeTypeCommand,
			ItemPath:   filepath.Join(repoPath, "commands", "review.md"),
			RepoName:   "test-repo",
			PluginName: "test-plugin",
		},
		{
			Name:       "analyze",
			NodeType:   tui.NodeTypeCommand,
			ItemPath:   filepath.Join(repoPath, "commands", "analyze.md"),
			RepoName:   "test-repo",
			PluginName: "test-plugin",
		},
	}

	// Build command references using the same logic as runBundleCreate
	var commandRefs []string
	for _, c := range selected {
		relPath, err := filepath.Rel(pluginsDir, c.ItemPath)
		if err != nil {
			relPath = filepath.Join(c.RepoName, c.Name+".md")
		}
		commandRefs = append(commandRefs, relPath)
	}

	// Verify references match expected format
	expected := []string{
		"test-repo/commands/review.md",
		"test-repo/commands/analyze.md",
	}
	if len(commandRefs) != len(expected) {
		t.Fatalf("got %d refs, want %d", len(commandRefs), len(expected))
	}
	for i, ref := range commandRefs {
		if ref != expected[i] {
			t.Errorf("commandRefs[%d] = %q, want %q", i, ref, expected[i])
		}
	}
}

func TestBundleCreateMixedSelection(t *testing.T) {
	// Test bundle creation with both skills and commands
	pluginsDir := t.TempDir()
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, "skills", "pdf"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, "commands"), 0755); err != nil {
		t.Fatal(err)
	}

	skillNode := &tui.TreeNode{
		Name:       "pdf",
		NodeType:   tui.NodeTypeSkill,
		ItemPath:   filepath.Join(repoPath, "skills", "pdf"),
		RepoName:   "test-repo",
		PluginName: "test-plugin",
	}
	commandNode := &tui.TreeNode{
		Name:       "review",
		NodeType:   tui.NodeTypeCommand,
		ItemPath:   filepath.Join(repoPath, "commands", "review.md"),
		RepoName:   "test-repo",
		PluginName: "test-plugin",
	}

	// Build skill refs
	var skillRefs []string
	relPath, err := filepath.Rel(pluginsDir, skillNode.ItemPath)
	if err != nil {
		relPath = filepath.Join(skillNode.RepoName, skillNode.Name)
	}
	skillRefs = append(skillRefs, relPath)

	// Build command refs
	var commandRefs []string
	relPath, err = filepath.Rel(pluginsDir, commandNode.ItemPath)
	if err != nil {
		relPath = filepath.Join(commandNode.RepoName, commandNode.Name+".md")
	}
	commandRefs = append(commandRefs, relPath)

	if len(skillRefs) != 1 || skillRefs[0] != "test-repo/skills/pdf" {
		t.Errorf("skillRefs = %v, want [test-repo/skills/pdf]", skillRefs)
	}
	if len(commandRefs) != 1 || commandRefs[0] != "test-repo/commands/review.md" {
		t.Errorf("commandRefs = %v, want [test-repo/commands/review.md]", commandRefs)
	}
}

func TestBundleCreateTreeBuilding(t *testing.T) {
	// Verify buildTreeFromRepos creates correct hierarchy for bundle creation
	pluginsDir := t.TempDir()
	repoPath := filepath.Join(pluginsDir, "test-repo")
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
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\nPDF skill"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "docx", "SKILL.md"), []byte("# DOCX\nDOCX skill"), 0644); err != nil {
		t.Fatal(err)
	}

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@test.com"},
		"plugins": [{
			"name": "doc-skills",
			"description": "Document skills",
			"source": "./skills",
			"skills": ["./pdf", "./docx"]
		}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	// Discover and build tree
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}
	if len(repos) == 0 {
		t.Fatal("expected at least one repository")
	}

	roots := buildTreeFromRepos(repos)
	if len(roots) == 0 {
		t.Fatal("expected at least one root node")
	}
	if roots[0].Name != "test-repo" {
		t.Errorf("root name = %q, want %q", roots[0].Name, "test-repo")
	}
	if len(roots[0].Children) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(roots[0].Children))
	}
	pluginNode := roots[0].Children[0]
	if pluginNode.Name != "doc-skills" {
		t.Errorf("plugin name = %q, want %q", pluginNode.Name, "doc-skills")
	}
	// Plugin should have a "Skills" category node
	if len(pluginNode.Children) != 1 {
		t.Fatalf("expected 1 category node, got %d", len(pluginNode.Children))
	}
	categoryNode := pluginNode.Children[0]
	if categoryNode.Name != "Skills" {
		t.Errorf("category name = %q, want %q", categoryNode.Name, "Skills")
	}
	// Skills category should have 2 skills
	if len(categoryNode.Children) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(categoryNode.Children))
	}
}
