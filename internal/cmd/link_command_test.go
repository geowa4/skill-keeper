package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/geowa4/skill-keeper/internal/plugin"
)

func TestLinkSingleCommand(t *testing.T) {
	dir := t.TempDir()
	commandsLinkDir := filepath.Join(dir, "commands")
	targetFile := filepath.Join(dir, "review.md")
	if err := os.WriteFile(targetFile, []byte("# Review"), 0644); err != nil {
		t.Fatal(err)
	}

	command := plugin.Command{
		Name:       "review",
		Path:       targetFile,
		RepoName:   "test-repo",
		PluginName: "test-plugin",
	}

	if err := linkSingleCommand(command, commandsLinkDir); err != nil {
		t.Fatalf("linkSingleCommand() error = %v", err)
	}

	linkPath := filepath.Join(commandsLinkDir, "review.md")
	got, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("Readlink() error = %v", err)
	}
	if got != targetFile {
		t.Errorf("Readlink() = %q, want %q", got, targetFile)
	}
}
