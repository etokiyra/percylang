#!/bin/sh
# Percy toolchain installer.
#
# Run from a checkout of the repository:
#
#     sh tools/install.sh [--prefix DIR]
#
# If PURR_BOOTSTRAP (or `purr` on PATH) names an existing compiler, it is used.
# Otherwise the checked-in C bootstrap seed is compiled with CC, and the seed
# builds the native toolchain. The installer then puts the native compiler at
# <prefix>/bin/purr, installs the standard library under
# <prefix>/lib/percy/std, and verifies the installed binary by rebuilding
# purr.pcy. The default prefix is PERCY_PREFIX or $HOME/.local.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

if [ -n "${PERCY_SEED_INDEX:-}" ]; then
    sh "$root/tools/update_seed.sh" "$PERCY_SEED_INDEX" "$root/bootstrap"
fi

bootstrapper="${PURR_BOOTSTRAP:-purr}"
if ! command -v "$bootstrapper" >/dev/null 2>&1; then
    if [ -x "$bootstrapper" ]; then
        :
    elif [ -f "$root/bootstrap/purr_seed.c" ]; then
        echo "install: no bootstrap purr; building the C seed" >&2
        bootstrapper=$(sh "$root/tools/build_seed.sh" "${TMPDIR:-/tmp}/percy-bootstrap-seed")
    else
        echo "install: no bootstrap purr and no C seed; set PURR_BOOTSTRAP or put purr on PATH" >&2
        exit 1
    fi
fi

if [ ! -f purr.pcy ]; then
    echo "install: run this from a Percy checkout (purr.pcy not found)" >&2
    exit 1
fi

exec "$bootstrapper" self install "$@"
