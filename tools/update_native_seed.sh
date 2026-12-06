#!/bin/sh
# Regenerate the per-platform native bootstrap seed and its manifest.
#
# Usage: sh tools/update_native_seed.sh
#
# The platform directory is bootstrap/seeds/<os>_<arch>/, selected from uname.
# The compiler is PURR_BOOTSTRAP when set, otherwise the checked-in seed for the
# same platform. The new ELF is written to purr_seed and indexed by seed.toml
# with its platform and SHA-256.
#
# The x86-64 seed is the only implemented target today; PLATFORMS.md records the
# AArch64 plan. Review the diff before committing a regeneration.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

system=$(uname -s 2>/dev/null || echo unknown)
machine=$(uname -m 2>/dev/null || echo unknown)
case "$system" in
Linux) platform=linux ;;
*)
    echo "update_native_seed: unsupported operating system $system" >&2
    exit 1
    ;;
esac
case "$machine" in
x86_64 | amd64) machine=amd64 ;;
aarch64 | arm64)
    echo "update_native_seed: AArch64 is not implemented yet; see PLATFORMS.md" >&2
    exit 1
    ;;
*)
    echo "update_native_seed: unsupported architecture $machine" >&2
    exit 1
    ;;
esac

directory="$root/bootstrap/seeds/${platform}_${machine}"
if ! mkdir -p "$directory"; then
    echo "update_native_seed: cannot create $directory" >&2
    exit 1
fi
compiler="${PURR_BOOTSTRAP:-$directory/purr_seed}"
if [ ! -f "$compiler" ]; then
    echo "update_native_seed: no compiler at $compiler" >&2
    exit 1
fi

tmp="${TMPDIR:-/tmp}/pcy-native-seed.$$"
trap 'rm -rf "$tmp"' EXIT INT TERM HUP
mkdir -p "$tmp"
"$compiler" self build --output "$tmp/purr_seed" >/dev/null
cp "$tmp/purr_seed" "$directory/purr_seed"
chmod 755 "$directory/purr_seed"
digest=$(sha256sum "$directory/purr_seed" | cut -d' ' -f1)
printf 'seed_version=1\nplatform=%s/%s\nfile=purr_seed\nsha256=%s\n' \
    "$platform" "$machine" "$digest" >"$directory/seed.toml"
printf 'updated %s\n' "$directory/purr_seed"
