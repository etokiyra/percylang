#!/bin/sh
# Regenerate the checked-in expectations for tests/codegen-directives.
#
# Usage: sh tools/update_codegen_directive_expectations.sh
#
# Every tests/codegen-directives/<name>.txt is the directive input of
# selfhost/codegen.pcy; its full stdout becomes <name>.expected. The probe is
# built from the checked-in native seed.
#
# The Go test reconstructs the name/type lines from the reference-verified
# tables and recomputes every escape line with the reference generator, so
# review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_codegen_directive_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-codegen-directives.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

probe="$tmp/codegen"
if ! "$purr" build selfhost/codegen.pcy -o "$probe" >/dev/null; then
    echo "update_codegen_directive_expectations: building selfhost/codegen.pcy failed" >&2
    exit 1
fi

cases=0
for source in tests/codegen-directives/*.txt; do
    name=${source##*/}
    name=${name%.txt}
    work="$tmp/$name"
    mkdir -p "$work"
    cp "$source" "$work/input.txt"
    if ! (cd "$work" && "$probe" >stdout.txt 2>stderr.txt); then
        echo "update_codegen_directive_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$work/stderr.txt" ]; then
        echo "update_codegen_directive_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    cp "$work/stdout.txt" "tests/codegen-directives/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated codegen directive expectations for %s files\n' "$cases"
