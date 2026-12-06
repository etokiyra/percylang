#!/bin/sh
# Regenerate the checked-in lowering diagnostics for tests/native/bad.
#
# Usage: sh tools/update_native_bad_expectations.sh
#
# Each tests/native/bad/<name>.pcy is lowered by the native backend in its
# failure mode; the deterministic "error ..." line becomes <name>.expected. The
# absolute bad-directory path is replaced by the placeholder %BAD%, which the
# verifier substitutes before comparing.
#
# The probe is built from the checked-in native seed. Review the diff before
# committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_native_bad_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-native-bad-expect.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

probe="$tmp/native"
if ! "$purr" build selfhost/native.pcy -o "$probe" >/dev/null; then
    echo "update_native_bad_expectations: building selfhost/native.pcy failed" >&2
    exit 1
fi

bad="$root/tests/native/bad"
cases=0
for source in "$bad"/*.pcy; do
    name=${source##*/}
    name=${name%.pcy}
    if (cd "$tmp" && "$probe" lower "$source" >stdout.txt 2>stderr.txt); then
        echo "update_native_bad_expectations: $name unexpectedly succeeded" >&2
        exit 1
    else
        status=$?
    fi
    if [ "$status" -ne 1 ]; then
        echo "update_native_bad_expectations: $name exited $status, want 1" >&2
        exit 1
    fi
    if [ -s "$tmp/stderr.txt" ]; then
        echo "update_native_bad_expectations: $name wrote to stderr" >&2
        cat "$tmp/stderr.txt" >&2
        exit 1
    fi
    sed "s|$bad|%BAD%|g" "$tmp/stdout.txt" >"tests/native/bad/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated %s lowering diagnostics\n' "$cases"
