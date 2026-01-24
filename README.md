# skill-keeper

A CLI tool for managing [Claude Code](https://claude.com/claude-code) skills with interactive TUI support.

skill-keeper clones plugin repositories, browses available skills, creates named bundles, and symlinks skills into project directories.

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

# Clone a skill repository
skill-keeper clone https://github.com/anthropics/skills

# List available skills
skill-keeper list

# Link a skill into your project
skill-keeper link skill pdf

# Or use the interactive TUI to select skills
skill-keeper link
```

## Concepts

| Term | Definition |
|------|------------|
| **Repository** | A git repository containing plugins (e.g., `anthropics/skills`) |
| **Plugin** | A named collection of skills defined in `.claude-plugin/marketplace.json` |
| **Skill** | A directory containing a `SKILL.md` file with instructions for Claude |
| **Bundle** | A user-defined named set of skills that can span multiple repositories |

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

List available skills organized by repository and plugin.

```bash
skill-keeper list
skill-keeper list --repo anthropics-skills
skill-keeper list --json
```

### `skill-keeper link`

Interactive tree selection TUI for linking skills into your project.

```bash
skill-keeper link                         # interactive TUI
skill-keeper link skill pdf               # link a specific skill
skill-keeper link bundle document-tools   # link all skills in a bundle
skill-keeper link --dir ./custom/path     # override link directory
```

### `skill-keeper bundle create`

Create a named bundle of skills interactively.

```bash
skill-keeper bundle create
skill-keeper bundle create --name my-bundle --description "My tools"
```

### `skill-keeper bundle list`

List all defined bundles.

### `skill-keeper bundle show <name>`

Show details of a specific bundle.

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
link-dir: ./.claude/skills
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `SKILL_KEEPER_PLUGINS_DIR` | Override plugins directory |
| `SKILL_KEEPER_LINK_DIR` | Override default link directory |

### Precedence

1. Command-line flags
2. Environment variables
3. Config file
4. Defaults

## Bundles

Bundles are YAML files stored in `~/.config/skill-keeper/bundles/`:

```yaml
name: document-tools
description: All document processing skills
skills:
  - anthropics-skills/skills/docx
  - anthropics-skills/skills/pdf
  - anthropics-skills/skills/xlsx
```

## Pipeline Mode

All commands detect when stdout is not a TTY and produce machine-friendly output:

- `list` outputs tab-separated values
- `view` outputs raw markdown
- Interactive commands require explicit flags (e.g., `link skill <name>`)

## Shell Completions

```bash
skill-keeper completion bash > /etc/bash_completion.d/skill-keeper
skill-keeper completion zsh > "${fpath[1]}/_skill-keeper"
skill-keeper completion fish > ~/.config/fish/completions/skill-keeper.fish
```

## License

See [LICENSE](LICENSE) for details.
