# Progress

## Milestones

### Milestone 1: Project Foundation
- Status: completed
- Commits: f513fb0
- Notes:
  - Initialized Go module with Cobra, Viper, go-isatty
  - Created project structure: cmd/skill-keeper/main.go, internal/cmd/, internal/config/, internal/output/
  - Implemented root, init, and config commands
  - Added XDG path resolution and pipeline detection
  - All tests passing

### Milestone 2: Repository Management
- Status: completed
- Commits: 2a23dab
- Notes:
  - Created internal/plugin package with types, marketplace parser, and repository operations
  - Implemented clone command with --name flag, pipeline output, and marketplace.json validation
  - Implemented update command with optional repo-name argument and --all flag
  - Added tests for URL parsing (HTTPS/SSH), marketplace parsing, and git operations
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 3: Skill Discovery and Listing
- Status: completed
- Commits: 841e231
- Notes:
  - Added DiscoverSkills function to walk plugins directory and find repos with marketplace.json
  - Added ResolveSkills to populate Skill structs with descriptions from SKILL.md
  - Added parseSkillDescription (first non-heading, non-empty line, truncated at 80 chars)
  - Implemented list command with tree (interactive), TSV (pipeline), and JSON output modes
  - Added --repo and --plugin filter flags
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 4: Skill Linking (Non-Interactive)
- Status: completed
- Commits: f092e4b
- Notes:
  - Created internal/symlink package with atomic symlink creation (temp-link-then-rename)
  - Implemented link parent command and link skill subcommand
  - Skill name search across all repos with disambiguation for multiple matches
  - --repo flag to disambiguate, --dir flag to override link directory
  - Tests for symlink creation, skill matching, and linking
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 5: Bundle Management
- Status: completed
- Commits: 04fcb84
- Notes:
  - Created internal/bundle package with Bundle type (YAML struct tags) and CRUD functions (Load, List, Save)
  - Added ResolveSkillPaths and SkillName utility functions for path resolution
  - Implemented bundle parent command, bundle list (interactive/pipeline/JSON), and bundle show commands
  - Implemented link bundle command with pre-link verification of all skill paths
  - Added gopkg.in/yaml.v3 as direct dependency for bundle YAML parsing
  - Comprehensive tests for bundle package and link bundle integration
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 6: Interactive Tree Selection
- Status: completed
- Commits: 92a3049
- Notes:
  - Added Bubble Tea v1.3.10 and Lip Gloss v1.1.0 dependencies
  - Created internal/tui package with keys.go, styles.go, tree.go
  - TreeNode supports Repository → Plugin → Skill hierarchy with expand/collapse and tri-state selection (Selected, Unselected, Partial)
  - Full keyboard navigation: j/k/arrows, l/h expand/collapse, space toggle, a select-all, enter confirm, q quit
  - Parent-child selection propagation: selecting parent selects all children, partial state for mixed selections
  - Integrated with `skill-keeper link` command: interactive mode launches TUI, non-interactive shows error
  - Added --dry-run flag to link command for previewing without creating symlinks
  - Comprehensive unit tests for tree model (navigation, selection, expand/collapse, confirm/quit)
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 7: Interactive Bundle Creation
- Status: completed
- Commits: d9c6773
- Notes:
  - Added github.com/charmbracelet/huh v0.8.0 for interactive form input
  - Implemented bundle create command with Huh form for name/description and tree TUI for skill selection
  - --name and --description flags allow skipping the form prompts
  - Skill references built as relative paths from plugins directory (e.g., "repo-name/skills/pdf")
  - Reused existing buildTreeFromRepos and tree TUI from link command
  - Proper cancellation handling via huh.ErrUserAborted
  - Tests cover skill reference building, bundle save round-trip, multi-repo refs, and tree building
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 8: Skill Viewing
- Status: completed
- Commits: 99a2734
- Notes:
  - Added Glamour v0.10.0 for markdown rendering in interactive terminals
  - Implemented view command with skill name argument and --repo disambiguation
  - Pager support via $PAGER env var (defaults to less)
  - --raw flag outputs unrendered markdown; non-interactive mode defaults to raw
  - Graceful fallback to raw output if glamour or pager fails
  - Reused findSkillMatches and ambiguousSkillError from link_skill.go
  - All tests passing (go build ./... and go test ./... clean)

### Milestone 9: Polish and Testing
- Status: completed
- Commits: b9fe72f
- Notes:
  - Added completion command supporting bash, zsh, fish, and powershell
  - Added Example fields to all commands for --help output
  - Added integration tests: init→list→link workflow, bundle create→link workflow, multi-repo discovery, skill ambiguity resolution, symlink overwrite
  - Added completion command unit tests (all shells, invalid args, no args)
  - All tests passing (go build ./... and go test ./... and golangci-lint clean)

## Lessons Learned

- Viper requires `SetEnvKeyReplacer(strings.NewReplacer("-", "_"))` to map hyphenated config keys (e.g., `plugins-dir`) to underscored environment variables (e.g., `SKILL_KEEPER_PLUGINS_DIR`)
- Bare git repos without any commits cause "no such ref was fetched" errors when cloning and pulling; test fixtures must have at least one commit in the source repo
- String truncation at fixed character positions can cut mid-word or leave trailing whitespace; use TrimRight before appending ellipsis for cleaner output
- Test helper functions in the same package (across different _test.go files) share the same namespace; avoid redeclaring helpers already defined in other test files
- Huh v0.8.0 Form has no WithTitle method; use Group.Title() instead to set a title on a form group
- DiscoverSkills relies on ListRepositories which checks for .git directory; test fixtures must include a .git directory for discovery to work
- Cobra's GenBashCompletion/GenZshCompletion etc. write to the io.Writer passed as argument, not to cmd.OutOrStdout(); use cmd.OutOrStdout() explicitly when generating completions for testability
