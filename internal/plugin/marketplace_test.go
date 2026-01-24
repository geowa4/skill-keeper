package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseMarketplace(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, ".claude-plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}

	content := `{
  "name": "test-skills",
  "owner": {
    "name": "Test",
    "email": "test@example.com"
  },
  "plugins": [
    {
      "name": "doc-skills",
      "description": "Document skills",
      "source": "./skills",
      "skills": ["./docx", "./pdf"]
    },
    {
      "name": "other-skills",
      "description": "Other skills",
      "source": "./other",
      "skills": ["./foo"]
    }
  ]
}`
	if err := os.WriteFile(filepath.Join(pluginDir, "marketplace.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	m, err := ParseMarketplace(tmpDir)
	if err != nil {
		t.Fatalf("ParseMarketplace() error: %v", err)
	}

	if m.Name != "test-skills" {
		t.Errorf("Name = %q, want %q", m.Name, "test-skills")
	}
	if m.Owner.Name != "Test" {
		t.Errorf("Owner.Name = %q, want %q", m.Owner.Name, "Test")
	}
	if len(m.Plugins) != 2 {
		t.Fatalf("len(Plugins) = %d, want 2", len(m.Plugins))
	}
	if m.Plugins[0].Name != "doc-skills" {
		t.Errorf("Plugins[0].Name = %q, want %q", m.Plugins[0].Name, "doc-skills")
	}
	if len(m.Plugins[0].Skills) != 2 {
		t.Errorf("len(Plugins[0].Skills) = %d, want 2", len(m.Plugins[0].Skills))
	}
}

func TestParseMarketplace_NotFound(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := ParseMarketplace(tmpDir)
	if err == nil {
		t.Fatal("ParseMarketplace() expected error for missing file")
	}
}

func TestParseMarketplace_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	pluginDir := filepath.Join(tmpDir, ".claude-plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "marketplace.json"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := ParseMarketplace(tmpDir)
	if err == nil {
		t.Fatal("ParseMarketplace() expected error for invalid JSON")
	}
}

func TestHasMarketplace(t *testing.T) {
	tmpDir := t.TempDir()

	if HasMarketplace(tmpDir) {
		t.Error("HasMarketplace() = true for empty dir")
	}

	pluginDir := filepath.Join(tmpDir, ".claude-plugin")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "marketplace.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !HasMarketplace(tmpDir) {
		t.Error("HasMarketplace() = false when file exists")
	}
}

func TestMarketplace_SkillCount(t *testing.T) {
	m := Marketplace{
		Plugins: []Plugin{
			{Skills: []string{"a", "b", "c"}},
			{Skills: []string{"d"}},
		},
	}
	if got := m.SkillCount(); got != 4 {
		t.Errorf("SkillCount() = %d, want 4", got)
	}
}

func TestMarketplace_SkillCount_Empty(t *testing.T) {
	m := Marketplace{}
	if got := m.SkillCount(); got != 0 {
		t.Errorf("SkillCount() = %d, want 0", got)
	}
}

func TestPlugin_ResolveSkillPath(t *testing.T) {
	p := Plugin{Source: "./skills"}
	got := p.ResolveSkillPath("/repo", "./docx")
	want := filepath.Join("/repo", "skills", "docx")
	if got != want {
		t.Errorf("ResolveSkillPath() = %q, want %q", got, want)
	}
}
