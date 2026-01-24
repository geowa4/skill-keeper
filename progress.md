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
- Status: in-progress
- Commits:
- Notes:

### Milestone 4: Skill Linking (Non-Interactive)
- Status: pending
- Commits:
- Notes:

### Milestone 5: Bundle Management
- Status: pending
- Commits:
- Notes:

### Milestone 6: Interactive Tree Selection
- Status: pending
- Commits:
- Notes:

### Milestone 7: Interactive Bundle Creation
- Status: pending
- Commits:
- Notes:

### Milestone 8: Skill Viewing
- Status: pending
- Commits:
- Notes:

### Milestone 9: Polish and Testing
- Status: pending
- Commits:
- Notes:

## Lessons Learned

- Viper requires `SetEnvKeyReplacer(strings.NewReplacer("-", "_"))` to map hyphenated config keys (e.g., `plugins-dir`) to underscored environment variables (e.g., `SKILL_KEEPER_PLUGINS_DIR`)
- Bare git repos without any commits cause "no such ref was fetched" errors when cloning and pulling; test fixtures must have at least one commit in the source repo
