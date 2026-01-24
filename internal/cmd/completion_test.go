package cmd

import (
	"bytes"
	"testing"
)

func TestCompletionBash(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{"completion", "bash"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("completion bash failed: %v", err)
	}

	output := buf.String()
	if !containsSubstr(output, "bash") && !containsSubstr(output, "complete") && !containsSubstr(output, "__start_skill-keeper") {
		t.Errorf("bash completion output does not appear valid: got %d bytes", len(output))
	}
	if len(output) == 0 {
		t.Error("bash completion output is empty")
	}
}

func TestCompletionZsh(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{"completion", "zsh"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("completion zsh failed: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("zsh completion output is empty")
	}
}

func TestCompletionFish(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{"completion", "fish"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("completion fish failed: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("fish completion output is empty")
	}
}

func TestCompletionPowershell(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	defer rootCmd.SetOut(nil)

	rootCmd.SetArgs([]string{"completion", "powershell"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("completion powershell failed: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("powershell completion output is empty")
	}
}

func TestCompletionInvalid(t *testing.T) {
	rootCmd.SetArgs([]string{"completion", "invalid-shell"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("expected error for invalid shell")
	}
}

func TestCompletionNoArgs(t *testing.T) {
	rootCmd.SetArgs([]string{"completion"})
	err := rootCmd.Execute()
	if err == nil {
		t.Error("expected error for no arguments")
	}
}
