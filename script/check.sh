#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/.."

echo "== gofmt =="
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
  printf '%s\n' "$unformatted"
  echo "error: gofmt found formatting differences" >&2
  exit 1
fi

echo "== go vet =="
go vet ./...

echo "== go test -race =="
go test -race ./...
