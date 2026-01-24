package symlink

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreate(t *testing.T) {
	t.Run("creates symlink", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}

		linkPath := filepath.Join(dir, "links", "mylink")
		if err := Create(linkPath, target); err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		got, err := os.Readlink(linkPath)
		if err != nil {
			t.Fatalf("Readlink() error = %v", err)
		}
		if got != target {
			t.Errorf("Readlink() = %q, want %q", got, target)
		}
	})

	t.Run("creates parent directories", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}

		linkPath := filepath.Join(dir, "a", "b", "c", "mylink")
		if err := Create(linkPath, target); err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		if _, err := os.Lstat(linkPath); err != nil {
			t.Errorf("symlink not created: %v", err)
		}
	})

	t.Run("overwrites existing symlink", func(t *testing.T) {
		dir := t.TempDir()
		target1 := filepath.Join(dir, "target1")
		target2 := filepath.Join(dir, "target2")
		if err := os.MkdirAll(target1, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(target2, 0o755); err != nil {
			t.Fatal(err)
		}

		linkPath := filepath.Join(dir, "mylink")
		if err := Create(linkPath, target1); err != nil {
			t.Fatalf("Create() first error = %v", err)
		}
		if err := Create(linkPath, target2); err != nil {
			t.Fatalf("Create() second error = %v", err)
		}

		got, err := os.Readlink(linkPath)
		if err != nil {
			t.Fatalf("Readlink() error = %v", err)
		}
		if got != target2 {
			t.Errorf("Readlink() = %q, want %q", got, target2)
		}
	})
}
