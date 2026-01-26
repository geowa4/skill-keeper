# skill-keeper

A CLI tool for managing [Claude Code](https://claude.com/claude-code) plugins with interactive TUI support.

skill-keeper clones plugin repositories, browses available resources (skills, commands, agents, hooks, MCP servers, LSP servers), creates named bundles, and links them into project directories.

## Installation

Requires Go 1.25+.

```bash
go install github.com/geowa4/skill-keeper/cmd/skill-keeper@latest
```

Or build from source:

```bash
git clone https://github.com/geowa4/skill-keeper.git
cd skill-keeper
make build
```

## Quick Start

```bash
# Initialize configuration and directories
skill-keeper init

# Clone a plugin repository
skill-keeper clone https://github.com/anthropics/skills

# List available skills and commands
skill-keeper list

# List MCP servers
skill-keeper mcp list

# Link resources into your project (interactive TUI)
skill-keeper link

# Or link specific resources by name
skill-keeper link --skill pdf --command review --agent researcher
skill-keeper link --mcp github-tools --lsp go
skill-keeper link --hooks my-hooks-repo
```

## Concepts

| Term | Definition |
|------|------------|
| **Repository** | A git repository containing plugins (e.g., `anthropics/skills`) |
| **Plugin** | A named collection of resources defined in `.claude-plugin/marketplace.json` |
| **Skill** | A directory containing a `SKILL.md` file with instructions for Claude |
| **Command** | A `.md` file in a `commands/` directory defining a slash command |
| **Agent** | A `.md` file in an `agents/` directory defining a subagent |
| **Hook** | A hook configuration in `hooks/hooks.json` that triggers on Claude events |
| **MCP Server** | A Model Context Protocol server defined in `.mcp.json` at plugin source or inline in `plugin.json` |
| **LSP Server** | A Language Server Protocol server defined in `.lsp.json` at plugin source or inline in `plugin.json` |
| **Bundle** | A user-defined named set of resources that can span multiple repositories |

## Commands

### `skill-keeper init`

Initialize configuration and create required directories.

### `skill-keeper clone <repo-url>`

Clone a plugin repository into the plugins directory.

```bash
skill-keeper clone https://github.com/anthropics/skills
skill-keeper clone https://github.com/anthropics/skills --name my-skills
```

### `skill-keeper update [repo-name]`

Pull latest changes for one or all repositories.

```bash
skill-keeper update                    # update all
skill-keeper update anthropics-skills  # update one
```

### `skill-keeper list`

List available skills and commands organized by repository and plugin.

```bash
skill-keeper list
skill-keeper list --repo anthropics-skills
skill-keeper list --plugin document-skills
skill-keeper list --json
```

### `skill-keeper link`

Interactive tree selection TUI for linking resources into your project.

```bash
# Interactive TUI
skill-keeper link

# Link specific resources by name
skill-keeper link --skill pdf
skill-keeper link --skill pdf --skill docx
skill-keeper link --command review --command analyze
skill-keeper link --agent researcher --agent coder
skill-keeper link --mcp github-tools --mcp slack-bot
skill-keeper link --lsp go --lsp typescript
skill-keeper link --hooks my-hooks-repo
skill-keeper link --hooks my-hooks-repo --hooks-scope shared

# Link from bundles
skill-keeper link --bundle document-tools
skill-keeper link --bundle my-bundle --bundle another-bundle

# Link everything from a plugin
skill-keeper link --plugin document-skills

# Other options
skill-keeper link --target-dir ./my-project/.claude
skill-keeper link --repo anthropics-skills --skill pdf
skill-keeper link --dry-run
```

**Resource Linking Behavior:**
- **Skills**: Symlinked to `.claude/skills/`
- **Commands**: Symlinked to `.claude/commands/`
- **Agents**: Symlinked to `.claude/agents/`
- **Hooks**: Merged into `.claude/settings.local.json` (use `--hooks-scope shared` for `.claude/settings.json`)
- **MCP Servers**: Merged into `.mcp.json`
- **LSP Servers**: Merged into `.lsp.json`

### `skill-keeper bundle create`

Create a named bundle of resources interactively. Bundles can include skills, commands, agents, hooks, MCP servers, and LSP servers.

```bash
skill-keeper bundle create
skill-keeper bundle create --name my-bundle --description "My tools"
```

### `skill-keeper bundle list`

List all defined bundles.

### `skill-keeper bundle show <name>`

Show details of a specific bundle, including all skills, commands, agents, hooks, MCP servers, and LSP servers.

### `skill-keeper mcp list`

List all available MCP servers from plugin repositories and user configuration.

```bash
skill-keeper mcp list
skill-keeper mcp list --source plugin   # only plugin servers
skill-keeper mcp list --source user     # only user servers
```

### `skill-keeper mcp add <name>`

Add a user-defined MCP server to `~/.config/skill-keeper/mcp-servers.yaml`.

```bash
skill-keeper mcp add my-server --type http --url https://api.example.com/mcp
skill-keeper mcp add local-server --type stdio --command /usr/bin/my-server --args "-v"
```

### `skill-keeper mcp export`

Export MCP servers from a bundle or the entire configuration to `.mcp.json`.

### `skill-keeper view <skill-name>`

View a skill's SKILL.md rendered in the terminal.

```bash
skill-keeper view pdf
skill-keeper view pdf --raw   # output raw markdown
```

### `skill-keeper config`

Show current configuration values and paths.

## Configuration

Configuration lives at `~/.config/skill-keeper/config.yaml`:

```yaml
plugins-dir: ~/.local/share/skill-keeper/plugins
target-dir: .claude
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SKILL_KEEPER_PLUGINS_DIR` | Override plugins directory |
| `SKILL_KEEPER_TARGET_DIR` | Override target directory for linked resources |

### Precedence

1. Command-line flags
2. Environment variables
3. Config file
4. Defaults

## Bundles

Bundles are YAML files stored in `~/.config/skill-keeper/bundles/`. They can include any combination of resource types:

```yaml
name: document-tools
description: All document processing resources
skills:
  - anthropics-skills/skills/docx
  - anthropics-skills/skills/pdf
  - anthropics-skills/skills/xlsx
commands:
  - anthropics-skills/skills/commands/review.md
  - anthropics-skills/skills/commands/analyze.md
agents:
  - anthropics-skills/agents/researcher.md
  - anthropics-skills/agents/coder.md
hooks:
  - anthropics-skills    # references all hooks from this repo
mcpServers:
  - github-tools
  - slack-bot
lspServers:
  - go
  - typescript
```

## Pipeline Mode

All commands detect when stdout is not a TTY and produce machine-friendly output:

- `list` outputs tab-separated values
- `mcp list` outputs tab-separated values
- `view` outputs raw markdown
- Interactive commands require explicit flags (e.g., `link --skill <name>`)

## Plugin Structure

skill-keeper discovers resources from plugin repositories using the following structure:

```
my-plugin-repo/
├── .git/
├── .claude-plugin/
│   ├── marketplace.json     # Plugin metadata and skill discovery
│   ├── plugin.json          # Plugin config with inline mcpServers/lspServers (optional)
│   └── ...
├── skills/                   # Source directory defined in marketplace.json
│   ├── pdf/
│   │   ├── SKILL.md
│   │   ├── .mcp.json        # Per-plugin MCP servers (optional)
│   │   └── .lsp.json        # Per-plugin LSP servers (optional)
│   ├── docx/
│   │   └── SKILL.md
│   └── commands/             # Commands directory (auto-discovered)
│       ├── review.md
│       └── analyze.md
├── agents/                   # Agents directory (auto-discovered)
│   ├── researcher.md
│   └── coder.md
└── hooks/                    # Hooks directory
    └── hooks.json            # Hook configurations
```

### marketplace.json

```json
{
  "name": "my-plugin-repo",
  "owner": {"name": "Owner", "email": "owner@example.com"},
  "plugins": [
    {
      "name": "document-skills",
      "description": "Document processing skills",
      "source": "./skills",
      "skills": ["./pdf", "./docx"]
    }
  ]
}
```

### plugin.json (inline MCP/LSP servers)

```json
{
  "mcpServers": {
    "github-tools": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github"]
    }
  },
  "lspServers": {
    "go": {
      "command": "gopls",
      "args": ["serve"],
      "extensionToLanguage": {".go": "go"}
    }
  }
}
```

### .mcp.json (per-plugin MCP servers)

```json
{
  "github-tools": {
    "type": "stdio",
    "command": "npx",
    "args": ["-y", "@modelcontextprotocol/server-github"]
  },
  "api-server": {
    "type": "http",
    "url": "https://api.example.com/mcp"
  }
}
```

### hooks.json

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {"type": "command", "command": "echo 'Before Bash'", "timeout": 5}
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {"type": "command", "command": "./verify.sh", "timeout": 30}
        ]
      }
    ]
  }
}
```

### .lsp.json (per-plugin LSP servers)

```json
{
  "go": {
    "command": "gopls",
    "args": ["serve"],
    "extensionToLanguage": {".go": "go"}
  },
  "typescript": {
    "command": "typescript-language-server",
    "args": ["--stdio"],
    "extensionToLanguage": {".ts": "typescript", ".tsx": "typescriptreact"}
  }
}
```

## Shell Completions

```bash
skill-keeper completion bash > /etc/bash_completion.d/skill-keeper
skill-keeper completion zsh > "${fpath[1]}/_skill-keeper"
skill-keeper completion fish > ~/.config/fish/completions/skill-keeper.fish
```

## License

See [LICENSE](LICENSE) for details.
