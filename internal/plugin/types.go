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

// Agent represents a parsed agent markdown file.
type Agent struct {
	Name        string // Filename without .md extension
	Description string // Description from YAML frontmatter
	Path        string // Absolute path to the .md file
	RepoName    string
	PluginName  string
}

// Repository represents a cloned plugin repository.
type Repository struct {
	Name        string
	Path        string
	Marketplace Marketplace
	MCPServers  []MCPServer // MCP servers from .mcp.json or plugin.json
	Agents      []Agent     // Agents auto-discovered from agents/ directories
	Hooks       []Hook      // Hooks from hooks/hooks.json files
	LSPServers  []LSPServer // LSP servers from .lsp.json files
}

// MCPServerType represents the transport type for an MCP server.
type MCPServerType string

const (
	MCPServerTypeHTTP  MCPServerType = "http"
	MCPServerTypeStdio MCPServerType = "stdio"
	MCPServerTypeSSE   MCPServerType = "sse"
)

// Hook represents a hook configuration from a plugin.
// Hooks are defined in hooks/hooks.json files within plugins.
type Hook struct {
	Event       string      // Hook event name (e.g., "PreToolUse", "PostToolUse", "Stop")
	Matcher     string      // Pattern to match tool names (regex supported)
	Type        string      // Hook execution type: "command" or "prompt"
	Command     string      // Bash command to execute (for type: "command")
	Prompt      string      // Prompt to send to LLM (for type: "prompt")
	Timeout     int         // Optional timeout in seconds
	Description string      // Description of the hook (from plugin hooks.json)
	RepoName    string      // Name of containing repository
	PluginName  string      // Name of containing plugin (empty if repo-level)
	SourcePath  string      // Path to the hooks.json file
}

// MCPServer represents an MCP server configuration.
// It supports all three transport types: HTTP, Stdio, and SSE.
type MCPServer struct {
	Name    string            // Server name (key in .mcp.json or mcpServers in plugin.json)
	Type    MCPServerType     // Transport type: "http", "stdio", or "sse"
	URL     string            // URL for HTTP/SSE transports
	Headers map[string]string // HTTP headers for HTTP/SSE transports
	Command string            // Command for Stdio transport
	Args    []string          // Arguments for Stdio transport
	Env     map[string]string // Environment variables (all transports)

	// Source tracking
	RepoName string // Name of containing repository (empty for user-defined)
	Source   string // "plugin:<repo-name>" or "user"
}

// LSPServer represents an LSP server configuration from a plugin.
// LSP servers provide code intelligence features like go-to-definition,
// find references, and hover information.
type LSPServer struct {
	Name                  string            // Server name (key in .lsp.json)
	Command               string            // The LSP binary to execute (required)
	Args                  []string          // Command-line arguments for the LSP server
	ExtensionToLanguage   map[string]string // Maps file extensions to language identifiers (required)
	Transport             string            // Communication transport: "stdio" (default) or "socket"
	Env                   map[string]string // Environment variables
	InitializationOptions map[string]any    // Options passed during initialization
	Settings              map[string]any    // Settings passed via workspace/didChangeConfiguration
	WorkspaceFolder       string            // Workspace folder path
	StartupTimeout        int               // Max time to wait for server startup (ms)
	ShutdownTimeout       int               // Max time to wait for graceful shutdown (ms)
	RestartOnCrash        bool              // Whether to auto-restart on crash
	MaxRestarts           int               // Maximum restart attempts

	// Source tracking
	RepoName string // Name of containing repository
	Source   string // "plugin:<repo-name>"
}
