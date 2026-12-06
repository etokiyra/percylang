#!/bin/sh
# Local release gates.
#
# Usage: sh tools/ci.sh [--go-free-only]
#
# The Go-free gate is the primary acceptance path for the shipped toolchain: it
# installs from the checked-in native seed and verifies the fixtures, native
# corpus, CLI commands, and the self-build fixpoint with no Go and no C
# compiler. When Go is installed, the Go reference suite runs afterwards,
# exactly as the reference CI job does. A machine without Go can still run and
# pass the primary gate.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

sh "$root/tools/verify.sh"

if [ "${1:-}" = "--go-free-only" ]; then
    exit 0
fi
if ! command -v go >/dev/null 2>&1; then
    echo "ci: Go is not installed; the Go-free gate passed" >&2
    exit 0
fi

go vet ./...
if [ -n "$(gofmt -l .)" ]; then
    echo "ci: gofmt reported unformatted files:" >&2
    gofmt -l . >&2
    exit 1
fi
go test ./... -count=1 -timeout 60m
