#!/bin/sh
# Regenerate the checked-in expectations for tests/unit-errors.
#
# Usage: sh tools/update_unit_error_expectations.sh
#
# Each tests/unit-errors/<name>.pcy (with an optional <name>.import.pcy as
# input2.txt) is handed to selfhost/unit.pcy, whose one-line `error ...`
# rejection becomes <name>.expected. The driver is built from the checked-in
# native seed.
#
# The Go differential test still renders the same rejection with the reference
# generator, so review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_unit_error_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-unit-error-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

probe="$tmp/unit"
if ! "$purr" build selfhost/unit.pcy -o "$probe" >/dev/null; then
    echo "update_unit_error_expectations: building selfhost/unit.pcy failed" >&2
    exit 1
fi

cases=0
for source in tests/unit-errors/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    work="$tmp/$name"
    mkdir -p "$work"
    cp "$source" "$work/input.txt"
    if [ -f "tests/unit-errors/$name.import.pcy" ]; then
        cp "tests/unit-errors/$name.import.pcy" "$work/input2.txt"
    else
        : >"$work/input2.txt"
    fi
    if ! (cd "$work" && "$probe" >stdout.txt 2>stderr.txt); then
        echo "update_unit_error_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$work/stderr.txt" ]; then
        echo "update_unit_error_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    if ! grep -q '^error ' "$work/stdout.txt"; then
        echo "update_unit_error_expectations: $name was accepted" >&2
        exit 1
    fi
    cp "$work/stdout.txt" "tests/unit-errors/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated unit-error expectations for %s cases\n' "$cases"
