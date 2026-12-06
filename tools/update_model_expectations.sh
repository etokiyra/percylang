#!/bin/sh
# Regenerate the checked-in expectations for tests/semantics and
# tests/declarations.
#
# Usage: sh tools/update_model_expectations.sh
#
# tests/semantics/<name>.pcy (with an optional <name>.import.pcy as input2.txt)
# is checked by selfhost/semantics.pcy, whose rendering of the resolved model
# becomes tests/semantics/<name>.expected. tests/declarations/<name>.pcy is
# emitted by selfhost/declarations.pcy, whose C declaration section becomes
# tests/declarations/<name>.expected.
#
# Both drivers are built from the checked-in native seed. The Go differential
# tests still render the same cases with the reference implementation, so review
# the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_model_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-model-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

run_group() {
    driver=$1
    group=$2
    probe="$tmp/$driver"
    if ! "$purr" build "selfhost/$driver.pcy" -o "$probe" >/dev/null; then
        echo "update_model_expectations: building selfhost/$driver.pcy failed" >&2
        exit 1
    fi
    cases=0
    for source in "tests/$group"/*.pcy; do
        name=${source##*/}
        name=${name%.pcy}
        case "$name" in
        *.import) continue ;;
        esac
        work="$tmp/$group-$name"
        mkdir -p "$work"
        cp "$source" "$work/input.txt"
        if [ -f "tests/$group/$name.import.pcy" ]; then
            cp "tests/$group/$name.import.pcy" "$work/input2.txt"
        else
            : >"$work/input2.txt"
        fi
        if ! (cd "$work" && "$probe" >stdout.txt 2>stderr.txt); then
            echo "update_model_expectations: $group/$name failed to run" >&2
            exit 1
        fi
        if [ -s "$work/stderr.txt" ]; then
            echo "update_model_expectations: $group/$name wrote to stderr" >&2
            cat "$work/stderr.txt" >&2
            exit 1
        fi
        cp "$work/stdout.txt" "tests/$group/$name.expected"
        cases=$((cases + 1))
    done
    printf 'regenerated %s expectations for %s cases\n' "$group" "$cases"
}

run_group semantics semantics
run_group declarations declarations
