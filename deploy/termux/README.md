# Termux deployment

Install Termux and Termux:API from the same source (F-Droid or GitHub releases; never mix signatures). Install the companion Android app **Termux:Boot** for best-effort startup after reboot.

```sh
pkg update && pkg install termux-api
mkdir -p ~/.config/pocketgrid ~/.local/state ~/.termux/boot
# From a cloned PocketGrid repository, build and install the agent. This puts
# pocket-agent in $PREFIX/bin, which is already on Termux's PATH.
sh deploy/termux/install.sh
pocket-agent enroll --controller http://CONTROLLER_TAILSCALE_IP:8787 \
  --join-token 'ENROLLMENT_TOKEN' --name 'kitchen-phone' --labels 'arch=arm64,zone=home'
# Edit ~/.config/pocketgrid/agent.json and add allowed_ssids before running it continuously.
cp /path/to/start-agent.sh ~/.termux/boot/pocketgrid-agent
chmod 700 ~/.termux/boot/pocketgrid-agent
```

To build all PocketGrid binaries and make them callable from any directory, run:

```sh
sh scripts/build.sh --install
```

Disable Android battery optimization for Termux and Termux:API. The agent uses `termux-battery-status` and `termux-wifi-connectioninfo`; without Termux:API it deliberately reports incomplete health information. Keep the controller private (Tailscale is recommended) and do not expose its plaintext HTTP endpoint to the public internet.
