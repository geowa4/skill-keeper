package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geowa4/skill-keeper/internal/bundle"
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
	mcpTargetDir := t.TempDir()
	matches := findSkillMatches(repos, "pdf", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match for 'pdf', got %d", len(matches))
	}

	if err := runLinkNonInteractive(pluginsDir, linkDir, commandsDir, mcpTargetDir, []string{"pdf"}, nil, nil, nil, "", "", false); err != nil {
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
	mcpTargetDir := t.TempDir()
	matches := findCommandMatches(repos, "review", "")
	if len(matches) != 1 {
		t.Fatalf("expected 1 match for 'review', got %d", len(matches))
	}

	if err := runLinkNonInteractive(pluginsDir, skillsDir, commandsDir, mcpTargetDir, nil, []string{"review"}, nil, nil, "", "", false); err != nil {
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
