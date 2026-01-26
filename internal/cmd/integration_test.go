package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geowa4/skill-keeper/internal/bundle"
	"github.com/geowa4/skill-keeper/internal/lsp"
	"github.com/geowa4/skill-keeper/internal/mcp"
	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/geowa4/skill-keeper/internal/symlink"
	"github.com/spf13/viper"
)

// setupIntegrationEnv creates a complete test environment with XDG dirs,
// plugins, and returns paths needed for integration tests.
func setupIntegrationEnv(t *testing.T) (configHome, dataHome, pluginsDir, bundlesDir string) {
	t.Helper()
	tmpDir := t.TempDir()
	configHome = filepath.Join(tmpDir, "config")
	dataHome = filepath.Join(tmpDir, "data")

	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_DATA_HOME", dataHome)
	viper.Reset()

	pluginsDir = filepath.Join(dataHome, "skill-keeper", "plugins")
	bundlesDir = filepath.Join(configHome, "skill-keeper", "bundles")

	return configHome, dataHome, pluginsDir, bundlesDir
}

// createTestRepo creates a fake plugin repository with marketplace.json and skills.
func createTestRepo(t *testing.T, pluginsDir, repoName string, plugins []testPlugin) string {
	t.Helper()
	repoPath := filepath.Join(pluginsDir, repoName)
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0o755); err != nil {
		t.Fatal(err)
	}

	var pluginEntries []string
	for _, p := range plugins {
		var skillEntries []string
		for _, s := range p.skills {
			skillDir := filepath.Join(repoPath, p.source, s.name)
			if err := os.MkdirAll(skillDir, 0o755); err != nil {
				t.Fatal(err)
			}
			content := "# " + strings.Title(s.name) + "\n\n" + s.description //nolint:staticcheck
			if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			skillEntries = append(skillEntries, `"./`+s.name+`"`)
		}

		// Create commands directory and command files
		if len(p.commands) > 0 {
			commandsDir := filepath.Join(repoPath, p.source, "commands")
			if err := os.MkdirAll(commandsDir, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, c := range p.commands {
				content := "# " + strings.Title(c.name) + "\n\n" + c.description //nolint:staticcheck
				if err := os.WriteFile(filepath.Join(commandsDir, c.name+".md"), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}

		pluginEntries = append(pluginEntries, `{
			"name": "`+p.name+`",
			"description": "`+p.description+`",
			"source": "`+p.source+`",
			"skills": [`+strings.Join(skillEntries, ", ")+`]
		}`)
	}

	marketplace := `{
		"name": "` + repoName + `",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [` + strings.Join(pluginEntries, ", ") + `]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0o644); err != nil {
		t.Fatal(err)
	}

	return repoPath
}

type testPlugin struct {
	name        string
	description string
	source      string
	skills      []testSkill
	commands    []testCommand
}

type testSkill struct {
	name        string
	description string
}

type testCommand struct {
	name        string
	description string
}

func TestIntegration_InitListLinkSkill(t *testing.T) {
	configHome, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Step 1: Run init
	rootCmd.SetArgs([]string{"init"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// Verify init created the directories
	if _, err := os.Stat(filepath.Join(configHome, "skill-keeper")); os.IsNotExist(err) {
		t.Fatal("init did not create config directory")
	}
	if _, err := os.Stat(filepath.Join(configHome, "skill-keeper", "config.yaml")); os.IsNotExist(err) {
		t.Fatal("init did not create config.yaml")
	}

	// Step 2: Create a test repository (simulating clone)
	createTestRepo(t, pluginsDir, "anthropics-skills", []testPlugin{
		{
			name:        "document-skills",
			description: "Document processing skills",
			source:      "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
				{name: "docx", description: "DOCX tools"},
				{name: "xlsx", description: "Spreadsheet tools"},
			},
		},
	})

	// Step 3: Discover and list skills
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}
	if repos[0].Name != "anthropics-skills" {
		t.Errorf("expected repo name 'anthropics-skills', got %q", repos[0].Name)
	}

	skills := plugin.ResolveSkills(repos[0])
	if len(skills) != 3 {
		t.Fatalf("expected 3 skills, got %d", len(skills))
	}

	// Step 4: Link a specific skill
	linkDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match for 'pdf', got %d", len(matches))
	}

	if err := runLinkNonInteractive(pluginsDir, linkDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", []string{"pdf"}, nil, nil, nil, nil, nil, nil, "", "", "local", false); err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify symlink was created
	linkPath := filepath.Join(linkDir, "pdf")
	target, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink() error: %v", err)
	}
	expectedTarget := filepath.Join(pluginsDir, "anthropics-skills", "skills", "pdf")
	if target != expectedTarget {
		t.Errorf("symlink target = %q, want %q", target, expectedTarget)
	}

	// Verify the SKILL.md is accessible through the symlink
	skillMD, err := os.ReadFile(filepath.Join(linkPath, "SKILL.md"))
	if err != nil {
		t.Fatalf("reading SKILL.md through symlink: %v", err)
	}
	if !strings.Contains(string(skillMD), "PDF tools") {
		t.Errorf("SKILL.md content unexpected: %s", skillMD)
	}
}

func TestIntegration_BundleCreateAndLink(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	// Ensure bundles directory exists
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create test repos with skills
	createTestRepo(t, pluginsDir, "anthropics-skills", []testPlugin{
		{
			name:        "document-skills",
			description: "Document processing",
			source:      "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
				{name: "docx", description: "DOCX tools"},
				{name: "pptx", description: "Presentation tools"},
				{name: "xlsx", description: "Spreadsheet tools"},
			},
		},
	})

	createTestRepo(t, pluginsDir, "custom-skills", []testPlugin{
		{
			name:        "data-tools",
			description: "Data processing",
			source:      "./skills",
			skills: []testSkill{
				{name: "pandas-helper", description: "DataFrame helpers"},
			},
		},
	})

	// Step 1: Create a bundle programmatically (simulating bundle create)
	b := bundle.Bundle{
		Name:        "document-tools",
		Description: "All document processing skills",
		Skills: []string{
			"anthropics-skills/skills/pdf",
			"anthropics-skills/skills/docx",
			"anthropics-skills/skills/pptx",
			"anthropics-skills/skills/xlsx",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatalf("bundle.Save() error: %v", err)
	}

	// Step 2: Load and verify the bundle
	loaded, err := bundle.Load(bundlesDir, "document-tools")
	if err != nil {
		t.Fatalf("bundle.Load() error: %v", err)
	}
	if loaded.Name != "document-tools" {
		t.Errorf("bundle name = %q, want %q", loaded.Name, "document-tools")
	}
	if len(loaded.Skills) != 4 {
		t.Fatalf("bundle skills count = %d, want 4", len(loaded.Skills))
	}

	// Step 3: Resolve skill paths and verify they exist
	paths := bundle.ResolveSkillPaths(loaded, pluginsDir)
	for i, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("skill path %d does not exist: %s", i, path)
		}
	}

	// Step 4: Link the bundle
	linkDir := filepath.Join(t.TempDir(), ".claude", "skills")
	for i, path := range paths {
		skillName := bundle.SkillName(loaded.Skills[i])
		linkPath := filepath.Join(linkDir, skillName)
		if err := symlink.Create(linkPath, path); err != nil {
			t.Fatalf("symlink.Create() error for %s: %v", skillName, err)
		}
	}

	// Step 5: Verify all symlinks
	expectedSkills := []string{"pdf", "docx", "pptx", "xlsx"}
	for _, name := range expectedSkills {
		linkPath := filepath.Join(linkDir, name)
		target, err := os.Readlink(linkPath)
		if err != nil {
			t.Errorf("Readlink(%s) error: %v", name, err)
			continue
		}
		expectedTarget := filepath.Join(pluginsDir, "anthropics-skills", "skills", name)
		if target != expectedTarget {
			t.Errorf("symlink %s target = %q, want %q", name, target, expectedTarget)
		}
	}
}

func TestIntegration_MultiRepoDiscovery(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create multiple repositories
	createTestRepo(t, pluginsDir, "repo-alpha", []testPlugin{
		{
			name:   "alpha-plugin",
			source: "./skills",
			skills: []testSkill{
				{name: "skill-a", description: "Skill A"},
				{name: "skill-b", description: "Skill B"},
			},
		},
	})

	createTestRepo(t, pluginsDir, "repo-beta", []testPlugin{
		{
			name:   "beta-plugin",
			source: "./skills",
			skills: []testSkill{
				{name: "skill-c", description: "Skill C"},
			},
		},
		{
			name:   "beta-extra",
			source: "./extras",
			skills: []testSkill{
				{name: "skill-d", description: "Skill D"},
			},
		},
	})

	// Discover all skills
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(repos))
	}

	// Count total skills
	totalSkills := 0
	for _, repo := range repos {
		skills := plugin.ResolveSkills(repo)
		totalSkills += len(skills)
	}
	if totalSkills != 4 {
		t.Errorf("expected 4 total skills, got %d", totalSkills)
	}

	// Test filtering by repo name
	alphaMatches := findSkillMatches(repos, "skill-a", "repo-alpha")
	if len(alphaMatches) != 1 {
		t.Errorf("expected 1 match for skill-a in repo-alpha, got %d", len(alphaMatches))
	}

	// Test that filtering by wrong repo returns no matches
	noMatches := findSkillMatches(repos, "skill-a", "repo-beta")
	if len(noMatches) != 0 {
		t.Errorf("expected 0 matches for skill-a in repo-beta, got %d", len(noMatches))
	}
}

func TestIntegration_CompletionCommand(t *testing.T) {
	shells := []string{"bash", "zsh", "fish", "powershell"}

	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			buf := new(bytes.Buffer)
			rootCmd.SetOut(buf)
			rootCmd.SetArgs([]string{"completion", shell})

			if err := rootCmd.Execute(); err != nil {
				t.Fatalf("completion %s failed: %v", shell, err)
			}

			// Restore stdout
			rootCmd.SetOut(nil)
		})
	}
}

func TestIntegration_CompletionInvalidShell(t *testing.T) {
	rootCmd.SetArgs([]string{"completion", "invalid"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid shell, got nil")
	}
}

func TestIntegration_ListPlainOutput(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	createTestRepo(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{
				{name: "skill-one", description: "First skill"},
				{name: "skill-two", description: "Second skill"},
			},
		},
	})

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}

	// Test plain output format (TSV)
	skills := plugin.ResolveSkills(repos[0])
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(skills))
	}

	// Verify skill metadata
	for _, s := range skills {
		if s.RepoName != "test-repo" {
			t.Errorf("skill %s repo = %q, want %q", s.Name, s.RepoName, "test-repo")
		}
		if s.PluginName != "test-plugin" {
			t.Errorf("skill %s plugin = %q, want %q", s.Name, s.PluginName, "test-plugin")
		}
	}
}

func TestIntegration_BundleListEmpty(t *testing.T) {
	_, _, _, bundlesDir := setupIntegrationEnv(t)

	// Ensure bundles directory exists but is empty
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	bundles, err := bundle.List(bundlesDir)
	if err != nil {
		t.Fatalf("bundle.List() error: %v", err)
	}
	if len(bundles) != 0 {
		t.Errorf("expected 0 bundles, got %d", len(bundles))
	}
}

func TestIntegration_BundleListMultiple(t *testing.T) {
	_, _, _, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create multiple bundles
	for _, b := range []bundle.Bundle{
		{Name: "bundle-a", Description: "Bundle A", Skills: []string{"repo/skills/x"}},
		{Name: "bundle-b", Description: "Bundle B", Skills: []string{"repo/skills/y", "repo/skills/z"}},
	} {
		if err := bundle.Save(bundlesDir, b); err != nil {
			t.Fatalf("bundle.Save(%s) error: %v", b.Name, err)
		}
	}

	bundles, err := bundle.List(bundlesDir)
	if err != nil {
		t.Fatalf("bundle.List() error: %v", err)
	}
	if len(bundles) != 2 {
		t.Fatalf("expected 2 bundles, got %d", len(bundles))
	}

	// Verify bundle names (sorted alphabetically by filename)
	names := make(map[string]bool)
	for _, b := range bundles {
		names[b.Name] = true
	}
	if !names["bundle-a"] || !names["bundle-b"] {
		t.Errorf("expected bundles 'bundle-a' and 'bundle-b', got %v", names)
	}
}

func TestIntegration_SkillAmbiguityAcrossRepos(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create two repos with the same skill name
	createTestRepo(t, pluginsDir, "repo-one", []testPlugin{
		{name: "plugin-1", source: "./skills", skills: []testSkill{{name: "common-skill", description: "From repo one"}}},
	})
	createTestRepo(t, pluginsDir, "repo-two", []testPlugin{
		{name: "plugin-2", source: "./skills", skills: []testSkill{{name: "common-skill", description: "From repo two"}}},
	})

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	// Without filter: ambiguous
	matches := findSkillMatches(repos, "common-skill", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches without filter, got %d", len(matches))
	}

	// With repo filter: disambiguated
	matchesFiltered := findSkillMatches(repos, "common-skill", "repo-one")
	if len(matchesFiltered) != 1 {
		t.Fatalf("expected 1 match with filter, got %d", len(matchesFiltered))
	}
	if matchesFiltered[0].RepoName != "repo-one" {
		t.Errorf("filtered match repo = %q, want %q", matchesFiltered[0].RepoName, "repo-one")
	}

	// Verify error message
	err = ambiguousSkillError("common-skill", matches)
	if err == nil {
		t.Fatal("expected error")
	}
	errMsg := err.Error()
	if !strings.Contains(errMsg, "repo-one") || !strings.Contains(errMsg, "repo-two") {
		t.Errorf("error message should mention both repos: %s", errMsg)
	}
	if !strings.Contains(errMsg, "--repo") {
		t.Errorf("error message should suggest --repo flag: %s", errMsg)
	}
}

func TestIntegration_LinkOverwritesExisting(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	createTestRepo(t, pluginsDir, "test-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{
			{name: "my-skill", description: "My skill"},
		}},
	})

	linkDir := filepath.Join(t.TempDir(), "links")

	skillPath := filepath.Join(pluginsDir, "test-repo", "skills", "my-skill")
	linkPath := filepath.Join(linkDir, "my-skill")

	// Create initial symlink
	if err := symlink.Create(linkPath, skillPath); err != nil {
		t.Fatalf("first Create() error: %v", err)
	}

	// Overwrite with same target (should succeed via atomic replace)
	if err := symlink.Create(linkPath, skillPath); err != nil {
		t.Fatalf("second Create() error: %v", err)
	}

	target, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink() error: %v", err)
	}
	if target != skillPath {
		t.Errorf("target = %q, want %q", target, skillPath)
	}
}

func TestIntegration_CommandDiscovery(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create test repository with both skills and commands
	createTestRepo(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:        "test-plugin",
			description: "Test plugin with commands",
			source:      "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
			},
			commands: []testCommand{
				{name: "review", description: "Review command"},
				{name: "analyze", description: "Analyze command"},
			},
		},
	})

	// Discover skills
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	// Resolve commands
	commands := plugin.ResolveCommands(repos[0])
	if len(commands) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(commands))
	}

	// Verify command metadata
	commandNames := make(map[string]bool)
	for _, cmd := range commands {
		commandNames[cmd.Name] = true
		if cmd.RepoName != "test-repo" {
			t.Errorf("command %s repo = %q, want %q", cmd.Name, cmd.RepoName, "test-repo")
		}
		if cmd.PluginName != "test-plugin" {
			t.Errorf("command %s plugin = %q, want %q", cmd.Name, cmd.PluginName, "test-plugin")
		}
		if cmd.Description == "" {
			t.Errorf("command %s has empty description", cmd.Name)
		}
	}

	if !commandNames["review"] || !commandNames["analyze"] {
		t.Errorf("expected commands 'review' and 'analyze', got %v", commandNames)
	}

	// Verify skills are still discovered
	skills := plugin.ResolveSkills(repos[0])
	if len(skills) != 1 {
		t.Errorf("expected 1 skill, got %d", len(skills))
	}
	if len(skills) > 0 && skills[0].Name != "pdf" {
		t.Errorf("expected skill 'pdf', got %q", skills[0].Name)
	}
}

func TestIntegration_LinkCommand(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create test repository with commands
	createTestRepo(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:        "test-plugin",
			description: "Test plugin",
			source:      "./skills",
			commands: []testCommand{
				{name: "review", description: "Review command"},
				{name: "analyze", description: "Analyze command"},
			},
		},
	})

	// Discover repos
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}

	// Find and link a command
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match for 'review', got %d", len(matches))
	}

	if err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, []string{"review"}, nil, nil, nil, nil, nil, "", "", "local", false); err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify symlink was created with .md extension
	linkPath := filepath.Join(commandsDir, "review.md")
	target, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink() error: %v", err)
	}

	expectedTarget := filepath.Join(pluginsDir, "test-repo", "skills", "commands", "review.md")
	if target != expectedTarget {
		t.Errorf("symlink target = %q, want %q", target, expectedTarget)
	}

	// Verify the command content is accessible through the symlink
	cmdContent, err := os.ReadFile(linkPath)
	if err != nil {
		t.Fatalf("reading command through symlink: %v", err)
	}
	if !strings.Contains(string(cmdContent), "Review command") {
		t.Errorf("command content unexpected: %s", cmdContent)
	}
}

func TestIntegration_BundleWithCommands(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	// Ensure bundles directory exists
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create test repo with both skills and commands
	createTestRepo(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:        "mixed-plugin",
			description: "Plugin with skills and commands",
			source:      "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
				{name: "docx", description: "DOCX tools"},
			},
			commands: []testCommand{
				{name: "review", description: "Review command"},
				{name: "analyze", description: "Analyze command"},
			},
		},
	})

	// Create a bundle with both skills and commands
	b := bundle.Bundle{
		Name:        "mixed-bundle",
		Description: "Bundle with skills and commands",
		Skills: []string{
			"test-repo/skills/pdf",
			"test-repo/skills/docx",
		},
		Commands: []string{
			"test-repo/skills/commands/review.md",
			"test-repo/skills/commands/analyze.md",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatalf("bundle.Save() error: %v", err)
	}

	// Load and verify the bundle
	loaded, err := bundle.Load(bundlesDir, "mixed-bundle")
	if err != nil {
		t.Fatalf("bundle.Load() error: %v", err)
	}
	if len(loaded.Skills) != 2 {
		t.Errorf("expected 2 skills, got %d", len(loaded.Skills))
	}
	if len(loaded.Commands) != 2 {
		t.Errorf("expected 2 commands, got %d", len(loaded.Commands))
	}

	// Resolve skill paths
	skillPaths := bundle.ResolveSkillPaths(loaded, pluginsDir)
	if len(skillPaths) != 2 {
		t.Fatalf("expected 2 skill paths, got %d", len(skillPaths))
	}
	for i, path := range skillPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("skill path %d does not exist: %s", i, path)
		}
	}

	// Resolve command paths
	commandPaths := bundle.ResolveCommandPaths(loaded, pluginsDir)
	if len(commandPaths) != 2 {
		t.Fatalf("expected 2 command paths, got %d", len(commandPaths))
	}
	for i, path := range commandPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("command path %d does not exist: %s", i, path)
		}
	}

	// Link skills and commands from the bundle
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")

	// Link skills
	for i, path := range skillPaths {
		skillName := bundle.SkillName(loaded.Skills[i])
		linkPath := filepath.Join(skillsDir, skillName)
		if err := symlink.Create(linkPath, path); err != nil {
			t.Fatalf("symlink.Create() error for skill %s: %v", skillName, err)
		}
	}

	// Link commands
	for i, path := range commandPaths {
		commandName := bundle.CommandName(loaded.Commands[i])
		linkPath := filepath.Join(commandsDir, commandName+".md")
		if err := symlink.Create(linkPath, path); err != nil {
			t.Fatalf("symlink.Create() error for command %s: %v", commandName, err)
		}
	}

	// Verify skill symlinks
	expectedSkills := []string{"pdf", "docx"}
	for _, name := range expectedSkills {
		linkPath := filepath.Join(skillsDir, name)
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("skill symlink %s not created: %v", name, err)
		}
	}

	// Verify command symlinks
	expectedCommands := []string{"review", "analyze"}
	for _, name := range expectedCommands {
		linkPath := filepath.Join(commandsDir, name+".md")
		if _, err := os.Readlink(linkPath); err != nil {
			t.Errorf("command symlink %s not created: %v", name, err)
		}
	}
}

func TestIntegration_CommandAmbiguityAcrossRepos(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create two repos with the same command name
	createTestRepo(t, pluginsDir, "repo-one", []testPlugin{
		{
			name:   "plugin-1",
			source: "./skills",
			commands: []testCommand{
				{name: "review", description: "Review from repo one"},
			},
		},
	})
	createTestRepo(t, pluginsDir, "repo-two", []testPlugin{
		{
			name:   "plugin-2",
			source: "./skills",
			commands: []testCommand{
				{name: "review", description: "Review from repo two"},
			},
		},
	})

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	// Without filter: ambiguous
	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches without filter, got %d", len(matches))
	}

	// With repo filter: disambiguated
	matchesFiltered := findCommandMatches(repos, "review", "repo-one")
	if len(matchesFiltered) != 1 {
		t.Fatalf("expected 1 match with filter, got %d", len(matchesFiltered))
	}
	if matchesFiltered[0].RepoName != "repo-one" {
		t.Errorf("filtered match repo = %q, want %q", matchesFiltered[0].RepoName, "repo-one")
	}
	if !strings.Contains(matchesFiltered[0].Description, "from repo one") {
		t.Errorf("filtered match description = %q, expected 'from repo one'", matchesFiltered[0].Description)
	}

	// Verify error message
	err = ambiguousCommandError("review", matches)
	if err == nil {
		t.Fatal("expected error")
	}
	errMsg := err.Error()
	if !strings.Contains(errMsg, "repo-one") || !strings.Contains(errMsg, "repo-two") {
		t.Errorf("error message should mention both repos: %s", errMsg)
	}
	if !strings.Contains(errMsg, "--repo") {
		t.Errorf("error message should suggest --repo flag: %s", errMsg)
	}
}

// --- MCP Integration Tests ---

// testMCPServer defines an MCP server fixture for testing.
type testMCPServer struct {
	name    string
	sType   string // "http", "stdio", "sse"
	url     string // for http/sse
	command string // for stdio
	args    []string
	env     map[string]string
	headers map[string]string
}

// createTestRepoWithMCP creates a test repository with MCP servers defined in plugin.json.
func createTestRepoWithMCP(t *testing.T, pluginsDir, repoName string, plugins []testPlugin, mcpServers []testMCPServer) string {
	t.Helper()
	repoPath := createTestRepo(t, pluginsDir, repoName, plugins)

	// Only add mcpServers if there are servers
	if len(mcpServers) == 0 {
		return repoPath
	}

	// Build mcpServers content for plugin.json
	var serverEntries []string
	for _, s := range mcpServers {
		var fields []string
		if s.sType != "" {
			fields = append(fields, fmt.Sprintf(`"type": %q`, s.sType))
		}
		if s.url != "" {
			fields = append(fields, fmt.Sprintf(`"url": %q`, s.url))
		}
		if s.command != "" {
			fields = append(fields, fmt.Sprintf(`"command": %q`, s.command))
		}
		if len(s.args) > 0 {
			argsJSON, _ := json.Marshal(s.args)
			fields = append(fields, fmt.Sprintf(`"args": %s`, argsJSON))
		}
		if len(s.env) > 0 {
			envJSON, _ := json.Marshal(s.env)
			fields = append(fields, fmt.Sprintf(`"env": %s`, envJSON))
		}
		if len(s.headers) > 0 {
			headersJSON, _ := json.Marshal(s.headers)
			fields = append(fields, fmt.Sprintf(`"headers": %s`, headersJSON))
		}
		serverEntries = append(serverEntries, fmt.Sprintf(`%q: {%s}`, s.name, strings.Join(fields, ", ")))
	}

	mcpJSON := fmt.Sprintf(`{"mcpServers": {%s}}`, strings.Join(serverEntries, ", "))
	pluginPath := filepath.Join(repoPath, ".claude-plugin", "plugin.json")
	if err := os.WriteFile(pluginPath, []byte(mcpJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	return repoPath
}

// createUserMCPServersFile creates a user MCP servers config file.
func createUserMCPServersFile(t *testing.T, configHome string, mcpServers []testMCPServer) string {
	t.Helper()

	configDir := filepath.Join(configHome, "skill-keeper")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Build YAML content
	var lines []string
	lines = append(lines, "mcpServers:")
	for _, s := range mcpServers {
		lines = append(lines, fmt.Sprintf("  %s:", s.name))
		if s.sType != "" {
			lines = append(lines, fmt.Sprintf("    type: %s", s.sType))
		}
		if s.url != "" {
			lines = append(lines, fmt.Sprintf("    url: %s", s.url))
		}
		if s.command != "" {
			lines = append(lines, fmt.Sprintf("    command: %s", s.command))
		}
		if len(s.args) > 0 {
			lines = append(lines, "    args:")
			for _, arg := range s.args {
				lines = append(lines, fmt.Sprintf("      - %s", arg))
			}
		}
		if len(s.env) > 0 {
			lines = append(lines, "    env:")
			for k, v := range s.env {
				lines = append(lines, fmt.Sprintf("      %s: %s", k, v))
			}
		}
		if len(s.headers) > 0 {
			lines = append(lines, "    headers:")
			for k, v := range s.headers {
				lines = append(lines, fmt.Sprintf("      %s: %s", k, v))
			}
		}
	}

	yamlContent := strings.Join(lines, "\n") + "\n"
	path := filepath.Join(configDir, "mcp-servers.yaml")
	if err := os.WriteFile(path, []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestIntegration_MCPDiscoveryFromPluginRepos(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with MCP servers
	createTestRepoWithMCP(t, pluginsDir, "mcp-repo", []testPlugin{
		{name: "test-plugin", source: "./skills", skills: []testSkill{{name: "dummy", description: "Dummy skill"}}},
	}, []testMCPServer{
		{name: "github-tools", sType: "stdio", command: "npx", args: []string{"-y", "@modelcontextprotocol/server-github"}},
		{name: "api-server", sType: "http", url: "https://api.example.com/mcp"},
		{name: "sse-server", sType: "sse", url: "https://sse.example.com/events"},
	})

	// Discover MCP servers
	servers, err := plugin.DiscoverMCPServers(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverMCPServers() error: %v", err)
	}

	if len(servers) != 3 {
		t.Fatalf("expected 3 MCP servers, got %d", len(servers))
	}

	// Verify server metadata
	serverMap := make(map[string]plugin.MCPServer)
	for _, s := range servers {
		serverMap[s.Name] = s
	}

	// Check stdio server
	if s, ok := serverMap["github-tools"]; !ok {
		t.Error("github-tools server not found")
	} else {
		if s.Type != plugin.MCPServerTypeStdio {
			t.Errorf("github-tools type = %q, want stdio", s.Type)
		}
		if s.Command != "npx" {
			t.Errorf("github-tools command = %q, want npx", s.Command)
		}
		if len(s.Args) != 2 || s.Args[0] != "-y" {
			t.Errorf("github-tools args = %v, want [-y @modelcontextprotocol/server-github]", s.Args)
		}
		if s.Source != "plugin:mcp-repo" {
			t.Errorf("github-tools source = %q, want plugin:mcp-repo", s.Source)
		}
	}

	// Check http server
	if s, ok := serverMap["api-server"]; !ok {
		t.Error("api-server server not found")
	} else {
		if s.Type != plugin.MCPServerTypeHTTP {
			t.Errorf("api-server type = %q, want http", s.Type)
		}
		if s.URL != "https://api.example.com/mcp" {
			t.Errorf("api-server url = %q, want https://api.example.com/mcp", s.URL)
		}
	}

	// Check sse server
	if s, ok := serverMap["sse-server"]; !ok {
		t.Error("sse-server server not found")
	} else {
		if s.Type != plugin.MCPServerTypeSSE {
			t.Errorf("sse-server type = %q, want sse", s.Type)
		}
	}
}

func TestIntegration_MCPUserConfigLoading(t *testing.T) {
	configHome, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create user MCP servers config
	userServersPath := createUserMCPServersFile(t, configHome, []testMCPServer{
		{name: "my-local-server", sType: "stdio", command: "/usr/local/bin/my-server"},
		{name: "my-api", sType: "http", url: "https://my-api.example.com/mcp"},
	})

	// Load user servers directly
	servers, err := mcp.LoadUserMCPServersFrom(userServersPath)
	if err != nil {
		t.Fatalf("LoadUserMCPServersFrom() error: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 user MCP servers, got %d", len(servers))
	}

	// Verify servers
	serverMap := make(map[string]plugin.MCPServer)
	for _, s := range servers {
		serverMap[s.Name] = s
	}

	if s, ok := serverMap["my-local-server"]; !ok {
		t.Error("my-local-server not found")
	} else {
		if s.Source != "user" {
			t.Errorf("my-local-server source = %q, want user", s.Source)
		}
		if s.Type != plugin.MCPServerTypeStdio {
			t.Errorf("my-local-server type = %q, want stdio", s.Type)
		}
	}

	// Test LoadAllServers integration (combines plugin + user)
	createTestRepoWithMCP(t, pluginsDir, "plugin-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "plugin-server", sType: "http", url: "https://plugin.example.com"},
	})

	allServers, conflicts, err := mcp.LoadAllServersWithUserPath(pluginsDir, userServersPath)
	if err != nil {
		t.Fatalf("LoadAllServersWithUserPath() error: %v", err)
	}

	// Should have 3 servers total (1 plugin + 2 user)
	if len(allServers) != 3 {
		t.Fatalf("expected 3 total servers, got %d", len(allServers))
	}

	// No conflicts (different names)
	if len(conflicts) != 0 {
		t.Errorf("expected 0 conflicts, got %d", len(conflicts))
	}
}

func TestIntegration_MCPConflictDetection(t *testing.T) {
	configHome, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create plugin repo with an MCP server
	createTestRepoWithMCP(t, pluginsDir, "repo-a", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "shared-server", sType: "http", url: "https://repo-a.example.com"},
	})

	// Create user config with same server name but different config
	userServersPath := createUserMCPServersFile(t, configHome, []testMCPServer{
		{name: "shared-server", sType: "http", url: "https://user.example.com"},
	})

	allServers, conflicts, err := mcp.LoadAllServersWithUserPath(pluginsDir, userServersPath)
	if err != nil {
		t.Fatalf("LoadAllServersWithUserPath() error: %v", err)
	}

	// Should have 1 server (user overrides plugin)
	if len(allServers) != 1 {
		t.Fatalf("expected 1 server (merged), got %d", len(allServers))
	}

	// Should have 1 conflict
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}

	// User should win
	if allServers[0].URL != "https://user.example.com" {
		t.Errorf("expected user config to win, got URL %q", allServers[0].URL)
	}

	// Conflict should show old and new
	c := conflicts[0]
	if c.Name != "shared-server" {
		t.Errorf("conflict name = %q, want shared-server", c.Name)
	}
	if c.OldServer.Source != "plugin:repo-a" {
		t.Errorf("conflict old source = %q, want plugin:repo-a", c.OldServer.Source)
	}
	if c.NewServer.Source != "user" {
		t.Errorf("conflict new source = %q, want user", c.NewServer.Source)
	}
}

func TestIntegration_MCPIdenticalConfigNoConflict(t *testing.T) {
	configHome, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create plugin repo with an MCP server
	createTestRepoWithMCP(t, pluginsDir, "repo-a", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "shared-server", sType: "http", url: "https://same.example.com"},
	})

	// Create user config with same server name AND same config
	userServersPath := createUserMCPServersFile(t, configHome, []testMCPServer{
		{name: "shared-server", sType: "http", url: "https://same.example.com"},
	})

	_, conflicts, err := mcp.LoadAllServersWithUserPath(pluginsDir, userServersPath)
	if err != nil {
		t.Fatalf("LoadAllServersWithUserPath() error: %v", err)
	}

	// Should have NO conflicts (identical configs)
	if len(conflicts) != 0 {
		t.Fatalf("expected 0 conflicts for identical configs, got %d", len(conflicts))
	}
}

func TestIntegration_BundleWithMCPServers(t *testing.T) {
	configHome, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	// Ensure bundles directory exists
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create test repo with skills and MCP servers
	createTestRepoWithMCP(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
			},
		},
	}, []testMCPServer{
		{name: "github-server", sType: "stdio", command: "npx", args: []string{"-y", "@github/mcp-server"}},
		{name: "slack-server", sType: "http", url: "https://slack.example.com/mcp"},
	})

	// Create user MCP servers
	createUserMCPServersFile(t, configHome, []testMCPServer{
		{name: "my-local", sType: "stdio", command: "/usr/bin/local-server"},
	})

	// Create a bundle with skills AND MCP servers
	b := bundle.Bundle{
		Name:        "mcp-bundle",
		Description: "Bundle with MCP servers",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		MCPServers: []string{
			"github-server",
			"my-local",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatalf("bundle.Save() error: %v", err)
	}

	// Load and verify the bundle
	loaded, err := bundle.Load(bundlesDir, "mcp-bundle")
	if err != nil {
		t.Fatalf("bundle.Load() error: %v", err)
	}

	if len(loaded.Skills) != 1 {
		t.Errorf("expected 1 skill, got %d", len(loaded.Skills))
	}
	if len(loaded.MCPServers) != 2 {
		t.Errorf("expected 2 MCP servers in bundle, got %d", len(loaded.MCPServers))
	}
	if loaded.MCPServers[0] != "github-server" || loaded.MCPServers[1] != "my-local" {
		t.Errorf("unexpected MCP server names: %v", loaded.MCPServers)
	}

	// Test bundle resolution with ResolveMCPServers
	allServers, _, err := mcp.LoadAllServers(pluginsDir)
	if err != nil {
		t.Fatalf("LoadAllServers() error: %v", err)
	}

	resolvedServers := bundle.ResolveMCPServers(loaded, allServers)
	if len(resolvedServers) != 2 {
		t.Fatalf("expected 2 resolved MCP servers, got %d", len(resolvedServers))
	}
}

func TestIntegration_LinkMCPServer(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with MCP servers
	createTestRepoWithMCP(t, pluginsDir, "mcp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "test-mcp", sType: "http", url: "https://test.example.com/mcp"},
	})

	// Setup link directories
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Link an MCP server
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, []string{"test-mcp"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify .mcp.json was created
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	if _, err := os.Stat(mcpPath); os.IsNotExist(err) {
		t.Fatal(".mcp.json was not created")
	}

	// Read and verify contents
	servers, err := mcp.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server in .mcp.json, got %d", len(servers))
	}
	if servers[0].Name != "test-mcp" {
		t.Errorf("server name = %q, want test-mcp", servers[0].Name)
	}
	if servers[0].URL != "https://test.example.com/mcp" {
		t.Errorf("server url = %q, want https://test.example.com/mcp", servers[0].URL)
	}
}

func TestIntegration_LinkMultipleMCPServers(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with multiple MCP servers
	createTestRepoWithMCP(t, pluginsDir, "mcp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "server-a", sType: "http", url: "https://a.example.com"},
		{name: "server-b", sType: "stdio", command: "/bin/server-b"},
		{name: "server-c", sType: "sse", url: "https://c.example.com/events"},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Link multiple servers
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, []string{"server-a", "server-b"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	servers, err := mcp.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	serverMap := make(map[string]plugin.MCPServer)
	for _, s := range servers {
		serverMap[s.Name] = s
	}
	if _, ok := serverMap["server-a"]; !ok {
		t.Error("server-a not found")
	}
	if _, ok := serverMap["server-b"]; !ok {
		t.Error("server-b not found")
	}
}

func TestIntegration_LinkMCPServerNotFound(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo without MCP servers
	createTestRepo(t, pluginsDir, "no-mcp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Try to link non-existent MCP server
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, []string{"nonexistent-mcp"}, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for non-existent MCP server")
	}
	if !strings.Contains(err.Error(), "nonexistent-mcp") {
		t.Errorf("error message should mention server name: %v", err)
	}
}

func TestIntegration_MergeIntoExistingMCPJSON(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with MCP servers
	createTestRepoWithMCP(t, pluginsDir, "mcp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "new-server", sType: "http", url: "https://new.example.com"},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")

	// Create existing .mcp.json with some servers
	existingServers := []plugin.MCPServer{
		{Name: "existing-server", Type: plugin.MCPServerTypeStdio, Command: "/bin/existing"},
	}
	if err := mcp.WriteFile(mcpPath, existingServers); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	// Link new server (should merge)
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, []string{"new-server"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify both servers exist
	servers, err := mcp.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 servers after merge, got %d", len(servers))
	}

	serverMap := make(map[string]plugin.MCPServer)
	for _, s := range servers {
		serverMap[s.Name] = s
	}
	if _, ok := serverMap["existing-server"]; !ok {
		t.Error("existing-server was removed during merge")
	}
	if _, ok := serverMap["new-server"]; !ok {
		t.Error("new-server was not added")
	}
}

func TestIntegration_LinkBundleWithMCPServers(t *testing.T) {
	configHome, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with skills and MCP servers
	createTestRepoWithMCP(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testMCPServer{
		{name: "bundle-mcp", sType: "http", url: "https://bundle.example.com"},
	})

	// Create user MCP server
	createUserMCPServersFile(t, configHome, []testMCPServer{
		{name: "user-mcp", sType: "stdio", command: "/usr/bin/user-mcp"},
	})

	// Create bundle with skill and MCP server
	b := bundle.Bundle{
		Name:        "full-bundle",
		Description: "Bundle with everything",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		MCPServers: []string{
			"bundle-mcp",
			"user-mcp",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Link the bundle
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, nil, nil, []string{"full-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify skill was linked
	skillLink := filepath.Join(skillsDir, "pdf")
	if _, err := os.Lstat(skillLink); os.IsNotExist(err) {
		t.Error("skill symlink was not created")
	}

	// Verify MCP servers were linked
	servers, err := mcp.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 MCP servers, got %d", len(servers))
	}

	serverMap := make(map[string]plugin.MCPServer)
	for _, s := range servers {
		serverMap[s.Name] = s
	}
	if _, ok := serverMap["bundle-mcp"]; !ok {
		t.Error("bundle-mcp not linked")
	}
	if _, ok := serverMap["user-mcp"]; !ok {
		t.Error("user-mcp not linked")
	}
}

func TestIntegration_LinkMCPDryRun(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	createTestRepoWithMCP(t, pluginsDir, "mcp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "dry-run-mcp", sType: "http", url: "https://dryrun.example.com"},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Dry run should not create .mcp.json
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, []string{"dry-run-mcp"}, nil, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify .mcp.json was NOT created
	mcpPath := filepath.Join(mcpTargetDir, ".mcp.json")
	if _, err := os.Stat(mcpPath); !os.IsNotExist(err) {
		t.Error(".mcp.json should not be created in dry-run mode")
	}
}

func TestIntegration_LinkMCPWithSkillsAndCommands(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with skills, commands, and MCP servers
	createTestRepoWithMCP(t, pluginsDir, "full-repo", []testPlugin{
		{
			name:   "full-plugin",
			source: "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
			},
			commands: []testCommand{
				{name: "review", description: "Review command"},
			},
		},
	}, []testMCPServer{
		{name: "full-mcp", sType: "http", url: "https://full.example.com"},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Link skill, command, and MCP server together
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", []string{"pdf"}, []string{"review"}, nil, nil, []string{"full-mcp"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify all three were linked
	if _, err := os.Lstat(filepath.Join(skillsDir, "pdf")); os.IsNotExist(err) {
		t.Error("skill not linked")
	}
	if _, err := os.Lstat(filepath.Join(commandsDir, "review.md")); os.IsNotExist(err) {
		t.Error("command not linked")
	}

	servers, err := mcp.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 1 || servers[0].Name != "full-mcp" {
		t.Error("MCP server not linked correctly")
	}
}

func TestIntegration_MCPOnlyBundle(t *testing.T) {
	configHome, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with MCP servers only (no skills required in marketplace for MCP)
	createTestRepoWithMCP(t, pluginsDir, "mcp-only-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "mcp-only-server", sType: "http", url: "https://mcponly.example.com"},
	})

	// Create user MCP server
	createUserMCPServersFile(t, configHome, []testMCPServer{
		{name: "user-only-server", sType: "stdio", command: "/usr/bin/user-only"},
	})

	// Create bundle with MCP servers only (no skills)
	b := bundle.Bundle{
		Name:        "mcp-only-bundle",
		Description: "Bundle with only MCP servers",
		MCPServers: []string{
			"mcp-only-server",
			"user-only-server",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Link the MCP-only bundle
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, nil, nil, []string{"mcp-only-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify MCP servers were linked
	servers, err := mcp.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 2 {
		t.Fatalf("expected 2 MCP servers, got %d", len(servers))
	}
}

func TestIntegration_BundleMCPDuplicateWithFlag(t *testing.T) {
	configHome, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	createTestRepoWithMCP(t, pluginsDir, "test-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testMCPServer{
		{name: "shared-mcp", sType: "http", url: "https://shared.example.com"},
	})

	createUserMCPServersFile(t, configHome, []testMCPServer{})

	// Create bundle that references shared-mcp
	b := bundle.Bundle{
		Name:        "dup-bundle",
		Description: "Bundle for duplicate test",
		MCPServers:  []string{"shared-mcp"},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Link with both --mcp and --bundle referencing the same server
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, []string{"shared-mcp"}, nil, []string{"dup-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Should only have 1 server (duplicate detection)
	servers, err := mcp.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server (no duplicates), got %d", len(servers))
	}
}

// --- Hook Integration Tests ---

// testHook defines a hook fixture for testing.
type testHook struct {
	event   string
	matcher string
	hType   string
	command string
	timeout int
}

// createTestRepoWithHooks creates a test repository with hooks defined.
func createTestRepoWithHooks(t *testing.T, pluginsDir, repoName string, plugins []testPlugin, hooks []testHook) string {
	t.Helper()
	repoPath := createTestRepo(t, pluginsDir, repoName, plugins)

	// Only add hooks.json if there are hooks
	if len(hooks) == 0 {
		return repoPath
	}

	hooksDir := filepath.Join(repoPath, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Group hooks by event for JSON structure
	hooksByEvent := make(map[string][]testHook)
	for _, h := range hooks {
		hooksByEvent[h.event] = append(hooksByEvent[h.event], h)
	}

	// Build hooks.json content
	var eventEntries []string
	for event, eventHooks := range hooksByEvent {
		// Group by matcher within event
		hooksByMatcher := make(map[string][]testHook)
		for _, h := range eventHooks {
			hooksByMatcher[h.matcher] = append(hooksByMatcher[h.matcher], h)
		}

		var matcherEntries []string
		for matcher, matcherHooks := range hooksByMatcher {
			var hookCommands []string
			for _, h := range matcherHooks {
				cmd := fmt.Sprintf(`{"type": %q, "command": %q`, h.hType, h.command)
				if h.timeout > 0 {
					cmd += fmt.Sprintf(`, "timeout": %d`, h.timeout)
				}
				cmd += "}"
				hookCommands = append(hookCommands, cmd)
			}
			matcherEntry := fmt.Sprintf(`{"matcher": %q, "hooks": [%s]}`, matcher, strings.Join(hookCommands, ", "))
			if matcher == "" {
				matcherEntry = fmt.Sprintf(`{"hooks": [%s]}`, strings.Join(hookCommands, ", "))
			}
			matcherEntries = append(matcherEntries, matcherEntry)
		}
		eventEntries = append(eventEntries, fmt.Sprintf(`%q: [%s]`, event, strings.Join(matcherEntries, ", ")))
	}

	hooksJSON := fmt.Sprintf(`{"hooks": {%s}}`, strings.Join(eventEntries, ", "))
	hooksPath := filepath.Join(hooksDir, "hooks.json")
	if err := os.WriteFile(hooksPath, []byte(hooksJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	return repoPath
}

func TestIntegration_HookDiscoveryFromPluginRepos(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with hooks
	createTestRepoWithHooks(t, pluginsDir, "hooks-repo", []testPlugin{
		{name: "test-plugin", source: "./skills", skills: []testSkill{{name: "dummy", description: "Dummy skill"}}},
	}, []testHook{
		{event: "PreToolUse", matcher: "Bash", hType: "command", command: "echo 'pre-bash'", timeout: 5},
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh", timeout: 30},
	})

	// Discover hooks
	hooks, err := plugin.DiscoverHooks(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverHooks() error: %v", err)
	}

	if len(hooks) != 2 {
		t.Fatalf("expected 2 hooks, got %d", len(hooks))
	}

	// Verify hook metadata
	foundPreToolUse := false
	foundStop := false
	for _, h := range hooks {
		if h.Event == "PreToolUse" {
			foundPreToolUse = true
			if h.Matcher != "Bash" {
				t.Errorf("PreToolUse matcher = %q, want Bash", h.Matcher)
			}
			if h.Timeout != 5 {
				t.Errorf("PreToolUse timeout = %d, want 5", h.Timeout)
			}
		}
		if h.Event == "Stop" {
			foundStop = true
			if h.Command != "./verify.sh" {
				t.Errorf("Stop command = %q, want ./verify.sh", h.Command)
			}
		}
		if h.RepoName != "hooks-repo" {
			t.Errorf("hook repo = %q, want hooks-repo", h.RepoName)
		}
	}

	if !foundPreToolUse {
		t.Error("PreToolUse hook not found")
	}
	if !foundStop {
		t.Error("Stop hook not found")
	}
}

func TestIntegration_LinkHooks(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with hooks
	createTestRepoWithHooks(t, pluginsDir, "hooks-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testHook{
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh", timeout: 30},
	})

	// Setup link directories
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Link hooks
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", hooksTargetDir, nil, nil, nil, []string{"hooks-repo"}, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify settings.local.json was created
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		t.Fatal("settings.local.json was not created")
	}

	// Read and verify contents
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "Stop") {
		t.Errorf("settings.local.json should contain 'Stop', got: %s", content)
	}
	if !strings.Contains(content, "./verify.sh") {
		t.Errorf("settings.local.json should contain './verify.sh', got: %s", content)
	}
}

func TestIntegration_LinkHooksSharedScope(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with hooks
	createTestRepoWithHooks(t, pluginsDir, "hooks-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testHook{
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh"},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Link hooks with shared scope
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", hooksTargetDir, nil, nil, nil, []string{"hooks-repo"}, nil, nil, nil, "", "", "shared", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify settings.json was created (not settings.local.json)
	settingsPath := filepath.Join(hooksTargetDir, "settings.json")
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		t.Fatal("settings.json was not created for shared scope")
	}

	// Verify settings.local.json was NOT created
	localPath := filepath.Join(hooksTargetDir, "settings.local.json")
	if _, err := os.Stat(localPath); !os.IsNotExist(err) {
		t.Error("settings.local.json should not exist when using shared scope")
	}
}

func TestIntegration_LinkHooksNotFound(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo without hooks
	createTestRepo(t, pluginsDir, "no-hooks-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Try to link non-existent hooks repo
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", hooksTargetDir, nil, nil, nil, []string{"nonexistent-repo"}, nil, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for non-existent hooks repo")
	}
	if !strings.Contains(err.Error(), "nonexistent-repo") {
		t.Errorf("error message should mention repo name: %v", err)
	}
}

func TestIntegration_BundleWithHooks(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with skills and hooks
	createTestRepoWithHooks(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testHook{
		{event: "PreToolUse", matcher: "Bash", hType: "command", command: "echo 'pre'"},
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh"},
	})

	// Create bundle with skill and hooks
	b := bundle.Bundle{
		Name:        "hooks-bundle",
		Description: "Bundle with hooks",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		Hooks: []string{
			"test-repo",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Load and verify the bundle
	loaded, err := bundle.Load(bundlesDir, "hooks-bundle")
	if err != nil {
		t.Fatalf("bundle.Load() error: %v", err)
	}

	if len(loaded.Skills) != 1 {
		t.Errorf("expected 1 skill, got %d", len(loaded.Skills))
	}
	if len(loaded.Hooks) != 1 {
		t.Errorf("expected 1 hook repo in bundle, got %d", len(loaded.Hooks))
	}
	if loaded.Hooks[0] != "test-repo" {
		t.Errorf("expected hook repo 'test-repo', got %q", loaded.Hooks[0])
	}
}

func TestIntegration_LinkBundleWithHooks(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with skills and hooks
	createTestRepoWithHooks(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testHook{
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh"},
	})

	// Create bundle with skill and hooks
	b := bundle.Bundle{
		Name:        "full-bundle",
		Description: "Bundle with everything",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		Hooks: []string{
			"test-repo",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Link the bundle
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"full-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify skill was linked
	skillLink := filepath.Join(skillsDir, "pdf")
	if _, err := os.Lstat(skillLink); os.IsNotExist(err) {
		t.Error("skill symlink was not created")
	}

	// Verify hooks were linked
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if !strings.Contains(string(data), "Stop") {
		t.Error("settings.local.json should contain 'Stop' hook")
	}
}

func TestIntegration_LinkHooksDryRun(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	createTestRepoWithHooks(t, pluginsDir, "hooks-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testHook{
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh"},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Dry run should not create settings file
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", hooksTargetDir, nil, nil, nil, []string{"hooks-repo"}, nil, nil, nil, "", "", "local", true)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify settings.local.json was NOT created
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	if _, err := os.Stat(settingsPath); !os.IsNotExist(err) {
		t.Error("settings.local.json should not be created in dry-run mode")
	}
}

func TestIntegration_LinkHooksWithSkillsAndMCP(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with skills, MCP servers, and hooks
	repoPath := createTestRepoWithHooks(t, pluginsDir, "full-repo", []testPlugin{
		{
			name:   "full-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testHook{
		{event: "Stop", matcher: "", hType: "command", command: "./verify.sh"},
	})

	// Add MCP servers to plugin.json
	mcpJSON := `{"mcpServers": {"full-mcp": {"type": "http", "url": "https://full.example.com"}}}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(mcpJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	hooksTargetDir := filepath.Join(t.TempDir(), ".claude")

	// Link skill, MCP server, and hooks together
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", hooksTargetDir, []string{"pdf"}, nil, nil, []string{"full-repo"}, []string{"full-mcp"}, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify skill was linked
	if _, err := os.Lstat(filepath.Join(skillsDir, "pdf")); os.IsNotExist(err) {
		t.Error("skill not linked")
	}

	// Verify MCP server was linked
	mcpData, err := mcp.ReadFile(filepath.Join(mcpTargetDir, ".mcp.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(mcpData) != 1 || mcpData[0].Name != "full-mcp" {
		t.Error("MCP server not linked correctly")
	}

	// Verify hooks were linked
	settingsData, err := os.ReadFile(filepath.Join(hooksTargetDir, "settings.local.json"))
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if !strings.Contains(string(settingsData), "Stop") {
		t.Error("hooks not linked correctly")
	}
}

// --- Agent Integration Tests ---

// testAgent defines an agent fixture for testing.
type testAgent struct {
	name        string
	description string
}

// createTestRepoWithAgents creates a test repository with agents.
func createTestRepoWithAgents(t *testing.T, pluginsDir, repoName string, plugins []testPlugin, agents []testAgent) string {
	t.Helper()
	repoPath := createTestRepo(t, pluginsDir, repoName, plugins)

	// Only add agents if there are any
	if len(agents) == 0 {
		return repoPath
	}

	// Agents are placed under the plugin source directory
	for _, p := range plugins {
		agentsDir := filepath.Join(repoPath, p.source, "agents")
		if err := os.MkdirAll(agentsDir, 0o755); err != nil {
			t.Fatal(err)
		}

		for _, a := range agents {
			// Create agent markdown file with YAML frontmatter
			content := fmt.Sprintf(`---
description: %s
---

# %s

Agent instructions here.
`, a.description, a.name)
			if err := os.WriteFile(filepath.Join(agentsDir, a.name+".md"), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	return repoPath
}

func TestIntegration_AgentDiscoveryFromPluginRepos(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with agents
	createTestRepoWithAgents(t, pluginsDir, "agents-repo", []testPlugin{
		{name: "test-plugin", source: "./skills", skills: []testSkill{{name: "dummy", description: "Dummy skill"}}},
	}, []testAgent{
		{name: "researcher", description: "Research agent"},
		{name: "coder", description: "Coding agent"},
	})

	// Discover skills (which also discovers agents)
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	if len(repos[0].Agents) != 2 {
		t.Fatalf("expected 2 agents, got %d", len(repos[0].Agents))
	}

	// Verify agent metadata
	agentNames := make(map[string]bool)
	for _, a := range repos[0].Agents {
		agentNames[a.Name] = true
		if a.RepoName != "agents-repo" {
			t.Errorf("agent %s repo = %q, want agents-repo", a.Name, a.RepoName)
		}
	}

	if !agentNames["researcher"] {
		t.Error("researcher agent not found")
	}
	if !agentNames["coder"] {
		t.Error("coder agent not found")
	}
}

func TestIntegration_LinkAgent(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with agents
	createTestRepoWithAgents(t, pluginsDir, "agents-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testAgent{
		{name: "researcher", description: "Research agent"},
	})

	// Setup link directories
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Link an agent
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, []string{"researcher"}, nil, nil, nil, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify symlink was created
	linkPath := filepath.Join(agentsDir, "researcher.md")
	target, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink() error: %v", err)
	}

	expectedTarget := filepath.Join(pluginsDir, "agents-repo", "skills", "agents", "researcher.md")
	if target != expectedTarget {
		t.Errorf("symlink target = %q, want %q", target, expectedTarget)
	}

	// Verify the agent content is accessible through the symlink
	agentContent, err := os.ReadFile(linkPath)
	if err != nil {
		t.Fatalf("reading agent through symlink: %v", err)
	}
	if !strings.Contains(string(agentContent), "Research agent") {
		t.Errorf("agent content unexpected: %s", agentContent)
	}
}

func TestIntegration_LinkAgentNotFound(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo without agents
	createTestRepo(t, pluginsDir, "no-agents-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	// Try to link non-existent agent
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, []string{"nonexistent-agent"}, nil, nil, nil, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for non-existent agent")
	}
	if !strings.Contains(err.Error(), "nonexistent-agent") {
		t.Errorf("error message should mention agent name: %v", err)
	}
}

func TestIntegration_BundleWithAgents(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with skills and agents
	createTestRepoWithAgents(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testAgent{
		{name: "researcher", description: "Research agent"},
		{name: "coder", description: "Coding agent"},
	})

	// Create bundle with skill and agents
	b := bundle.Bundle{
		Name:        "agents-bundle",
		Description: "Bundle with agents",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		Agents: []string{
			"test-repo/skills/agents/researcher.md",
			"test-repo/skills/agents/coder.md",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Load and verify the bundle
	loaded, err := bundle.Load(bundlesDir, "agents-bundle")
	if err != nil {
		t.Fatalf("bundle.Load() error: %v", err)
	}

	if len(loaded.Skills) != 1 {
		t.Errorf("expected 1 skill, got %d", len(loaded.Skills))
	}
	if len(loaded.Agents) != 2 {
		t.Errorf("expected 2 agents in bundle, got %d", len(loaded.Agents))
	}
}

func TestIntegration_LinkBundleWithAgents(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with skills and agents
	createTestRepoWithAgents(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testAgent{
		{name: "researcher", description: "Research agent"},
	})

	// Create bundle with skill and agent
	b := bundle.Bundle{
		Name:        "full-bundle",
		Description: "Bundle with agents",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		Agents: []string{
			"test-repo/skills/agents/researcher.md",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Link the bundle
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()

	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, ".", ".claude", nil, nil, nil, nil, nil, nil, []string{"full-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify skill was linked
	skillLink := filepath.Join(skillsDir, "pdf")
	if _, err := os.Lstat(skillLink); os.IsNotExist(err) {
		t.Error("skill symlink was not created")
	}

	// Verify agent was linked
	agentLink := filepath.Join(agentsDir, "researcher.md")
	if _, err := os.Lstat(agentLink); os.IsNotExist(err) {
		t.Error("agent symlink was not created")
	}
}

// --- LSP Server Integration Tests ---

// testLSPServer defines an LSP server fixture for testing.
type testLSPServer struct {
	name                string
	command             string
	args                []string
	extensionToLanguage map[string]string
}

// createTestRepoWithLSP creates a test repository with LSP servers defined.
func createTestRepoWithLSP(t *testing.T, pluginsDir, repoName string, plugins []testPlugin, lspServers []testLSPServer) string {
	t.Helper()
	repoPath := createTestRepo(t, pluginsDir, repoName, plugins)

	// Only add LSP servers to plugin.json if there are servers
	if len(lspServers) == 0 {
		return repoPath
	}

	// Build lspServers object
	var serverEntries []string
	for _, s := range lspServers {
		var fields []string
		fields = append(fields, fmt.Sprintf(`"command": %q`, s.command))
		if len(s.args) > 0 {
			argsJSON, _ := json.Marshal(s.args)
			fields = append(fields, fmt.Sprintf(`"args": %s`, argsJSON))
		}
		if len(s.extensionToLanguage) > 0 {
			extJSON, _ := json.Marshal(s.extensionToLanguage)
			fields = append(fields, fmt.Sprintf(`"extensionToLanguage": %s`, extJSON))
		}
		serverEntries = append(serverEntries, fmt.Sprintf(`%q: {%s}`, s.name, strings.Join(fields, ", ")))
	}

	lspServersJSON := fmt.Sprintf(`{%s}`, strings.Join(serverEntries, ", "))
	pluginJSON := fmt.Sprintf(`{"lspServers": %s}`, lspServersJSON)
	pluginPath := filepath.Join(repoPath, ".claude-plugin", "plugin.json")
	if err := os.WriteFile(pluginPath, []byte(pluginJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	return repoPath
}

func TestIntegration_LSPDiscoveryFromPluginRepos(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with LSP servers
	createTestRepoWithLSP(t, pluginsDir, "lsp-repo", []testPlugin{
		{name: "test-plugin", source: "./skills", skills: []testSkill{{name: "dummy", description: "Dummy skill"}}},
	}, []testLSPServer{
		{name: "go", command: "gopls", args: []string{"serve"}, extensionToLanguage: map[string]string{".go": "go"}},
		{name: "typescript", command: "typescript-language-server", args: []string{"--stdio"}, extensionToLanguage: map[string]string{".ts": "typescript"}},
	})

	// Discover LSP servers
	servers, _, err := lsp.LoadAllServers(pluginsDir)
	if err != nil {
		t.Fatalf("LoadAllServers() error: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 LSP servers, got %d", len(servers))
	}
}

func TestIntegration_LinkLSPServer(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo with LSP servers
	createTestRepoWithLSP(t, pluginsDir, "lsp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	}, []testLSPServer{
		{name: "go", command: "gopls", args: []string{"serve"}, extensionToLanguage: map[string]string{".go": "go"}},
	})

	// Setup link directories
	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()

	// Link an LSP server
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, lspTargetDir, ".claude", nil, nil, nil, nil, nil, []string{"go"}, nil, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify .lsp.json was created
	lspPath := filepath.Join(lspTargetDir, ".lsp.json")
	if _, err := os.Stat(lspPath); os.IsNotExist(err) {
		t.Fatal(".lsp.json was not created")
	}

	// Read and verify contents
	servers, err := lsp.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if len(servers) != 1 {
		t.Fatalf("expected 1 server in .lsp.json, got %d", len(servers))
	}
	if servers[0].Name != "go" {
		t.Errorf("server name = %q, want go", servers[0].Name)
	}
	if servers[0].Command != "gopls" {
		t.Errorf("server command = %q, want gopls", servers[0].Command)
	}
}

func TestIntegration_LinkLSPServerNotFound(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create repo without LSP servers
	createTestRepo(t, pluginsDir, "no-lsp-repo", []testPlugin{
		{name: "p", source: "./skills", skills: []testSkill{{name: "s", description: "d"}}},
	})

	skillsDir := filepath.Join(t.TempDir(), ".claude", "skills")
	commandsDir := filepath.Join(t.TempDir(), ".claude", "commands")
	agentsDir := filepath.Join(t.TempDir(), ".claude", "agents")
	mcpTargetDir := t.TempDir()
	lspTargetDir := t.TempDir()

	// Try to link non-existent LSP server
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsDir, mcpTargetDir, lspTargetDir, ".claude", nil, nil, nil, nil, nil, []string{"nonexistent-lsp"}, nil, "", "", "local", false)
	if err == nil {
		t.Fatal("expected error for non-existent LSP server")
	}
	if !strings.Contains(err.Error(), "nonexistent-lsp") {
		t.Errorf("error message should mention server name: %v", err)
	}
}

func TestIntegration_BundleWithLSPServers(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create repo with skills and LSP servers
	createTestRepoWithLSP(t, pluginsDir, "test-repo", []testPlugin{
		{
			name:   "test-plugin",
			source: "./skills",
			skills: []testSkill{{name: "pdf", description: "PDF tools"}},
		},
	}, []testLSPServer{
		{name: "go", command: "gopls"},
		{name: "typescript", command: "typescript-language-server"},
	})

	// Create bundle with skill and LSP servers
	b := bundle.Bundle{
		Name:        "lsp-bundle",
		Description: "Bundle with LSP servers",
		Skills: []string{
			"test-repo/skills/pdf",
		},
		LSPServers: []string{
			"go",
			"typescript",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Load and verify the bundle
	loaded, err := bundle.Load(bundlesDir, "lsp-bundle")
	if err != nil {
		t.Fatalf("bundle.Load() error: %v", err)
	}

	if len(loaded.Skills) != 1 {
		t.Errorf("expected 1 skill, got %d", len(loaded.Skills))
	}
	if len(loaded.LSPServers) != 2 {
		t.Errorf("expected 2 LSP servers in bundle, got %d", len(loaded.LSPServers))
	}
}

// --- Full Workflow Integration Tests ---

// TestIntegration_AllSixResourceTypes tests linking all six resource types together.
func TestIntegration_AllSixResourceTypes(t *testing.T) {
	_, _, pluginsDir, bundlesDir := setupIntegrationEnv(t)

	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Create a comprehensive test repository with all resource types
	repoPath := createTestRepo(t, pluginsDir, "full-repo", []testPlugin{
		{
			name:        "full-plugin",
			description: "Plugin with all resource types",
			source:      "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
				{name: "docx", description: "Word tools"},
			},
			commands: []testCommand{
				{name: "review", description: "Code review"},
				{name: "analyze", description: "Analysis"},
			},
		},
	})

	// Add agents
	agentsDir := filepath.Join(repoPath, "skills", "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, agent := range []testAgent{
		{name: "researcher", description: "Research agent"},
		{name: "coder", description: "Coding agent"},
	} {
		content := fmt.Sprintf("---\ndescription: %s\n---\n\n# %s\n", agent.description, agent.name)
		if err := os.WriteFile(filepath.Join(agentsDir, agent.name+".md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Add hooks
	hooksDir := filepath.Join(repoPath, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hooksJSON := `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "./verify.sh"}]}]}}`
	if err := os.WriteFile(filepath.Join(hooksDir, "hooks.json"), []byte(hooksJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Add MCP and LSP servers to plugin.json (spec-compliant)
	pluginJSON := `{
		"mcpServers": {"github-tools": {"type": "stdio", "command": "npx", "args": ["-y", "@github/mcp"]}},
		"lspServers": {"go": {"command": "gopls", "args": ["serve"]}}
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "plugin.json"), []byte(pluginJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create a bundle with all six resource types
	b := bundle.Bundle{
		Name:        "complete-bundle",
		Description: "Bundle with all six resource types",
		Skills: []string{
			"full-repo/skills/pdf",
			"full-repo/skills/docx",
		},
		Commands: []string{
			"full-repo/skills/commands/review.md",
			"full-repo/skills/commands/analyze.md",
		},
		Agents: []string{
			"full-repo/skills/agents/researcher.md",
			"full-repo/skills/agents/coder.md",
		},
		Hooks: []string{
			"full-repo",
		},
		MCPServers: []string{
			"github-tools",
		},
		LSPServers: []string{
			"go",
		},
	}
	if err := bundle.Save(bundlesDir, b); err != nil {
		t.Fatal(err)
	}

	// Setup link directories
	projectDir := t.TempDir()
	skillsDir := filepath.Join(projectDir, ".claude", "skills")
	commandsDir := filepath.Join(projectDir, ".claude", "commands")
	agentsLinkDir := filepath.Join(projectDir, ".claude", "agents")
	hooksTargetDir := filepath.Join(projectDir, ".claude")

	// Link the bundle
	err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, agentsLinkDir, projectDir, projectDir, hooksTargetDir, nil, nil, nil, nil, nil, nil, []string{"complete-bundle"}, "", "", "local", false)
	if err != nil {
		t.Fatalf("runLinkNonInteractive() error: %v", err)
	}

	// Verify skills were linked
	for _, skillName := range []string{"pdf", "docx"} {
		linkPath := filepath.Join(skillsDir, skillName)
		if _, err := os.Lstat(linkPath); os.IsNotExist(err) {
			t.Errorf("skill %s was not linked", skillName)
		}
	}

	// Verify commands were linked
	for _, cmdName := range []string{"review", "analyze"} {
		linkPath := filepath.Join(commandsDir, cmdName+".md")
		if _, err := os.Lstat(linkPath); os.IsNotExist(err) {
			t.Errorf("command %s was not linked", cmdName)
		}
	}

	// Verify agents were linked
	for _, agentName := range []string{"researcher", "coder"} {
		linkPath := filepath.Join(agentsLinkDir, agentName+".md")
		if _, err := os.Lstat(linkPath); os.IsNotExist(err) {
			t.Errorf("agent %s was not linked", agentName)
		}
	}

	// Verify hooks were linked
	settingsPath := filepath.Join(hooksTargetDir, "settings.local.json")
	settingsData, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("hooks settings file not created: %v", err)
	}
	if !strings.Contains(string(settingsData), "Stop") {
		t.Error("hooks not linked correctly")
	}

	// Verify MCP servers were linked
	mcpPath := filepath.Join(projectDir, ".mcp.json")
	mcpServers, err := mcp.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("MCP file not created: %v", err)
	}
	if len(mcpServers) != 1 || mcpServers[0].Name != "github-tools" {
		t.Error("MCP server not linked correctly")
	}

	// Verify LSP servers were linked
	lspPath := filepath.Join(projectDir, ".lsp.json")
	lspServers, err := lsp.ReadFile(lspPath)
	if err != nil {
		t.Fatalf("LSP file not created: %v", err)
	}
	if len(lspServers) != 1 || lspServers[0].Name != "go" {
		t.Error("LSP server not linked correctly")
	}

	t.Log("Successfully linked all six resource types from bundle")
}

// TestIntegration_ListWithAllResourceTypes verifies the list command shows all resource types.
func TestIntegration_ListWithAllResourceTypes(t *testing.T) {
	_, _, pluginsDir, _ := setupIntegrationEnv(t)

	// Create a comprehensive test repository
	repoPath := createTestRepo(t, pluginsDir, "list-test-repo", []testPlugin{
		{
			name:   "list-plugin",
			source: "./skills",
			skills: []testSkill{
				{name: "pdf", description: "PDF tools"},
			},
			commands: []testCommand{
				{name: "review", description: "Code review"},
			},
		},
	})

	// Add agents
	agentsDir := filepath.Join(repoPath, "skills", "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	agentContent := "---\ndescription: Research agent\n---\n\n# researcher\n"
	if err := os.WriteFile(filepath.Join(agentsDir, "researcher.md"), []byte(agentContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// Discover all resources
	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverSkills() error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	// Verify skills
	skills := plugin.ResolveSkills(repos[0])
	if len(skills) != 1 || skills[0].Name != "pdf" {
		t.Errorf("skills not discovered correctly: %v", skills)
	}

	// Verify commands
	commands := plugin.ResolveCommands(repos[0])
	if len(commands) != 1 || commands[0].Name != "review" {
		t.Errorf("commands not discovered correctly: %v", commands)
	}

	// Verify agents
	if len(repos[0].Agents) != 1 || repos[0].Agents[0].Name != "researcher" {
		t.Errorf("agents not discovered correctly: %v", repos[0].Agents)
	}
}
