#!/bin/sh
# Percy toolchain installer.
#
# Run from a checkout of the repository:
#
#     sh tools/install.sh [--prefix DIR]
#
# If PURR_BOOTSTRAP (or `purr` on PATH) names an existing compiler, it is used.
# Otherwise, on a platform with a checked-in native seed, that seed is verified
# and used directly; no Go and no C compiler are involved. Other platforms fall
# back to compiling the checked-in C seed with CC. The seed builds the native
# toolchain, which is installed at <prefix>/bin/purr with the standard library
# under <prefix>/lib/percy/std, and the installer verifies the installed binary
# by rebuilding purr.pcy. The default prefix is PERCY_PREFIX or $HOME/.local.
#
# PERCY_NATIVE_SEED_DIR overrides the native seed directory; set it to a
# missing directory to force the C fallback.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

if [ -n "${PERCY_SEED_INDEX:-}" ]; then
    sh "$root/tools/update_seed.sh" "$PERCY_SEED_INDEX" "$root/bootstrap"
fi

if [ ! -f purr.pcy ]; then
    echo "install: run this from a Percy checkout (purr.pcy not found)" >&2
    exit 1
fi

# native_seed_ready copies a verified native seed into the temporary directory
# and returns success. The copy gets the executable bit even when the checkout
# lost it, and the digest protects against a truncated or replaced artifact.
native_seed_ready() {
    command -v uname >/dev/null 2>&1 || return 1
    command -v sed >/dev/null 2>&1 || return 1
    command -v sha256sum >/dev/null 2>&1 || return 1
    command -v cut >/dev/null 2>&1 || return 1
    platform=$(uname -s 2>/dev/null || echo unknown)
    machine=$(uname -m 2>/dev/null || echo unknown)
    case "$machine" in
    x86_64 | amd64) machine=amd64 ;;
    esac
    case "$platform" in
    Linux) platform=linux ;;
    esac
    seed_dir="${PERCY_NATIVE_SEED_DIR:-$root/bootstrap/seeds/${platform}_${machine}}"
    manifest="$seed_dir/seed.toml"
    [ -f "$manifest" ] || return 1
    expected_platform=$(sed -n 's/^platform=//p' "$manifest")
    [ "$platform/$machine" = "$expected_platform" ] || return 1
    seed_name=$(sed -n 's/^file=//p' "$manifest")
    [ -n "$seed_name" ] || return 1
    native_seed="$seed_dir/$seed_name"
    [ -f "$native_seed" ] || return 1
    expected_digest=$(sed -n 's/^sha256=//p' "$manifest")
    [ -n "$expected_digest" ] || return 1
    actual_digest=$(sha256sum "$native_seed" | cut -d' ' -f1)
    [ "$actual_digest" = "$expected_digest" ] || return 1
    copied="${TMPDIR:-/tmp}/percy-native-seed.$$"
    cp "$native_seed" "$copied"
    chmod +x "$copied"
    bootstrapper=$copied
    return 0
}

bootstrapper="${PURR_BOOTSTRAP:-purr}"
copied_seed=""
if ! command -v "$bootstrapper" >/dev/null 2>&1; then
    if [ -f "$bootstrapper" ] && [ -x "$bootstrapper" ]; then
        :
    elif native_seed_ready; then
        copied_seed=$bootstrapper
        echo "install: no bootstrap purr; using the native seed" >&2
    elif [ -f "$root/bootstrap/purr_seed.c" ]; then
        echo "install: no bootstrap purr; building the C seed" >&2
        echo "install: warning: only Linux x86-64 is a supported target; see PLATFORMS.md" >&2
        bootstrapper=$(sh "$root/tools/build_seed.sh" "${TMPDIR:-/tmp}/percy-bootstrap-seed")
    else
        echo "install: no bootstrap purr and no usable seed; set PURR_BOOTSTRAP or put purr on PATH" >&2
        exit 1
    fi
fi

if "$bootstrapper" self install "$@"; then
    status=0
else
    status=$?
fi
if [ -n "$copied_seed" ]; then
    rm -f "$copied_seed"
fi
exit "$status"
