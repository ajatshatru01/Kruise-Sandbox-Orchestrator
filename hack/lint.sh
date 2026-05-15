#!/usr/bin/env bash
# lint.sh — Run golangci-lint against the codebase.
set -euo pipefail

REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$REPO_ROOT"

GOLANGCI_LINT="${GOLANGCI_LINT:-$(go env GOPATH)/bin/golangci-lint}"

if ! command -v "$GOLANGCI_LINT" &>/dev/null; then
  echo "Installing golangci-lint..."
  GOBIN="$(go env GOPATH)/bin" go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
fi

echo "Running golangci-lint..."
"$GOLANGCI_LINT" run ./...
echo "Lint passed."
