package plugin

// Marketplace represents .claude-plugin/marketplace.json
type Marketplace struct {
	Schema  string   `json:"$schema,omitempty"`
	Name    string   `json:"name"`
	Owner   Owner    `json:"owner"`
	Plugins []Plugin `json:"plugins"`
}

// Owner represents the plugin repository owner.
type Owner struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Plugin represents a plugin definition within a marketplace.
type Plugin struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Source      string   `json:"source"`
	Skills      []string `json:"skills"`
}

// Skill represents a parsed skill directory.
type Skill struct {
	Name        string // Directory name of the skill
	Description string // Description from SKILL.md or plugin definition
	Path        string // Absolute path to skill directory
	RepoName    string // Name of containing repository
	PluginName  string // Name of containing plugin
}

// Command represents a parsed command markdown file.
type Command struct {
	Name        string // Filename without .md extension
	Description string // First non-header line from markdown
	Path        string // Absolute path to the .md file
	RepoName    string
	PluginName  string
}

// Repository represents a cloned plugin repository.
type Repository struct {
	Name        string
	Path        string
	Marketplace Marketplace
}
