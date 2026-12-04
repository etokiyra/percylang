#!/bin/sh
# Build the checked-in Percy C bootstrap seed.
#
# Usage: sh tools/build_seed.sh [output]
#
# The seed is generated from purr.pcy by the Percy-written compiler and does not
# need Go. It still needs a C compiler and Boehm GC for this one bootstrap step;
# every stage after it is native Percy.
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
seed="$root/bootstrap/purr_seed.c"
runtime="$root/runtime/csrc/percy_runtime.c"
output="${1:-${TMPDIR:-/tmp}/percy-bootstrap-seed}"
compiler="${CC:-cc}"

if [ ! -f "$seed" ]; then
    echo "build_seed: $seed is missing" >&2
    exit 1
fi

cflags=""
libs="-lgc"
if command -v pkg-config >/dev/null 2>&1 && pkg-config --exists bdw-gc; then
    cflags=$(pkg-config --cflags bdw-gc)
    libs=$(pkg-config --libs bdw-gc)
fi

# shellcheck disable=SC2086
"$compiler" -std=c11 -O2 $cflags -I"$root/runtime/csrc" \
    -o "$output" "$seed" "$runtime" $libs
printf '%s\n' "$output"
