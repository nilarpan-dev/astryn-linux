#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
if ! command -v go >/dev/null 2>&1; then
  echo "Go 1.22 or newer is required to build APM." >&2
  exit 1
fi
GO_VERSION="$(go env GOVERSION)"
echo "Building APM with ${GO_VERSION}..."
mkdir -p dist
go test ./...
go build -trimpath -ldflags "-s -w" -o dist/apm ./cmd/apm
printf 'Built: %s\n' "$ROOT/dist/apm"
