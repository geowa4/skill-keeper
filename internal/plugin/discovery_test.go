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
		{
			name:     "YAML frontmatter with description",
			content:  "---\nname: pdf\ndescription: Comprehensive PDF manipulation toolkit\n---\n# PDF Processing Guide\n\nSome content.",
			expected: "Comprehensive PDF manipulation toolkit",
		},
		{
			name:     "YAML frontmatter with quoted description",
			content:  "---\ndescription: \"Quoted description here\"\n---\n# Skill",
			expected: "Quoted description here",
		},
		{
			name:     "YAML frontmatter with single-quoted description",
			content:  "---\ndescription: 'Single quoted description'\n---\n# Skill",
			expected: "Single quoted description",
		},
		{
			name:     "YAML frontmatter without description field",
			content:  "---\nname: my-skill\nversion: 1.0\n---\n# My Skill\n\nFallback content.",
			expected: "",
		},
		{
			name:     "YAML frontmatter long description truncated",
			content:  "---\ndescription: This is a very long description that exceeds eighty characters and should be truncated to keep output clean.\n---\n# Skill",
			expected: "This is a very long description that exceeds eighty characters and should be...",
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

func setupTestRepoWithCommands(t *testing.T, pluginsDir, repoName string, marketplace string, skills map[string]string, commands map[string]string) string {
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
	for commandPath, content := range commands {
		dir := filepath.Dir(filepath.Join(repoPath, commandPath))
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repoPath, commandPath), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return repoPath
}

func TestResolveCommands(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool commands",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	repoPath := setupTestRepoWithCommands(t, pluginsDir, "test-repo", marketplace, nil, map[string]string{
		"plugins/commands/review.md":  "# Review Command\n\nReview code and provide feedback",
		"plugins/commands/deploy.md":  "# Deploy Command\n\nDeploy application to production",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	commands := ResolveCommands(repo)

	if len(commands) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(commands))
	}

	// Commands should be sorted by filename order (deploy, review)
	if commands[0].Name != "deploy" {
		t.Errorf("expected first command name 'deploy', got '%s'", commands[0].Name)
	}
	if commands[0].Description != "Deploy application to production" {
		t.Errorf("expected description 'Deploy application to production', got '%s'", commands[0].Description)
	}
	if commands[0].RepoName != "test-repo" {
		t.Errorf("expected repo name 'test-repo', got '%s'", commands[0].RepoName)
	}
	if commands[0].PluginName != "tools" {
		t.Errorf("expected plugin name 'tools', got '%s'", commands[0].PluginName)
	}

	if commands[1].Name != "review" {
		t.Errorf("expected second command name 'review', got '%s'", commands[1].Name)
	}
	if commands[1].Description != "Review code and provide feedback" {
		t.Errorf("expected description 'Review code and provide feedback', got '%s'", commands[1].Description)
	}
}

