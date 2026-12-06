#!/bin/sh
# Regenerate the checked-in expectations for tests/functions.
#
# Usage: sh tools/update_function_expectations.sh
#
# Each tests/functions/<name>.pcy (with an optional <name>.import.pcy as
# input2.txt) is emitted by selfhost/functions.pcy: the literal pool, the
# "=== functions ===" marker, and the function bodies. The whole output becomes
# <name>.expected. The driver is built from the checked-in native seed.
#
# The Go differential test still renders the same programs with the reference
# generator, so review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_function_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-function-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

probe="$tmp/functions"
if ! "$purr" build selfhost/functions.pcy -o "$probe" >/dev/null; then
    echo "update_function_expectations: building selfhost/functions.pcy failed" >&2
    exit 1
fi

cases=0
for source in tests/functions/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work="$tmp/$name"
    mkdir -p "$work"
    cp "$source" "$work/input.txt"
    if [ -f "tests/functions/$name.import.pcy" ]; then
        cp "tests/functions/$name.import.pcy" "$work/input2.txt"
    else
        : >"$work/input2.txt"
    fi
    if ! (cd "$work" && "$probe" >stdout.txt 2>stderr.txt); then
        echo "update_function_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$work/stderr.txt" ]; then
        echo "update_function_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    cp "$work/stdout.txt" "tests/functions/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated function expectations for %s cases\n' "$cases"
