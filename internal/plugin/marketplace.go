package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const marketplacePath = ".claude-plugin/marketplace.json"

// ParseMarketplace reads and parses the marketplace.json from a repository path.
func ParseMarketplace(repoPath string) (Marketplace, error) {
	path := filepath.Join(repoPath, marketplacePath)
	data, err := os.ReadFile(path)
	if err != nil {
		return Marketplace{}, fmt.Errorf("reading marketplace.json: %w", err)
	}

	var m Marketplace
	if err := json.Unmarshal(data, &m); err != nil {
		return Marketplace{}, fmt.Errorf("parsing marketplace.json: %w", err)
	}

	return m, nil
}

// HasMarketplace checks whether a repository path contains a marketplace.json file.
func HasMarketplace(repoPath string) bool {
	path := filepath.Join(repoPath, marketplacePath)
	_, err := os.Stat(path)
	return err == nil
}

// SkillCount returns the total number of skills across all plugins.
func (m Marketplace) SkillCount() int {
	count := 0
	for _, p := range m.Plugins {
		count += len(p.Skills)
	}
	return count
}

// ResolveSkillPath returns the absolute path to a skill directory given the repo path.
func (p Plugin) ResolveSkillPath(repoPath, skill string) string {
	return filepath.Join(repoPath, p.Source, skill)
}
