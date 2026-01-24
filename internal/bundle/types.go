package bundle

// Bundle represents a user-defined skill collection.
type Bundle struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Skills      []string `yaml:"skills"` // Format: repo-name/path/to/skill
}
