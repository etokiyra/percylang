#!/bin/sh
# Verify and install a local bootstrap seed index.
#
# Usage: sh tools/update_seed.sh <index-dir> [destination-bootstrap-dir]
#
# The index contains seed.toml and the named seed artifact. This script checks
# the manifest version, file name, and SHA-256 digest with sha256sum, then copies
# the artifact and manifest into the destination (default: bootstrap/).
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
index="${1:-}"
destination="${2:-$root/bootstrap}"

if [ -z "$index" ]; then
    echo "update_seed: usage: update_seed.sh <index-dir> [destination]" >&2
    exit 2
fi

manifest="$index/seed.toml"
if [ ! -f "$manifest" ]; then
    echo "update_seed: $manifest is missing" >&2
    exit 1
fi

version=$(sed -n 's/^seed_version=//p' "$manifest")
file=$(sed -n 's/^file=//p' "$manifest")
expected=$(sed -n 's/^sha256=//p' "$manifest")

if [ "$version" != "1" ]; then
    echo "update_seed: unsupported or missing seed_version" >&2
    exit 1
fi
case "$file" in
    ""|.|..|*/*|*\\*)
        echo "update_seed: invalid seed file name" >&2
        exit 1
        ;;
esac
case "$expected" in
    *[!0-9a-f]*|"")
        echo "update_seed: invalid sha256" >&2
        exit 1
        ;;
esac
if [ "${#expected}" -ne 64 ]; then
    echo "update_seed: invalid sha256" >&2
    exit 1
fi

artifact="$index/$file"
if [ ! -f "$artifact" ]; then
    echo "update_seed: $artifact is missing" >&2
    exit 1
fi
actual=$(sha256sum "$artifact" | awk '{print $1}')
if [ "$actual" != "$expected" ]; then
    echo "update_seed: checksum mismatch: expected $expected, computed $actual" >&2
    exit 1
fi

mkdir -p "$destination"
cp "$artifact" "$destination/$file"
cp "$manifest" "$destination/seed.toml"
echo "updated $destination/$file"
