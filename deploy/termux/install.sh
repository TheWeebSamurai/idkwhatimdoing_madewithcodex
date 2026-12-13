#!/data/data/com.termux/files/usr/bin/sh
# Install PocketGrid's agent from a checked-out source repository.
# Run this script from the repository root:
#   sh deploy/termux/install.sh
set -eu

if [ -z "${PREFIX:-}" ] || [ ! -d "$PREFIX" ]; then
  echo "This installer must run inside Termux." >&2
  exit 1
fi

root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)

echo "Installing required Termux packages..."
pkg install -y golang termux-api

echo "Building and installing pocket-agent into $PREFIX/bin..."
cd "$root"
go build -trimpath -o "$PREFIX/bin/pocket-agent" ./cmd/agent
chmod 700 "$PREFIX/bin/pocket-agent"

mkdir -p "$HOME/.local/state"
echo "Installed: $(command -v pocket-agent)"
echo "Next: pocket-agent enroll --controller http://CONTROLLER:8787 --join-token TOKEN --name PHONE_NAME"

if command -v termux-wake-lock >/dev/null 2>&1; then
  mkdir -p "$HOME/.termux/boot"
  cp "$root/deploy/termux/start-agent.sh" "$HOME/.termux/boot/pocketgrid-agent"
  chmod 700 "$HOME/.termux/boot/pocketgrid-agent"
  echo "Installed Termux:Boot launcher. Install the Termux:Boot Android app to use it after reboot."
fi