func TestResolveCommands_NoCommandsDir(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool skills",
				"source": "./skills",
				"skills": ["./pdf"]
			}
		]
	}`
	repoPath := setupTestRepo(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"skills/pdf": "# PDF\n\nPDF manipulation",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	commands := ResolveCommands(repo)

	if len(commands) != 0 {
		t.Errorf("expected 0 commands when commands/ doesn't exist, got %d", len(commands))
	}
}

func TestResolveCommands_EmptyCommandsDir(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool commands",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, "plugins", "commands"), 0755); err != nil {
		t.Fatal(err)
	}

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	commands := ResolveCommands(repo)

	if len(commands) != 0 {
		t.Errorf("expected 0 commands in empty commands/ dir, got %d", len(commands))
	}
}

func TestResolveCommands_IgnoresNonMdFiles(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool commands",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	repoPath := setupTestRepoWithCommands(t, pluginsDir, "test-repo", marketplace, nil, map[string]string{
		"plugins/commands/review.md":     "# Review\n\nReview code",
		"plugins/commands/README.txt":    "This is not a command",
		"plugins/commands/script.sh":     "#!/bin/bash",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	commands := ResolveCommands(repo)

	if len(commands) != 1 {
		t.Errorf("expected 1 command (only .md files), got %d", len(commands))
	}
	if len(commands) > 0 && commands[0].Name != "review" {
		t.Errorf("expected command name 'review', got '%s'", commands[0].Name)
	}
}

func TestResolveCommands_MultiplePlugins(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "plugin-a",
				"description": "Plugin A",
				"source": "./plugin-a",
				"skills": []
			},
			{
				"name": "plugin-b",
				"description": "Plugin B",
				"source": "./plugin-b",
				"skills": []
			}
		]
	}`
	repoPath := setupTestRepoWithCommands(t, pluginsDir, "test-repo", marketplace, nil, map[string]string{
		"plugin-a/commands/cmd-a.md": "# Command A\n\nCommand from plugin A",
		"plugin-b/commands/cmd-b.md": "# Command B\n\nCommand from plugin B",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	commands := ResolveCommands(repo)

	if len(commands) != 2 {
		t.Fatalf("expected 2 commands from 2 plugins, got %d", len(commands))
	}

	foundA := false
	foundB := false
	for _, cmd := range commands {
		if cmd.Name == "cmd-a" && cmd.PluginName == "plugin-a" {
			foundA = true
		}
		if cmd.Name == "cmd-b" && cmd.PluginName == "plugin-b" {
			foundB = true
		}
	}

	if !foundA {
		t.Error("expected to find cmd-a from plugin-a")
	}
	if !foundB {
		t.Error("expected to find cmd-b from plugin-b")
	}
}

func TestParseCommandDescription(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "heading then description",
			content:  "# My Command\n\nThis is a command description.",
			expected: "This is a command description.",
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
			content:  "# Command\n\nThis is a very long description that exceeds eighty characters and should be truncated to keep output clean.",
			expected: "This is a very long description that exceeds eighty characters and should be...",
		},
		{
			name:     "exactly 80 chars not truncated",
			content:  "# Command\n\n12345678901234567890123456789012345678901234567890123456789012345678901234567890",
			expected: "12345678901234567890123456789012345678901234567890123456789012345678901234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cmdPath := filepath.Join(dir, "command.md")
			if tt.content != "" {
				if err := os.WriteFile(cmdPath, []byte(tt.content), 0644); err != nil {
					t.Fatal(err)
				}
			}

			var got string
			if tt.content != "" {
				got = parseCommandDescription(cmdPath)
			} else {
				got = parseCommandDescription(cmdPath)
			}

			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestParseCommandDescription_MissingFile(t *testing.T) {
	dir := t.TempDir()
	cmdPath := filepath.Join(dir, "nonexistent.md")
	got := parseCommandDescription(cmdPath)
	if got != "" {
		t.Errorf("expected empty string for missing file, got %q", got)
	}
}

// --- Agent Tests ---

func setupTestRepoWithAgents(t *testing.T, pluginsDir, repoName string, marketplace string, agents map[string]string) string {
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
	for agentPath, content := range agents {
		dir := filepath.Dir(filepath.Join(repoPath, agentPath))
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repoPath, agentPath), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return repoPath
}

func TestResolveAgents(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool agents",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	repoPath := setupTestRepoWithAgents(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"plugins/agents/researcher.md": "---\ndescription: Research and analyze topics\n---\n# Researcher Agent\n\nA research specialist.",
		"plugins/agents/coder.md":      "---\ndescription: Write and debug code\n---\n# Coder Agent\n\nA coding specialist.",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	agents := ResolveAgents(repo)

	if len(agents) != 2 {
		t.Fatalf("expected 2 agents, got %d", len(agents))
	}

	// Agents should be sorted by filename order (coder, researcher)
	if agents[0].Name != "coder" {
		t.Errorf("expected first agent name 'coder', got '%s'", agents[0].Name)
	}
	if agents[0].Description != "Write and debug code" {
		t.Errorf("expected description 'Write and debug code', got '%s'", agents[0].Description)
	}
	if agents[0].RepoName != "test-repo" {
		t.Errorf("expected repo name 'test-repo', got '%s'", agents[0].RepoName)
	}
	if agents[0].PluginName != "tools" {
		t.Errorf("expected plugin name 'tools', got '%s'", agents[0].PluginName)
	}

	if agents[1].Name != "researcher" {
		t.Errorf("expected second agent name 'researcher', got '%s'", agents[1].Name)
	}
	if agents[1].Description != "Research and analyze topics" {
		t.Errorf("expected description 'Research and analyze topics', got '%s'", agents[1].Description)
	}
}

func TestResolveAgents_NoAgentsDir(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool skills",
				"source": "./skills",
				"skills": ["./pdf"]
			}
		]
	}`
	repoPath := setupTestRepo(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"skills/pdf": "# PDF\n\nPDF manipulation",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	agents := ResolveAgents(repo)

	if len(agents) != 0 {
		t.Errorf("expected 0 agents when agents/ doesn't exist, got %d", len(agents))
	}
}

func TestResolveAgents_EmptyAgentsDir(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool agents",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	repoPath := filepath.Join(pluginsDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, "plugins", "agents"), 0755); err != nil {
		t.Fatal(err)
	}

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	agents := ResolveAgents(repo)

	if len(agents) != 0 {
		t.Errorf("expected 0 agents in empty agents/ dir, got %d", len(agents))
	}
}

func TestResolveAgents_IgnoresNonMdFiles(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "tools",
				"description": "Tool agents",
				"source": "./plugins",
				"skills": []
			}
		]
	}`
	repoPath := setupTestRepoWithAgents(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"plugins/agents/researcher.md": "---\ndescription: Research topics\n---\n# Researcher",
		"plugins/agents/README.txt":    "This is not an agent",
		"plugins/agents/script.sh":     "#!/bin/bash",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	agents := ResolveAgents(repo)

	if len(agents) != 1 {
		t.Errorf("expected 1 agent (only .md files), got %d", len(agents))
	}
	if len(agents) > 0 && agents[0].Name != "researcher" {
		t.Errorf("expected agent name 'researcher', got '%s'", agents[0].Name)
	}
}

