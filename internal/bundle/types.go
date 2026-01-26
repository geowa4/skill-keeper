package bundle

// Bundle represents a user-defined skill collection.
type Bundle struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Skills      []string `yaml:"skills"`                // Format: repo-name/path/to/skill
	Commands    []string `yaml:"commands,omitempty"`    // Format: repo-name/path/to/command.md
	MCPServers  []string `yaml:"mcpServers,omitempty"`  // MCP server names to include
	Agents      []string `yaml:"agents,omitempty"`      // Format: repo-name/path/to/agent.md
	Hooks       []string `yaml:"hooks,omitempty"`       // Format: repo-name (references all hooks from that repo)
	LSPServers  []string `yaml:"lspServers,omitempty"`  // LSP server names to include
}
