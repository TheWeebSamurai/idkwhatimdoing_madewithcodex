#!/usr/bin/env sh
# Build every PocketGrid binary for the current platform.
# Add --install to also place them on PATH:
#   Termux: $PREFIX/bin
#   Linux:  ~/.local/bin
# Optional: GOOS=android GOARCH=arm64 ./scripts/build.sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
out="$root/dist"
install=false
if [ "${1:-}" = "--install" ]; then install=true; fi
mkdir -p "$out"

build() {
  name=$1
  package=$2
  printf 'Building %s...\n' "$name"
  go build -trimpath -o "$out/$name" "$package"
}

build pocket-controller ./cmd/controller
build pocketctl ./cmd/pocketctl
build pocket-agent ./cmd/agent

printf 'Built binaries in %s\n' "$out"

if [ "$install" = true ]; then
  if [ -n "${PREFIX:-}" ] && [ -d "$PREFIX/bin" ]; then
    bindir="$PREFIX/bin"
  else
    bindir="$HOME/.local/bin"
    mkdir -p "$bindir"
  fi
  for binary in pocket-controller pocketctl pocket-agent; do
    install -m 755 "$out/$binary" "$bindir/$binary"
  done
  printf 'Installed commands in %s\n' "$bindir"
  case ":$PATH:" in
    *":$bindir:"*) ;;
    *) printf 'Add this to your shell profile, then open a new terminal:\n  export PATH="%s:$PATH"\n' "$bindir" ;;
  esac
fi
