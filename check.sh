#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
test -z "$(gofmt -l internal)" || { echo "needs gofmt:"; gofmt -l internal; exit 1; }
for m in common identity loans; do
  (
    cd "internal/$m"
    go build ./...
    go vet ./...
    pkgs=$(go list ./... | grep -v '/adapters' || true)
    [ -z "$pkgs" ] || go test -race -count=1 -timeout 120s $pkgs
  )
done
if [ -n "${TEST_DATABASE_URL:-}" ]; then
  (cd internal/loans && go test -race -count=1 -timeout 180s ./adapters/...)
fi
