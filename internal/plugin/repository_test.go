package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParseRepoName_HTTPS(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://github.com/anthropics/skills", "anthropics-skills"},
		{"https://github.com/anthropics/skills.git", "anthropics-skills"},
		{"https://github.com/user/repo", "user-repo"},
		{"https://github.com/org/my-repo.git", "org-my-repo"},
	}

	for _, tt := range tests {
		got, err := ParseRepoName(tt.url)
		if err != nil {
			t.Errorf("ParseRepoName(%q) error: %v", tt.url, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseRepoName(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestParseRepoName_SSH(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"git@github.com:anthropics/skills.git", "anthropics-skills"},
		{"git@github.com:user/repo", "user-repo"},
	}

	for _, tt := range tests {
		got, err := ParseRepoName(tt.url)
		if err != nil {
			t.Errorf("ParseRepoName(%q) error: %v", tt.url, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseRepoName(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestParseRepoName_Invalid(t *testing.T) {
	tests := []string{
		"git@invalid",
		"https://example.com",
	}

	for _, url := range tests {
		_, err := ParseRepoName(url)
		if err == nil {
			t.Errorf("ParseRepoName(%q) expected error", url)
		}
	}
}

func TestListRepositories(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a fake git repo
	repoDir := filepath.Join(tmpDir, "test-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Create a non-repo directory
	if err := os.MkdirAll(filepath.Join(tmpDir, "not-a-repo"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Create a file (should be skipped)
	if err := os.WriteFile(filepath.Join(tmpDir, "file.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	repos, err := ListRepositories(tmpDir)
	if err != nil {
		t.Fatalf("ListRepositories() error: %v", err)
	}

	if len(repos) != 1 {
		t.Fatalf("len(repos) = %d, want 1", len(repos))
	}
	if repos[0] != repoDir {
		t.Errorf("repos[0] = %q, want %q", repos[0], repoDir)
	}
}

func TestListRepositories_EmptyDir(t *testing.T) {
	tmpDir := t.TempDir()

	repos, err := ListRepositories(tmpDir)
	if err != nil {
		t.Fatalf("ListRepositories() error: %v", err)
	}
	if len(repos) != 0 {
		t.Errorf("len(repos) = %d, want 0", len(repos))
	}
}

func TestListRepositories_NonExistentDir(t *testing.T) {
	repos, err := ListRepositories("/nonexistent/path")
	if err != nil {
		t.Fatalf("ListRepositories() error: %v", err)
	}
	if repos != nil {
		t.Errorf("repos = %v, want nil", repos)
	}
}

func TestClone_AlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmpDir, "test-repo"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Clone(tmpDir, "https://example.com/test/repo", "test-repo")
	if err == nil {
		t.Fatal("Clone() expected error for existing directory")
	}
}

func TestClone_LocalRepo(t *testing.T) {
	// Check if git is available
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	// Create a source repo
	srcDir := t.TempDir()
	runGit(t, srcDir, "init")
	runGit(t, srcDir, "commit", "--allow-empty", "-m", "initial")

	// Clone it
	destDir := t.TempDir()
	path, err := Clone(destDir, srcDir, "cloned-repo")
	if err != nil {
		t.Fatalf("Clone() error: %v", err)
	}

	expected := filepath.Join(destDir, "cloned-repo")
	if path != expected {
		t.Errorf("Clone() path = %q, want %q", path, expected)
	}

	// Verify .git directory exists
	if _, err := os.Stat(filepath.Join(path, ".git")); os.IsNotExist(err) {
		t.Error("cloned repo missing .git directory")
	}
}

func TestUpdate_LocalRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	// Create a source repo with an initial commit
	srcDir := t.TempDir()
	runGit(t, srcDir, "init")
	if err := os.WriteFile(filepath.Join(srcDir, "README.md"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, srcDir, "add", ".")
	runGit(t, srcDir, "commit", "-m", "initial")

	// Clone from source
	workDir := t.TempDir()
	cloneDir := filepath.Join(workDir, "repo")
	runGit(t, workDir, "clone", srcDir, cloneDir)

	// Run update (should succeed with "Already up to date")
	result, err := Update(cloneDir)
	if err != nil {
		t.Fatalf("Update() error: %v", err)
	}
	if result == "" {
		t.Error("Update() returned empty result")
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@test.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@test.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}
