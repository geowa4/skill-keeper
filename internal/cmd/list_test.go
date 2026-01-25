package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
	"github.com/spf13/viper"
)

func setupListTestPlugins(t *testing.T) string {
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
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "pdf", "SKILL.md"), []byte("# PDF\n\nPDF manipulation and form filling"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "docx", "SKILL.md"), []byte("# DOCX\n\nDocument creation and editing"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "skills", "commands", "review.md"), []byte("# Review\n\nCode review command"), 0644); err != nil {
		t.Fatal(err)
	}

	return pluginsDir
}

func TestListPlainOutput(t *testing.T) {
	pluginsDir := setupListTestPlugins(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	for _, repo := range repos {
		for _, p := range repo.Marketplace.Plugins {
			// List skills
			skills := resolvePluginSkills(repo, p)
			for _, s := range skills {
				parts := []string{repo.Name, p.Name, "skill", s.Name, s.Description}
				buf.WriteString(strings.Join(parts, "\t") + "\n")
			}

			// List commands
			commands := resolvePluginCommands(repo, p)
			for _, c := range commands {
				parts := []string{repo.Name, p.Name, "command", c.Name, c.Description}
				buf.WriteString(strings.Join(parts, "\t") + "\n")
			}
		}
	}

	output := buf.String()
	if !strings.Contains(output, "test-skills\tdoc-skills\tskill\tpdf\tPDF manipulation and form filling") {
		t.Errorf("expected pdf skill in plain output, got:\n%s", output)
	}
	if !strings.Contains(output, "test-skills\tdoc-skills\tskill\tdocx\tDocument creation and editing") {
		t.Errorf("expected docx skill in plain output, got:\n%s", output)
	}
	if !strings.Contains(output, "test-skills\tdoc-skills\tcommand\treview\tCode review command") {
		t.Errorf("expected review command in plain output, got:\n%s", output)
	}
}

func TestListJSONOutput(t *testing.T) {
	pluginsDir := setupListTestPlugins(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	var items []itemJSON
	for _, repo := range repos {
		for _, p := range repo.Marketplace.Plugins {
			// Add skills
			skills := plugin.ResolveSkills(repo)
			for _, s := range skills {
				if s.PluginName != p.Name {
					continue
				}
				items = append(items, itemJSON{
					Repository:  repo.Name,
					Plugin:      p.Name,
					Type:        "skill",
					Name:        s.Name,
					Description: s.Description,
				})
			}

			// Add commands
			commands := plugin.ResolveCommands(repo)
			for _, c := range commands {
				if c.PluginName != p.Name {
					continue
				}
				items = append(items, itemJSON{
					Repository:  repo.Name,
					Plugin:      p.Name,
					Type:        "command",
					Name:        c.Name,
					Description: c.Description,
				})
			}
		}
	}

	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	output := string(data)
	if !strings.Contains(output, `"repository": "test-skills"`) {
		t.Errorf("expected repository in JSON, got:\n%s", output)
	}
	if !strings.Contains(output, `"type": "skill"`) {
		t.Errorf("expected skill type in JSON, got:\n%s", output)
	}
	if !strings.Contains(output, `"name": "pdf"`) {
		t.Errorf("expected pdf skill in JSON, got:\n%s", output)
	}
	if !strings.Contains(output, `"description": "PDF manipulation and form filling"`) {
		t.Errorf("expected skill description in JSON, got:\n%s", output)
	}
	if !strings.Contains(output, `"type": "command"`) {
		t.Errorf("expected command type in JSON, got:\n%s", output)
	}
	if !strings.Contains(output, `"name": "review"`) {
		t.Errorf("expected review command in JSON, got:\n%s", output)
	}
	if !strings.Contains(output, `"description": "Code review command"`) {
		t.Errorf("expected command description in JSON, got:\n%s", output)
	}
}

func TestListTreeOutput(t *testing.T) {
	pluginsDir := setupListTestPlugins(t)

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	for _, repo := range repos {
		buf.WriteString(repo.Name + "\n")
		for pi, p := range repo.Marketplace.Plugins {
			isLastPlugin := pi == len(repo.Marketplace.Plugins)-1
			pluginPrefix := "├── "
			childPrefix := "│   "
			if isLastPlugin {
				pluginPrefix = "└── "
				childPrefix = "    "
			}
			buf.WriteString(pluginPrefix + p.Name + "\n")

			skills := resolvePluginSkills(repo, p)
			commands := resolvePluginCommands(repo, p)
			totalItems := len(skills) + len(commands)
			itemIndex := 0

			// Display skills
			for _, s := range skills {
				itemIndex++
				isLastItem := itemIndex == totalItems
				itemPrefix := "├── "
				if isLastItem {
					itemPrefix = "└── "
				}
				if s.Description != "" {
					buf.WriteString(childPrefix + itemPrefix + s.Name + " - " + s.Description + "\n")
				} else {
					buf.WriteString(childPrefix + itemPrefix + s.Name + "\n")
				}
			}

			// Display commands with [cmd] indicator
			for _, c := range commands {
				itemIndex++
				isLastItem := itemIndex == totalItems
				itemPrefix := "├── "
				if isLastItem {
					itemPrefix = "└── "
				}
				if c.Description != "" {
					buf.WriteString(childPrefix + itemPrefix + "[cmd] " + c.Name + " - " + c.Description + "\n")
				} else {
					buf.WriteString(childPrefix + itemPrefix + "[cmd] " + c.Name + "\n")
				}
			}
		}
	}

	output := buf.String()
	if !strings.Contains(output, "test-skills") {
		t.Errorf("expected repo name in tree output")
	}
	if !strings.Contains(output, "└── doc-skills") {
		t.Errorf("expected plugin in tree output, got:\n%s", output)
	}
	if !strings.Contains(output, "pdf - PDF manipulation and form filling") {
		t.Errorf("expected pdf skill in tree output, got:\n%s", output)
	}
	if !strings.Contains(output, "docx - Document creation and editing") {
		t.Errorf("expected docx skill in tree output, got:\n%s", output)
	}
	if !strings.Contains(output, "[cmd] review - Code review command") {
		t.Errorf("expected review command with [cmd] indicator in tree output, got:\n%s", output)
	}
	if !strings.Contains(output, "└── [cmd] review") {
		t.Errorf("expected review command as last item in tree output, got:\n%s", output)
	}
}

func TestListRepoFilter(t *testing.T) {
	pluginsDir := setupListTestPlugins(t)

	// Add second repo
	repoPath2 := filepath.Join(pluginsDir, "other-skills")
	for _, dir := range []string{
		filepath.Join(repoPath2, ".git"),
		filepath.Join(repoPath2, ".claude-plugin"),
		filepath.Join(repoPath2, "skills", "other"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	marketplace2 := `{
		"name": "other-skills",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [{"name": "other-plugin", "description": "Other", "source": "./skills", "skills": ["./other"]}]
	}`
	if err := os.WriteFile(filepath.Join(repoPath2, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(repos) != 2 {
		t.Fatalf("expected 2 repos before filter, got %d", len(repos))
	}

	// Apply repo filter
	var filtered []plugin.Repository
	for _, r := range repos {
		if r.Name == "test-skills" {
			filtered = append(filtered, r)
		}
	}

	if len(filtered) != 1 {
		t.Fatalf("expected 1 repo after filter, got %d", len(filtered))
	}
	if filtered[0].Name != "test-skills" {
		t.Errorf("expected 'test-skills', got '%s'", filtered[0].Name)
	}
}

func TestListPluginFilter(t *testing.T) {
	pluginsDir := t.TempDir()

	repoPath := filepath.Join(pluginsDir, "multi-plugin")
	for _, dir := range []string{
		filepath.Join(repoPath, ".git"),
		filepath.Join(repoPath, ".claude-plugin"),
		filepath.Join(repoPath, "skills", "a"),
		filepath.Join(repoPath, "examples", "b"),
	} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marketplace := `{
		"name": "multi-plugin",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{"name": "tools", "description": "Tools", "source": "./skills", "skills": ["./a"]},
			{"name": "examples", "description": "Examples", "source": "./examples", "skills": ["./b"]}
		]
	}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := plugin.DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatal(err)
	}

	// Apply plugin filter
	for i := range repos {
		var filtered []plugin.Plugin
		for _, p := range repos[i].Marketplace.Plugins {
			if p.Name == "tools" {
				filtered = append(filtered, p)
			}
		}
		repos[i].Marketplace.Plugins = filtered
	}

	if len(repos[0].Marketplace.Plugins) != 1 {
		t.Fatalf("expected 1 plugin after filter, got %d", len(repos[0].Marketplace.Plugins))
	}
	if repos[0].Marketplace.Plugins[0].Name != "tools" {
		t.Errorf("expected 'tools', got '%s'", repos[0].Marketplace.Plugins[0].Name)
	}
}

func TestListCommand_Integration(t *testing.T) {
	pluginsDir := setupListTestPlugins(t)
	viper.Set("plugins-dir", pluginsDir)
	defer viper.Reset()

	// Test that the command runs without error
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"list", "--json"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("list command failed: %v", err)
	}
}
