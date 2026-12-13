#!/usr/bin/env sh
# Build every PocketGrid binary for the current platform.
# Optional: GOOS=android GOARCH=arm64 ./scripts/build.sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
out="$root/dist"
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
