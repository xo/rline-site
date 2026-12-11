#!/usr/bin/env bash
# Makes the recordings of the site with cmd/record. The recorder writes the
# output of each recording to a terminal of libghostty-vt, the terminal of
# Ghostty as a library, so this script builds libghostty-vt first, once, and
# then runs the recorder with the build tag ghostty. Run it in the repository
# root, with the names of the scripts of recordings/, or -all:
#
#   bash scripts/record.sh sql
#   bash scripts/record.sh -all
#
# The build of libghostty-vt needs CMake, Zig and a C compiler, and it fetches
# the source of Ghostty. It goes to $XDG_CACHE_HOME/rline-site/libghostty, or
# ~/.cache/rline-site/libghostty, in a folder for the version of
# go.mitchellh.com/libghostty in go.mod. See docs/RECORDING.md.

set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off

module=go.mitchellh.com/libghostty
version=$(go list -m -f '{{.Version}}' "$module")
src=$(go mod download -json "$module@$version" | sed -n 's/^\t"Dir": "\(.*\)",$/\1/p')
cache=${XDG_CACHE_HOME:-$HOME/.cache}/rline-site/libghostty/$version
out=$cache/build/_deps/ghostty-src/zig-out

if [ ! -f "$out/lib/pkgconfig/libghostty-vt.pc" ]; then
  # A failed build leaves its files in the folder. The copy writes over
  # them, and CMake builds again what changed.
  echo "building libghostty-vt $version in $cache"
  mkdir -p "$cache"
  cp -r "$src/." "$cache"
  chmod -R u+w "$cache"
  cmake -S "$cache" -B "$cache/build" -DCMAKE_BUILD_TYPE=Release >/dev/null
  cmake --build "$cache/build" -j "$(nproc 2>/dev/null || echo 4)"
fi

export PKG_CONFIG_PATH=$out/lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}
exec go run -tags ghostty ./cmd/record "$@"
