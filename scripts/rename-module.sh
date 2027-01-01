#!/usr/bin/env bash
# Rewrites upstream's module path to this fork's module path.
# Re-run after every merge from upstream charmbracelet/lipgloss. Safe to run
# more than once.
set -euo pipefail
cd "$(dirname "$0")/.."

FROM="charm.land/lipgloss/v2"
TO="github.com/rhystmorgan/lipgloss/v2"

# Source, docs and the root go.mod. The examples module is handled below:
# its go.mod and go.sum must keep the upstream path as an indirect dependency.
git grep -lF "$FROM" -- ':!scripts/rename-module.sh' ':!FORK.md' ':!*go.sum' ':!examples/go.mod' |
  while read -r f; do
    perl -pi -e "s#\Q$FROM\E#$TO#g" "$f"
    # The new path sorts differently among imports.
    case "$f" in *.go) gofmt -w "$f" ;; esac
  done

# The examples use the fork through a local replace. Their dependencies
# (bubbletea, log) still import charm.land/lipgloss/v2, so that stays
# resolvable as a normal dependency.
(
  cd examples
  go mod edit -dropreplace="$FROM" -replace="$TO=../"
  go mod tidy
)
