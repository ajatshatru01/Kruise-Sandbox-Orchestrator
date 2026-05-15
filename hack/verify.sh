#!/usr/bin/env bash
# verify.sh — Verify that generated files are up to date.
# Used in CI to catch uncommitted generated code changes.
set -euo pipefail

REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$REPO_ROOT"

echo "Running go vet..."
go vet ./...

echo "Checking generated files are up to date..."
bash hack/generate.sh

if ! git diff --quiet; then
  echo ""
  echo "ERROR: Generated files are out of date. Run 'bash hack/generate.sh' and commit the changes."
  git diff --stat
  exit 1
fi

echo "All checks passed."
