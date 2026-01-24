#!/usr/bin/env bash

# Stop hook: verify Go build, tests, and lint pass before allowing Claude to stop.
# Reads JSON from stdin to extract cwd. Exits 0 if ok, 2 if build/tests/lint fail.

set -euo pipefail

# Read the hook payload from stdin
PAYLOAD=$(cat)
CWD=$(echo "$PAYLOAD" | jq -r '.cwd // empty')

if [ -z "$CWD" ]; then
  # No cwd in payload, fall back to current directory
  CWD="$(pwd)"
fi

cd "$CWD"

# If no Go files or no go.mod exist, exit gracefully (pre-code state)
if [ ! -f "go.mod" ] && ! find . -name "*.go" -print -quit 2>/dev/null | grep -q .; then
  exit 0
fi

# Run go build
if ! go build ./... 2>&1; then
  echo "ERROR: go build failed. Fix build errors before stopping." >&2
  exit 2
fi

# Run go test
if ! go test ./... 2>&1; then
  echo "ERROR: go test failed. Fix test failures before stopping." >&2
  exit 2
fi

# Run golangci-lint
if ! go tool golangci-lint run ./... 2>&1; then
  echo "ERROR: golangci-lint failed. Fix lint errors before stopping." >&2
  exit 2
fi

# All passed
exit 0
