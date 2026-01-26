package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const hooksPath = "hooks/hooks.json"

// hookJSON represents a single hook command in hooks.json.
type hookJSON struct {
	Type    string `json:"type"`
	Command string `json:"command,omitempty"`
	Prompt  string `json:"prompt,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

// hookMatcherJSON represents a matcher with its hooks in hooks.json.
type hookMatcherJSON struct {
	Matcher string     `json:"matcher,omitempty"`
	Hooks   []hookJSON `json:"hooks"`
}

// hooksFileJSON represents the structure of a hooks.json file.
type hooksFileJSON struct {
	Description string                       `json:"description,omitempty"`
	Hooks       map[string][]hookMatcherJSON `json:"hooks"`
}

// ParseHooks reads and parses hooks from a repository path.
// Returns an empty slice if the file doesn't exist.
func ParseHooks(repoPath string) ([]Hook, error) {
	return parseHooksFromPath(repoPath, filepath.Join(repoPath, hooksPath), "")
}

// ParseHooksForPlugin reads and parses hooks from a specific plugin's hooks.json.
// The hooksRelPath is the relative path from the plugin source to the hooks file.
func ParseHooksForPlugin(repoPath, pluginSource, pluginName string) ([]Hook, error) {
	hookFilePath := filepath.Join(repoPath, pluginSource, hooksPath)
	return parseHooksFromPath(repoPath, hookFilePath, pluginName)
}

func parseHooksFromPath(repoPath, hookFilePath, pluginName string) ([]Hook, error) {
	data, err := os.ReadFile(hookFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading hooks.json: %w", err)
	}

	var file hooksFileJSON
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing hooks.json: %w", err)
	}

	repoName := filepath.Base(repoPath)
	var hooks []Hook

	for eventName, matchers := range file.Hooks {
		for _, matcher := range matchers {
			for _, hookCmd := range matcher.Hooks {
				hook := Hook{
					Event:       eventName,
					Matcher:     matcher.Matcher,
					Type:        hookCmd.Type,
					Command:     hookCmd.Command,
					Prompt:      hookCmd.Prompt,
					Timeout:     hookCmd.Timeout,
					Description: file.Description,
					RepoName:    repoName,
					PluginName:  pluginName,
					SourcePath:  hookFilePath,
				}
				hooks = append(hooks, hook)
			}
		}
	}

	return hooks, nil
}

// HasHooks checks whether a repository path contains a hooks.json file.
func HasHooks(repoPath string) bool {
	path := filepath.Join(repoPath, hooksPath)
	_, err := os.Stat(path)
	return err == nil
}

// DiscoverHooks walks the plugins directory and returns all hooks
// found across all repositories.
func DiscoverHooks(pluginsDir string) ([]Hook, error) {
	repoPaths, err := ListRepositories(pluginsDir)
	if err != nil {
		return nil, err
	}

	var allHooks []Hook
	for _, repoPath := range repoPaths {
		hooks, err := ParseHooks(repoPath)
		if err != nil {
			// Skip repos with parse errors
			continue
		}
		allHooks = append(allHooks, hooks...)
	}

	return allHooks, nil
}

// ResolveHooks returns all Hook structs for a given repository.
// This is analogous to ResolveSkills and ResolveCommands.
func ResolveHooks(repo Repository) []Hook {
	var hooks []Hook

	// First check for repo-level hooks
	repoHooks, err := ParseHooks(repo.Path)
	if err == nil && len(repoHooks) > 0 {
		hooks = append(hooks, repoHooks...)
	}

	// Then check for plugin-level hooks
	for _, p := range repo.Marketplace.Plugins {
		pluginHooks, err := ParseHooksForPlugin(repo.Path, p.Source, p.Name)
		if err == nil && len(pluginHooks) > 0 {
			hooks = append(hooks, pluginHooks...)
		}
	}

	return hooks
}
