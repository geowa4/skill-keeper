# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build, Test, and Lint

```bash
go build -o /tmp/skill-keeper ./cmd/skill-keeper  # Build binary
go test ./...                                     # Run all tests
go test ./internal/cmd/ -run TestName             # Run a single test
go tool golangci-lint run ./...                   # Lint (golangci-lint is a go tool dependency)
go tool goreleaser release --clean                # Create GitHub release (requires GITHUB_TOKEN)
go tool goreleaser release --snapshot --clean     # Test release locally without publishing
```

A pre-stop hook (`.claude/hooks/verify-build.sh`) runs all three checks before allowing work to finish.

## Architecture

This is a Go CLI tool (`github.com/geowa4/skill-keeper`) that manages Claude Code skills by cloning plugin repositories, discovering skills, creating bundles, and symlinking skills into projects.

### Package Responsibilities

- **`cmd/skill-keeper/`** — Entry point; calls `cmd.Execute()`
- **`internal/cmd/`** — Cobra command definitions. Each command follows the pattern: validate args/flags, call domain packages, format output based on `output.IsInteractive()`
- **`internal/config/`** — Viper initialization and XDG path resolution (`ConfigDir()`, `DataDir()`, `PluginsDir()`, `TargetDir()`)
- **`internal/plugin/`** — Repository cloning/updating, marketplace.json parsing, skill discovery. `DiscoverSkills()` walks the plugins dir, finds repos with `.claude-plugin/marketplace.json`, and `ResolveSkills()` extracts skill metadata
- **`internal/bundle/`** — YAML-based bundle persistence (`Load`, `List`, `Save`, `ResolveSkillPaths`)
- **`internal/symlink/`** — Atomic symlink creation (temp link + rename)
- **`internal/tui/`** — Bubble Tea tree model with tri-state selection (Unselected/Selected/Partial), parent-child propagation, expand/collapse
- **`internal/output/`** — TTY detection via `go-isatty`

### Key Patterns

**Pipeline mode**: Commands detect TTY and produce either styled TUI output (interactive) or machine-friendly TSV/JSON/raw markdown (piped). The `output.IsInteractive()` check gates this behavior in each command's `RunE`.

**Skill resolution**: Skills are identified by name. When ambiguous (same name in multiple repos), commands require `--repo` to disambiguate. The flow is: `DiscoverSkills(pluginsDir)` → `[]Repository` → `ResolveSkills(repo)` → `[]Skill`.

**TUI tree selection**: `tui.NewTreeModel(roots)` takes a tree of `TreeNode` (Repo → Plugin → Skill hierarchy). Space toggles selection, selecting a parent selects all children. `result.SelectedSkills()` returns leaf nodes with `SkillPath` set.

**Configuration precedence**: CLI flags > `SKILL_KEEPER_*` env vars > `~/.config/skill-keeper/config.yaml` > defaults.

### Testing Conventions

Tests use `t.TempDir()` for isolation, `t.Setenv()` to override XDG vars, and `viper.Reset()` to clear config state. Integration tests in `internal/cmd/integration_test.go` create realistic git repos with marketplace.json fixtures and exercise full command workflows.

## Gotchas

- Viper requires `SetEnvKeyReplacer(strings.NewReplacer("-", "_"))` to map hyphenated config keys (e.g., `plugins-dir`) to underscored environment variables (e.g., `SKILL_KEEPER_PLUGINS_DIR`).
- `DiscoverSkills` relies on `ListRepositories` which checks for a `.git` directory. Test fixtures must include a `.git` directory (with at least one commit) for discovery and git pull to work.
- Huh v0.8.0 `Form` has no `WithTitle` method; use `Group.Title()` instead.
- Cobra's `GenBashCompletion`/`GenZshCompletion` etc. write to the `io.Writer` passed as argument, not to `cmd.OutOrStdout()`; use `cmd.OutOrStdout()` explicitly for testability.

## Commit Style

Milestone commits use the prefix `milestone:` (e.g., `milestone: Skill Viewing`). Progress is tracked in `progress.md`.
