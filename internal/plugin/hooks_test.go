package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseHooks_FileNotExist(t *testing.T) {
	hooks, err := ParseHooks("/nonexistent/repo/path")
	if err != nil {
		t.Fatalf("expected no error for nonexistent file, got: %v", err)
	}
	if len(hooks) != 0 {
		t.Errorf("expected empty hooks slice, got %d hooks", len(hooks))
	}
}

func TestParseHooks_ValidFile(t *testing.T) {
	tmpDir := t.TempDir()
	repoPath := filepath.Join(tmpDir, "test-repo")
	hooksDir := filepath.Join(repoPath, "hooks")
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := `{
		"description": "Test hooks for quality control",
		"hooks": {
			"PreToolUse": [
				{
					"matcher": "Bash",
					"hooks": [
						{"type": "command", "command": "echo 'pre-bash'", "timeout": 5}
					]
				}
			],
			"Stop": [
				{
					"hooks": [
						{"type": "command", "command": "./verify.sh", "timeout": 30}
					]
				}
			],
			"PostToolUse": [
				{
					"matcher": "Write",
					"hooks": [
						{"type": "prompt", "prompt": "Review the changes"}
					]
				}
			]
		}
	}`
	if err := os.WriteFile(filepath.Join(hooksDir, "hooks.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	hooks, err := ParseHooks(repoPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hooks) != 3 {
		t.Fatalf("expected 3 hooks, got %d", len(hooks))
	}

	// Verify each hook type was parsed correctly
	foundPreToolUse := false
	foundStop := false
	foundPostToolUse := false

	for _, h := range hooks {
		switch h.Event {
		case "PreToolUse":
			foundPreToolUse = true
			if h.Matcher != "Bash" {
				t.Errorf("PreToolUse matcher = %q, want Bash", h.Matcher)
			}
			if h.Type != "command" {
				t.Errorf("PreToolUse type = %q, want command", h.Type)
			}
			if h.Command != "echo 'pre-bash'" {
				t.Errorf("PreToolUse command = %q, want echo 'pre-bash'", h.Command)
			}
			if h.Timeout != 5 {
				t.Errorf("PreToolUse timeout = %d, want 5", h.Timeout)
			}
		case "Stop":
			foundStop = true
			if h.Matcher != "" {
				t.Errorf("Stop matcher = %q, want empty", h.Matcher)
			}
			if h.Command != "./verify.sh" {
				t.Errorf("Stop command = %q, want ./verify.sh", h.Command)
			}
			if h.Timeout != 30 {
				t.Errorf("Stop timeout = %d, want 30", h.Timeout)
			}
		case "PostToolUse":
			foundPostToolUse = true
			if h.Matcher != "Write" {
				t.Errorf("PostToolUse matcher = %q, want Write", h.Matcher)
			}
			if h.Type != "prompt" {
				t.Errorf("PostToolUse type = %q, want prompt", h.Type)
			}
			if h.Prompt != "Review the changes" {
				t.Errorf("PostToolUse prompt = %q, want Review the changes", h.Prompt)
			}
		}

		// All hooks should have correct repo name
		if h.RepoName != "test-repo" {
			t.Errorf("hook repo = %q, want test-repo", h.RepoName)
		}
		if h.Description != "Test hooks for quality control" {
			t.Errorf("hook description = %q, want 'Test hooks for quality control'", h.Description)
		}
	}

	if !foundPreToolUse {
		t.Error("PreToolUse hook not found")
	}
	if !foundStop {
		t.Error("Stop hook not found")
	}
	if !foundPostToolUse {
		t.Error("PostToolUse hook not found")
	}
}

func TestParseHooks_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	repoPath := filepath.Join(tmpDir, "test-repo")
	hooksDir := filepath.Join(repoPath, "hooks")
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(hooksDir, "hooks.json"), []byte("not valid json"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := ParseHooks(repoPath)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestHasHooks_True(t *testing.T) {
	tmpDir := t.TempDir()
	repoPath := filepath.Join(tmpDir, "test-repo")
	hooksDir := filepath.Join(repoPath, "hooks")
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooksDir, "hooks.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}

	if !HasHooks(repoPath) {
		t.Error("expected HasHooks to return true")
	}
}

func TestHasHooks_False(t *testing.T) {
	tmpDir := t.TempDir()
	repoPath := filepath.Join(tmpDir, "test-repo")
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		t.Fatal(err)
	}

	if HasHooks(repoPath) {
		t.Error("expected HasHooks to return false")
	}
}

func TestDiscoverHooks_MultipleRepos(t *testing.T) {
	pluginsDir := t.TempDir()

	// Create first repo with hooks
	repo1Path := filepath.Join(pluginsDir, "repo1")
	if err := os.MkdirAll(filepath.Join(repo1Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo1Path, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	marketplace := `{"name": "repo1", "owner": {"name": "Test", "email": "test@example.com"}, "plugins": []}`
	if err := os.WriteFile(filepath.Join(repo1Path, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo1Path, "hooks"), 0755); err != nil {
		t.Fatal(err)
	}
	hooks1 := `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "./verify.sh"}]}]}}`
	if err := os.WriteFile(filepath.Join(repo1Path, "hooks", "hooks.json"), []byte(hooks1), 0644); err != nil {
		t.Fatal(err)
	}

	// Create second repo with hooks
	repo2Path := filepath.Join(pluginsDir, "repo2")
	if err := os.MkdirAll(filepath.Join(repo2Path, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo2Path, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	marketplace2 := `{"name": "repo2", "owner": {"name": "Test", "email": "test@example.com"}, "plugins": []}`
	if err := os.WriteFile(filepath.Join(repo2Path, ".claude-plugin", "marketplace.json"), []byte(marketplace2), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo2Path, "hooks"), 0755); err != nil {
		t.Fatal(err)
	}
	hooks2 := `{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "echo 'pre'"}]}]}}`
	if err := os.WriteFile(filepath.Join(repo2Path, "hooks", "hooks.json"), []byte(hooks2), 0644); err != nil {
		t.Fatal(err)
	}

	hooks, err := DiscoverHooks(pluginsDir)
	if err != nil {
		t.Fatalf("DiscoverHooks() error: %v", err)
	}

	if len(hooks) != 2 {
		t.Fatalf("expected 2 hooks from 2 repos, got %d", len(hooks))
	}

	// Verify hooks from different repos
	foundRepo1 := false
	foundRepo2 := false
	for _, h := range hooks {
		if h.RepoName == "repo1" {
			foundRepo1 = true
		}
		if h.RepoName == "repo2" {
			foundRepo2 = true
		}
	}
	if !foundRepo1 {
		t.Error("hooks from repo1 not found")
	}
	if !foundRepo2 {
		t.Error("hooks from repo2 not found")
	}
}

func TestResolveHooks_FromRepository(t *testing.T) {
	tmpDir := t.TempDir()
	repoPath := filepath.Join(tmpDir, "test-repo")

	// Create repo structure
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, ".claude-plugin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoPath, "hooks"), 0755); err != nil {
		t.Fatal(err)
	}

	marketplace := `{"name": "test-repo", "owner": {"name": "Test", "email": "test@example.com"}, "plugins": []}`
	if err := os.WriteFile(filepath.Join(repoPath, ".claude-plugin", "marketplace.json"), []byte(marketplace), 0644); err != nil {
		t.Fatal(err)
	}

	hooksJSON := `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "./verify.sh"}]}]}}`
	if err := os.WriteFile(filepath.Join(repoPath, "hooks", "hooks.json"), []byte(hooksJSON), 0644); err != nil {
		t.Fatal(err)
	}

	// Parse marketplace to create Repository struct
	m, err := ParseMarketplace(repoPath)
	if err != nil {
		t.Fatal(err)
	}

	repo := Repository{
		Name:        filepath.Base(repoPath),
		Path:        repoPath,
		Marketplace: m,
	}

	hooks := ResolveHooks(repo)
	if len(hooks) != 1 {
		t.Fatalf("expected 1 hook, got %d", len(hooks))
	}

	if hooks[0].Event != "Stop" {
		t.Errorf("hook event = %q, want Stop", hooks[0].Event)
	}
	if hooks[0].Command != "./verify.sh" {
		t.Errorf("hook command = %q, want ./verify.sh", hooks[0].Command)
	}
}

func TestParseHooksForPlugin_PluginLevelHooks(t *testing.T) {
	tmpDir := t.TempDir()
	repoPath := filepath.Join(tmpDir, "test-repo")
	pluginPath := filepath.Join(repoPath, "my-plugin", "hooks")
	if err := os.MkdirAll(pluginPath, 0755); err != nil {
		t.Fatal(err)
	}

	hooksJSON := `{"hooks": {"PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "echo 'plugin hook'"}]}]}}`
	if err := os.WriteFile(filepath.Join(pluginPath, "hooks.json"), []byte(hooksJSON), 0644); err != nil {
		t.Fatal(err)
	}

	hooks, err := ParseHooksForPlugin(repoPath, "my-plugin", "my-plugin-name")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hooks) != 1 {
		t.Fatalf("expected 1 hook, got %d", len(hooks))
	}

	if hooks[0].PluginName != "my-plugin-name" {
		t.Errorf("hook plugin name = %q, want my-plugin-name", hooks[0].PluginName)
	}
	if hooks[0].Event != "PreToolUse" {
		t.Errorf("hook event = %q, want PreToolUse", hooks[0].Event)
	}
}
