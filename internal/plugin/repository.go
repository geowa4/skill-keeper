package plugin

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ParseRepoName extracts a directory name from a git repository URL.
// Examples:
//   - https://github.com/anthropics/skills -> anthropics-skills
//   - git@github.com:anthropics/skills.git -> anthropics-skills
func ParseRepoName(repoURL string) (string, error) {
	// Handle SSH URLs (git@host:org/repo.git)
	if strings.HasPrefix(repoURL, "git@") {
		parts := strings.SplitN(repoURL, ":", 2)
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid SSH URL: %s", repoURL)
		}
		path := strings.TrimSuffix(parts[1], ".git")
		return pathToName(path), nil
	}

	// Handle HTTPS URLs
	u, err := url.Parse(repoURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	path := strings.TrimPrefix(u.Path, "/")
	path = strings.TrimSuffix(path, ".git")
	if path == "" {
		return "", fmt.Errorf("no path in URL: %s", repoURL)
	}

	return pathToName(path), nil
}

// pathToName converts a URL path like "anthropics/skills" to "anthropics-skills".
func pathToName(path string) string {
	return strings.ReplaceAll(path, "/", "-")
}

// Clone clones a git repository into the plugins directory.
// It returns the path to the cloned repository.
func Clone(pluginsDir, repoURL, name string) (string, error) {
	if name == "" {
		var err error
		name, err = ParseRepoName(repoURL)
		if err != nil {
			return "", err
		}
	}

	dest := filepath.Join(pluginsDir, name)

	if _, err := os.Stat(dest); err == nil {
		return "", fmt.Errorf("directory already exists: %s", dest)
	}

	cmd := exec.Command("git", "clone", repoURL, dest)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git clone failed: %w", err)
	}

	return dest, nil
}

// Update runs git pull in a repository directory.
// It returns the output from git pull.
func Update(repoPath string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "pull")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git pull failed in %s: %w\n%s", repoPath, err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}

// ListRepositories returns all repository directories in the plugins directory.
func ListRepositories(pluginsDir string) ([]string, error) {
	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading plugins directory: %w", err)
	}

	var repos []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(pluginsDir, entry.Name())
		// Verify it looks like a git repo
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
			repos = append(repos, path)
		}
	}
	return repos, nil
}
