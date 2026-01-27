package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{"version"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "skill-keeper") {
		t.Errorf("expected 'skill-keeper' in output, got: %s", output)
	}
	if !strings.Contains(output, "commit:") {
		t.Errorf("expected 'commit:' in output, got: %s", output)
	}
	if !strings.Contains(output, "built:") {
		t.Errorf("expected 'built:' in output, got: %s", output)
	}
}

func TestVersionCommandDefaultValues(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{"version"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}

	output := buf.String()
	// Default values when not set via ldflags
	if !strings.Contains(output, "dev") {
		t.Errorf("expected 'dev' as default version, got: %s", output)
	}
	if !strings.Contains(output, "none") {
		t.Errorf("expected 'none' as default commit, got: %s", output)
	}
	if !strings.Contains(output, "unknown") {
		t.Errorf("expected 'unknown' as default date, got: %s", output)
	}
}