func TestResolveAgents_MultiplePlugins(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-repo",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "plugin-a",
				"description": "Plugin A",
				"source": "./plugin-a",
				"skills": []
			},
			{
				"name": "plugin-b",
				"description": "Plugin B",
				"source": "./plugin-b",
				"skills": []
			}
		]
	}`
	repoPath := setupTestRepoWithAgents(t, pluginsDir, "test-repo", marketplace, map[string]string{
		"plugin-a/agents/agent-a.md": "---\ndescription: Agent from plugin A\n---\n# Agent A",
		"plugin-b/agents/agent-b.md": "---\ndescription: Agent from plugin B\n---\n# Agent B",
	})

	mp, _ := ParseMarketplace(repoPath)
	repo := Repository{
		Name:        "test-repo",
		Path:        repoPath,
		Marketplace: mp,
	}

	agents := ResolveAgents(repo)

	if len(agents) != 2 {
		t.Fatalf("expected 2 agents from 2 plugins, got %d", len(agents))
	}

	foundA := false
	foundB := false
	for _, agent := range agents {
		if agent.Name == "agent-a" && agent.PluginName == "plugin-a" {
			foundA = true
		}
		if agent.Name == "agent-b" && agent.PluginName == "plugin-b" {
			foundB = true
		}
	}

	if !foundA {
		t.Error("expected to find agent-a from plugin-a")
	}
	if !foundB {
		t.Error("expected to find agent-b from plugin-b")
	}
}

func TestParseAgentDescription(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "YAML frontmatter with description",
			content:  "---\ndescription: This is the agent description.\n---\n# Agent Title\n\nAgent content.",
			expected: "This is the agent description.",
		},
		{
			name:     "YAML frontmatter with quoted description",
			content:  "---\ndescription: \"Quoted description here\"\n---\n# Agent",
			expected: "Quoted description here",
		},
		{
			name:     "YAML frontmatter with single-quoted description",
			content:  "---\ndescription: 'Single quoted description'\n---\n# Agent",
			expected: "Single quoted description",
		},
		{
			name:     "no frontmatter falls back to content",
			content:  "# Agent Title\n\nThis is the first content line.",
			expected: "This is the first content line.",
		},
		{
			name:     "frontmatter without description field",
			content:  "---\nname: my-agent\n---\n# Agent\n\nFallback description.",
			expected: "",
		},
		{
			name:     "empty file",
			content:  "",
			expected: "",
		},
		{
			name:     "only frontmatter no content",
			content:  "---\ndescription: Only frontmatter\n---",
			expected: "Only frontmatter",
		},
		{
			name:     "long description truncated",
			content:  "---\ndescription: This is a very long description that exceeds eighty characters and should be truncated to keep output clean.\n---\n# Agent",
			expected: "This is a very long description that exceeds eighty characters and should be...",
		},
		{
			name:     "exactly 80 chars not truncated",
			content:  "---\ndescription: 12345678901234567890123456789012345678901234567890123456789012345678901234567890\n---",
			expected: "12345678901234567890123456789012345678901234567890123456789012345678901234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			agentPath := filepath.Join(dir, "agent.md")
			if tt.content != "" {
				if err := os.WriteFile(agentPath, []byte(tt.content), 0644); err != nil {
					t.Fatal(err)
				}
			}

			var got string
			if tt.content != "" {
				got = parseAgentDescription(agentPath)
			} else {
				got = parseAgentDescription(agentPath)
			}

			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestParseAgentDescription_MissingFile(t *testing.T) {
	dir := t.TempDir()
	agentPath := filepath.Join(dir, "nonexistent.md")
	got := parseAgentDescription(agentPath)
	if got != "" {
		t.Errorf("expected empty string for missing file, got %q", got)
	}
}

func TestDiscoverSkills_IncludesAgents(t *testing.T) {
	pluginsDir := t.TempDir()

	marketplace := `{
		"name": "test-skills",
		"owner": {"name": "Test", "email": "test@example.com"},
		"plugins": [
			{
				"name": "doc-skills",
				"description": "Document skills",
				"source": "./skills",
				"skills": ["./pdf"]
			}
		]
	}`

	// Create repo with both skills and agents
	repoPath := filepath.Join(pluginsDir, "test-skills")
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	// Create skill
	skillDir := filepath.Join(repoPath, "skills", "pdf")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# PDF\n\nPDF tools"), 0644); err != nil {
		t.Fatal(err)
	}
	// Create agent
	agentsDir := filepath.Join(repoPath, "skills", "agents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "researcher.md"), []byte("---\ndescription: Research agent\n---\n# Researcher"), 0644); err != nil {
		t.Fatal(err)
	}

	repos, err := DiscoverSkills(pluginsDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(repos))
	}

	// Verify agents are populated
	if len(repos[0].Agents) != 1 {
		t.Fatalf("expected 1 agent, got %d", len(repos[0].Agents))
	}
	if repos[0].Agents[0].Name != "researcher" {
		t.Errorf("expected agent name 'researcher', got '%s'", repos[0].Agents[0].Name)
	}
	if repos[0].Agents[0].Description != "Research agent" {
		t.Errorf("expected agent description 'Research agent', got '%s'", repos[0].Agents[0].Description)
	}
}
