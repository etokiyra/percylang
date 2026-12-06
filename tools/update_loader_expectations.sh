#!/bin/sh
# Regenerate the checked-in expectations for tests/loader.
#
# Usage: sh tools/update_loader_expectations.sh
#
# Each directory tests/loader/<name>/ is a module tree rooted at main.pcy. The
# Percy-written loader driver, selfhost/load.pcy, renders its module set:
#
#     ok <module_count>
#     module <id> <canonical_path>
#
# or a loader diagnostic. Canonical paths are absolute, so the corpus directory
# is replaced by the placeholder %LOADER% in tests/loader/<name>.expected; the
# verifier substitutes its own absolute tests/loader path before comparing.
#
# The driver is built from the checked-in native seed. The Go differential test
# still loads every tree with the reference loader and compares the rendering,
# so review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_loader_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-loader-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

loader="$tmp/loader"
if ! "$purr" build selfhost/load.pcy -o "$loader" >/dev/null; then
    echo "update_loader_expectations: building selfhost/load.pcy failed" >&2
    exit 1
fi

cases=0
for case_dir in tests/loader/*/; do
    name=${case_dir%/}
    name=${name##*/}
    work="$tmp/$name"
    mkdir -p "$work"
    absolute="$root/tests/loader/$name/main.pcy"
    printf '%s' "$absolute" >"$work/input.txt"
    if ! (cd "$work" && "$loader" >stdout.txt 2>stderr.txt); then
        echo "update_loader_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$work/stderr.txt" ]; then
        echo "update_loader_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    sed "s|$root/tests/loader|%LOADER%|g" "$work/stdout.txt" >"tests/loader/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated loader expectations for %s trees\n' "$cases"
