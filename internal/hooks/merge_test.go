package hooks

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func TestReadSettingsFile_NotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nonexistent.json")
	hooks, err := ReadSettingsFile(path)
	if err != nil {
		t.Fatalf("expected no error for nonexistent file, got: %v", err)
	}
	if len(hooks) != 0 {
		t.Errorf("expected empty hooks slice, got %d hooks", len(hooks))
	}
}

func TestReadSettingsFile_ValidFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "settings.json")

	content := `{
		"hooks": {
			"PreToolUse": [
				{
					"matcher": "Bash",
					"hooks": [
						{"type": "command", "command": "echo 'pre'", "timeout": 5}
					]
				}
			],
			"Stop": [
				{
					"hooks": [
						{"type": "command", "command": "./verify.sh"}
					]
				}
			]
		}
	}`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	hooks, err := ReadSettingsFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hooks) != 2 {
		t.Fatalf("expected 2 hooks, got %d", len(hooks))
	}

	// Check for PreToolUse hook
	foundPreToolUse := false
	foundStop := false
	for _, h := range hooks {
		if h.Event == "PreToolUse" {
			foundPreToolUse = true
			if h.Matcher != "Bash" {
				t.Errorf("expected matcher 'Bash', got '%s'", h.Matcher)
			}
			if h.Timeout != 5 {
				t.Errorf("expected timeout 5, got %d", h.Timeout)
			}
		}
		if h.Event == "Stop" {
			foundStop = true
		}
	}
	if !foundPreToolUse {
		t.Error("expected to find PreToolUse hook")
	}
	if !foundStop {
		t.Error("expected to find Stop hook")
	}
}

func TestWriteSettingsFile_NewFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "settings.json")

	hooks := []plugin.Hook{
		{
			Event:   "PreToolUse",
			Matcher: "Bash",
			Type:    "command",
			Command: "echo 'hello'",
			Timeout: 10,
		},
	}

	if err := WriteSettingsFile(path, hooks); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Read back and verify
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	content := string(data)
	if !contains(content, "PreToolUse") {
		t.Errorf("expected 'PreToolUse' in content, got: %s", content)
	}
	if !contains(content, "Bash") {
		t.Errorf("expected 'Bash' in content, got: %s", content)
	}
	if !contains(content, "echo 'hello'") {
		t.Errorf("expected command in content, got: %s", content)
	}
}

func TestMergeInto_NewFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "settings.json")

	hooks := []plugin.Hook{
		{
			Event:   "Stop",
			Type:    "command",
			Command: "./verify.sh",
		},
	}

	conflicts, err := MergeInto(path, hooks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected no conflicts for new file, got %d", len(conflicts))
	}

	// Verify file was created
	readHooks, err := ReadSettingsFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if len(readHooks) != 1 {
		t.Fatalf("expected 1 hook, got %d", len(readHooks))
	}
}

func TestMergeInto_ExistingFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "settings.json")

	// Create initial file with one hook
	initial := []plugin.Hook{
		{
			Event:   "PreToolUse",
			Matcher: "Bash",
			Type:    "command",
			Command: "echo 'existing'",
		},
	}
	if err := WriteSettingsFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge in a new hook
	newHooks := []plugin.Hook{
		{
			Event:   "Stop",
			Type:    "command",
			Command: "./verify.sh",
		},
	}

	conflicts, err := MergeInto(path, newHooks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected no conflicts, got %d", len(conflicts))
	}

	// Verify both hooks exist
	readHooks, err := ReadSettingsFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if len(readHooks) != 2 {
		t.Fatalf("expected 2 hooks after merge, got %d", len(readHooks))
	}

	foundExisting := false
	foundNew := false
	for _, h := range readHooks {
		if h.Command == "echo 'existing'" {
			foundExisting = true
		}
		if h.Command == "./verify.sh" {
			foundNew = true
		}
	}
	if !foundExisting {
		t.Error("expected to find existing hook after merge")
	}
	if !foundNew {
		t.Error("expected to find new hook after merge")
	}
}

func TestMergeInto_ConflictDetection(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "settings.json")

	// Create initial file with a hook
	initial := []plugin.Hook{
		{
			Event:   "Stop",
			Type:    "command",
			Command: "./verify.sh",
			Timeout: 10,
		},
	}
	if err := WriteSettingsFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge same hook with different timeout (conflict)
	newHooks := []plugin.Hook{
		{
			Event:   "Stop",
			Type:    "command",
			Command: "./verify.sh",
			Timeout: 30,
		},
	}

	conflicts, err := MergeInto(path, newHooks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 1 {
		t.Errorf("expected 1 conflict, got %d", len(conflicts))
	}

	// Verify the new value won
	readHooks, err := ReadSettingsFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}
	if len(readHooks) != 1 {
		t.Fatalf("expected 1 hook after conflict merge, got %d", len(readHooks))
	}
	if readHooks[0].Timeout != 30 {
		t.Errorf("expected timeout 30 (new value wins), got %d", readHooks[0].Timeout)
	}
}

func TestMergeInto_DuplicateNoDifference(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "settings.json")

	// Create initial file with a hook
	initial := []plugin.Hook{
		{
			Event:   "Stop",
			Type:    "command",
			Command: "./verify.sh",
			Timeout: 30,
		},
	}
	if err := WriteSettingsFile(path, initial); err != nil {
		t.Fatal(err)
	}

	// Merge identical hook (should NOT be a conflict)
	newHooks := []plugin.Hook{
		{
			Event:   "Stop",
			Type:    "command",
			Command: "./verify.sh",
			Timeout: 30,
		},
	}

	conflicts, err := MergeInto(path, newHooks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conflicts) != 0 {
		t.Errorf("expected no conflicts for identical hooks, got %d", len(conflicts))
	}
}

func TestToJSON(t *testing.T) {
	hooks := []plugin.Hook{
		{
			Event:   "PreToolUse",
			Matcher: "Bash",
			Type:    "command",
			Command: "echo 'test'",
		},
		{
			Event: "Stop",
			Type:  "command",
			Command: "./verify.sh",
		},
	}

	data, err := ToJSON(hooks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content := string(data)
	if !contains(content, "PreToolUse") {
		t.Errorf("expected 'PreToolUse' in JSON, got: %s", content)
	}
	if !contains(content, "Stop") {
		t.Errorf("expected 'Stop' in JSON, got: %s", content)
	}
	if !contains(content, "Bash") {
		t.Errorf("expected 'Bash' matcher in JSON, got: %s", content)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
