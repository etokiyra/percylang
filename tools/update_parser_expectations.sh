#!/bin/sh
# Regenerate the checked-in expectations for tests/parser.
#
# Usage: sh tools/update_parser_expectations.sh
#
# Each tests/parser/<name>.pcy is parsed by the Percy-written parser driver,
# selfhost/parse.pcy, and its canonical AST rendering (or one
# "error <line> <column> <message>" line) is written to <name>.expected. The
# driver reads the fixed path input.txt, so every case runs in its own directory.
#
# The parser driver is built from the checked-in native seed. The Go side of
# the differential test still parses every case with the reference parser and
# compares the rendering, so review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_parser_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-parser-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

parser="$tmp/parser"
if ! "$purr" build selfhost/parse.pcy -o "$parser" >/dev/null; then
    echo "update_parser_expectations: building selfhost/parse.pcy failed" >&2
    exit 1
fi

for source in tests/parser/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case_dir="$tmp/$name"
    mkdir -p "$case_dir"
    cp "$source" "$case_dir/input.txt"
    if ! (cd "$case_dir" && "$parser" >stdout.txt 2>stderr.txt); then
        echo "update_parser_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$case_dir/stderr.txt" ]; then
        echo "update_parser_expectations: $name wrote to stderr" >&2
        cat "$case_dir/stderr.txt" >&2
        exit 1
    fi
    cp "$case_dir/stdout.txt" "tests/parser/$name.expected"
done

printf 'regenerated parser expectations for %s cases\n' "$(ls tests/parser/*.pcy | wc -l)"
