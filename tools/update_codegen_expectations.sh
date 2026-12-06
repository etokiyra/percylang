#!/bin/sh
# Regenerate the checked-in expectations for tests/codegen.
#
# Usage: sh tools/update_codegen_expectations.sh
#
# Each tests/codegen/<name>.pcy is loaded, checked, and emitted as a complete C
# translation unit by the Percy-written pipeline driver selfhost/loadunit.pcy;
# the unit becomes <name>.expected. The driver is built from the checked-in
# native seed.
#
# The Go differential test still generates every unit with the reference loader,
# checker, and generator and compares byte for byte, so review the diff before
# committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_codegen_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-codegen-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

unit="$tmp/loadunit"
if ! "$purr" build selfhost/loadunit.pcy -o "$unit" >/dev/null; then
    echo "update_codegen_expectations: building selfhost/loadunit.pcy failed" >&2
    exit 1
fi

cases=0
for source in tests/codegen/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    work="$tmp/$name"
    mkdir -p "$work"
    printf '%s' "$root/$source" >"$work/input.txt"
    if ! (cd "$work" && "$unit" >stdout.txt 2>stderr.txt); then
        echo "update_codegen_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$work/stderr.txt" ]; then
        echo "update_codegen_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    cp "$work/stdout.txt" "tests/codegen/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated codegen expectations for %s units\n' "$cases"
