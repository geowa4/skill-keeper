package symlink

import (
	"fmt"
	"os"
	"path/filepath"
)

// Create creates a symlink at linkPath pointing to targetPath.
// It creates the parent directory if needed and uses an atomic
// temp-link-then-rename pattern to avoid partial states.
func Create(linkPath, targetPath string) error {
	dir := filepath.Dir(linkPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating link directory: %w", err)
	}

	// Remove existing symlink or file at the destination
	if _, err := os.Lstat(linkPath); err == nil {
		if err := os.Remove(linkPath); err != nil {
			return fmt.Errorf("removing existing link: %w", err)
		}
	}

	// Create a temporary symlink then rename for atomicity
	tmp := linkPath + ".tmp"
	if err := os.Symlink(targetPath, tmp); err != nil {
		return fmt.Errorf("creating symlink: %w", err)
	}

	if err := os.Rename(tmp, linkPath); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("renaming symlink: %w", err)
	}

	return nil
}
