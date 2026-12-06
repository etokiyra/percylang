#!/bin/sh
# Regenerate the checked-in expectations for tests/checker.
#
# Usage: sh tools/update_checker_expectations.sh
#
# Each tests/checker/<name>.pcy is checked by the Percy-written checker driver,
# selfhost/check.pcy, as the root module input.txt; an optional sibling
# <name>.import.pcy becomes input2.txt, and an empty input2.txt is written
# otherwise. The driver's rendered result (an "ok modules ... types ..." line or
# an "error <phase> <kind> <file> <line> <column> <message>" line) is written to
# <name>.expected.
#
# The driver is built from the checked-in native seed. The Go differential test
# still checks every case with the reference checker and compares the rendering,
# so review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_checker_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-checker-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

checker="$tmp/checker"
if ! "$purr" build selfhost/check.pcy -o "$checker" >/dev/null; then
    echo "update_checker_expectations: building selfhost/check.pcy failed" >&2
    exit 1
fi

for source in tests/checker/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    case "$name" in
    *.import) continue ;;
    esac
    case_dir="$tmp/$name"
    mkdir -p "$case_dir"
    cp "$source" "$case_dir/input.txt"
    if [ -f "tests/checker/$name.import.pcy" ]; then
        cp "tests/checker/$name.import.pcy" "$case_dir/input2.txt"
    else
        : >"$case_dir/input2.txt"
    fi
    if ! (cd "$case_dir" && "$checker" >stdout.txt 2>stderr.txt); then
        echo "update_checker_expectations: $name failed to run" >&2
        exit 1
    fi
    if [ -s "$case_dir/stderr.txt" ]; then
        echo "update_checker_expectations: $name wrote to stderr" >&2
        cat "$case_dir/stderr.txt" >&2
        exit 1
    fi
    cp "$case_dir/stdout.txt" "tests/checker/$name.expected"
done

printf 'regenerated checker expectations for %s cases\n' "$(find tests/checker -name '*.pcy' ! -name '*.import.pcy' | wc -l)"
