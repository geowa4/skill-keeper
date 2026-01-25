#!/usr/bin/env bash
set -euo pipefail

MAX_REVIEW_RETRIES=20

# Detect timeout command (GNU coreutils)
if command -v timeout &>/dev/null; then
    TIMEOUT_CMD="timeout"
elif command -v gtimeout &>/dev/null; then
    TIMEOUT_CMD="gtimeout"
elif command -v coreutils &>/dev/null && coreutils timeout 1 true &>/dev/null; then
    TIMEOUT_CMD="coreutils timeout"
else
    echo "Error: timeout command not found."
    exit 1
fi

# Detect if software-dev plugin is installed
if claude plugin list --json 2>/dev/null | grep -q '"id": "software-dev@'; then
    CMD_PREFIX="/software-dev:"
else
    CMD_PREFIX="/"
fi

# 1. Initialize (uses haiku for speed)
echo "Initializing project..."
init_output=$(claude --model haiku --print "${CMD_PREFIX}ralphish-init")
echo "$init_output"
if [[ "$init_output" != *"INIT COMPLETE"* ]] && [[ "$init_output" != *"ALREADY INITIALIZED"* ]]; then
    echo "Initialization failed"
    exit 1
fi

# 2. Check if already on an issue branch, otherwise select issue
current_branch=$(git branch --show-current)
if [[ "$current_branch" =~ ^issue-([0-9]+)- ]]; then
    issue_number="${BASH_REMATCH[1]}"
    echo "Resuming work on issue #$issue_number (branch: $current_branch)"
else
    # Select issue
    issues=$(gh issue list --search "sort:created-asc" --json number,title --jq '.[] | "\(.number): \(.title)"')
    if [[ -z "$issues" ]]; then
        echo "No open issues found"
        exit 0
    fi
    selected=$(echo "$issues" | gum choose)
    issue_number=$(echo "$selected" | cut -d: -f1)
    issue_title=$(echo "$selected" | cut -d: -f2- | sed 's/^ *//')
    echo "Working on issue #$issue_number"

    # 3. Create branch for issue
    branch_name="issue-${issue_number}-$(echo "$issue_title" | tr '[:upper:]' '[:lower:]' | tr -cs '[:alnum:]' '-' | sed 's/^-//;s/-$//' | cut -c1-50)"
    if git show-ref --verify --quiet "refs/heads/$branch_name"; then
        echo "Switching to existing branch: $branch_name"
        git checkout "$branch_name"
    else
        echo "Creating branch: $branch_name"
        git checkout -b "$branch_name"
    fi
fi

# 4. Review loop (max 20 retries)
review_count=0
while true; do
    # Milestone loop
    while true; do
        echo "Running milestone..."
        output=$($TIMEOUT_CMD 600 claude --print "${CMD_PREFIX}ralphish $issue_number" 2>&1) || true
        echo "$output"
        if [[ "$output" == *"ALL MILESTONES COMPLETE"* ]]; then
            break
        fi
    done

    # Review
    echo "Running review..."
    review_output=$(claude --print "${CMD_PREFIX}ralphish-review $issue_number")
    echo "$review_output"
    if [[ "$review_output" == *"ALL MILESTONES COMPLETE"* ]]; then
        echo "Done! Issue #$issue_number completed."
        exit 0
    fi

    # NEEDS WORK - check retry limit
    ((review_count++))
    if [[ $review_count -ge $MAX_REVIEW_RETRIES ]]; then
        echo "Exceeded maximum review retries ($MAX_REVIEW_RETRIES)"
        exit 1
    fi
    echo "Review $review_count/$MAX_REVIEW_RETRIES: More work needed, continuing..."
done
