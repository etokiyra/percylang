#!/bin/sh
# Regenerate the checked-in expectations for tests/loader-env.
#
# Usage: sh tools/update_loader_env_expectations.sh
#
# Each tests/loader-env/<name>/ directory is copied outside the repository so
# the nearest-`std` ancestor cannot win, its `env` file supplies environment
# overrides with %ROOT% standing for the copy, and selfhost/load.pcy loads
# <copy>/main.pcy. The copy path is replaced by %ROOT% in <name>.expected.
#
# The driver is built from the checked-in native seed. The Go cross-check loads
# the same copies with the reference loader, so review the diff before
# committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

purr="${PURR_BOOTSTRAP:-$root/bootstrap/seeds/linux_amd64/purr_seed}"
[ -f "$purr" ] || {
    echo "update_loader_env_expectations: no native seed at $purr" >&2
    exit 1
}

tmp="${TMPDIR:-/tmp}/pcy-loader-env.$$"
mkdir -p "$tmp"
cleanup() {
    rm -rf "$tmp"
}
trap cleanup EXIT INT TERM HUP

probe="$tmp/loader"
if ! "$purr" build selfhost/load.pcy -o "$probe" >/dev/null; then
    echo "update_loader_env_expectations: building selfhost/load.pcy failed" >&2
    exit 1
fi

cases=0
for source in tests/loader-env/*/; do
    name=${source%/}
    name=${name##*/}
    copy="$tmp/$name"
    cp -R "tests/loader-env/$name" "$copy"
    work="$tmp/work-$name"
    mkdir -p "$work"
    printf '%s' "$copy/main.pcy" >"$work/input.txt"
    (
        while IFS='=' read -r key value || [ -n "$key" ]; do
            [ -z "$key" ] && continue
            case "$key" in
            \#*) continue ;;
            esac
            value=$(printf '%s' "$value" | sed "s|%ROOT%|$copy|g")
            export "$key=$value"
        done <"tests/loader-env/$name/env"
        cd "$work"
        "$probe" >stdout.txt 2>stderr.txt
    )
    if [ -s "$work/stderr.txt" ]; then
        echo "update_loader_env_expectations: $name wrote to stderr" >&2
        cat "$work/stderr.txt" >&2
        exit 1
    fi
    sed "s|$copy|%ROOT%|g" "$work/stdout.txt" >"tests/loader-env/$name.expected"
    cases=$((cases + 1))
done

printf 'regenerated loader environment expectations for %s cases\n' "$cases"
