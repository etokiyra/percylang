#!/bin/sh
# Regenerate the checked-in expectations for tests/expressions.
#
# Usage: sh tools/update_expression_expectations.sh
#
# Each tests/expressions/<name>.pcy (with an optional <name>.import.pcy as
# input2.txt) is walked by selfhost/expressions.pcy: one "expr"/"fail" line per
# expression node, then "=== literal pool ===" and the pooled declarations. The
# whole output becomes <name>.expected. The driver is built from the checked-in
# native seed.
#
# The Go cross-check still rebuilds the expected lines from referenceExpressions
# and the reference literal pool, so review the diff before committing a
# regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_expression_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-expression-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

probe="$tmp/probe"
if ! "$purr" build selfhost/expressions.pcy -o "$probe" >/dev/null; then
    echo "update_expression_expectations: building selfhost/expressions.pcy failed" >&2
    exit 1
fi

cases=0
for source in tests/expressions/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work="$tmp/case-$name"
    mkdir -p "$work"
    cp "$source" "$work/input.txt"
    if [ -f "tests/expressions/$name.import.pcy" ]; then
        cp "tests/expressions/$name.import.pcy" "$work/input2.txt"
    else
        : >"$work/input2.txt"
    fi
    if ! (cd "$work" && "$probe" >stdout.txt 2>stderr.txt); then
        echo "update_expression_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$work/stderr.txt" ]; then
        echo "update_expression_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    cp "$work/stdout.txt" "tests/expressions/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated expression expectations for %s cases\n' "$cases"
