# PocketGrid

PocketGrid turns phones running Termux into an **opt-in, home-network compute pool**. It is designed for intermittent, ARM-based devices: work is admitted only when a node is on an approved Wi-Fi network, charging, cool enough, and has enough battery. A laptop is an operator console, not a worker.

This is deliberately not a “mini cloud” or an attempt to run Pterodactyl Wings on Android. Stock Android + Termux does not provide a supported Docker daemon, cgroups, or reliable background execution. PocketGrid instead schedules restartable process workloads, with a future optional `proot` sandbox. A conventional Linux server can still run Pterodactyl alongside the grid for workloads that need Docker.

## What it should do

- Join several trusted Termux phones to one private grid.
- Automatically drain a node when it leaves home Wi-Fi, is unplugged, gets hot, has low battery, or is manually paused.
- Place only suitable jobs on eligible ARM64 nodes and reschedule **restartable** jobs after a node disappears.
- Expose one CLI on the laptop for inventory, logs, job submission, and carefully scoped remote commands.
- Keep all control traffic private and mutually authenticated.

## The shape of the system

```text
laptop: pocketctl ── SSH / HTTPS ── controller (always-on phone or small server)
                                         │
                              encrypted control plane
                    ┌────────────────────┼────────────────────┐
                 agent: phone A       agent: phone B       agent: phone C
                 runner + monitor     runner + monitor     runner + monitor
```

The controller owns desired state, the scheduler, job history, and the node registry. Each node runs a small agent which reports health and starts/stops only signed, declared workloads. Agents initiate their connection to the controller; do **not** open SSH on every phone to the internet.

See [the architecture](docs/architecture.md), [safety model](docs/safety.md), and [MVP plan](docs/mvp.md) before implementing.

## Recommended first deployment

Use an inexpensive always-on device as controller (an old plugged-in phone can work, but a Raspberry Pi, mini PC, or VPS reachable over Tailscale is much more reliable). Phones are workers only.

1. Create a private network with Tailscale or WireGuard.
2. Install `pocket-agent` in Termux on each worker.
3. Approve the home SSID/BSSID, battery, charging, temperature, storage, and data-use policies per node.
4. Run `pocket-controller` on the stable controller.
5. Use `pocketctl` from the laptop to submit a small restartable job.

The controller must be reachable even while workers move in and out of home Wi-Fi. If it is a phone, keep it charging, exempt the service from battery optimization, and expect Android to be less reliable than a Linux host.

## Non-goals for version 1

- Running arbitrary Docker images / Pterodactyl Wings on unrooted Android.
- High availability for stateful databases, Minecraft worlds, or storage systems.
- Publicly exposing worker SSH ports.
- Migrating a live process between phones.

## Project status

Milestone 1 is implemented: enrollment, persisted node identities, agent heartbeats, automatic drain/rejoin based on local policy, controller-side offline detection, and `pocketctl nodes` / `pocketctl drain`.

An operator drain is persistent: use `pocketctl ready NODE_ID` to permit that phone to accept work again.

## Run the current prototype

The prototype uses plain HTTP and bearer-style tokens, so run it only on a trusted private network while mTLS is being added. Tailscale is the intended transport.

```sh
# On the laptop or stable controller host
go run ./cmd/controller \
  --listen :8787 \
  --join-token 'a-long-random-enrollment-token' \
  --admin-token 'a-different-long-random-admin-token'

# On a Termux worker (after copying/building pocket-agent)
pocket-agent enroll \
  --controller http://CONTROLLER_TAILSCALE_IP:8787 \
  --join-token 'a-long-random-enrollment-token' \
  --name 'mum-phone' --labels 'arch=arm64,zone=home'

# Edit ~/.config/pocketgrid/agent.json and set allowed_ssids, then run it.
pocket-agent run

# On the laptop
pocketctl nodes --controller http://CONTROLLER_TAILSCALE_IP:8787 \
  --token 'a-different-long-random-admin-token'
```

Cross-compile an Android ARM64 agent from a Go development machine with:

```sh
GOOS=android GOARCH=arm64 go build -o pocket-agent ./cmd/agent
```

Use `sh scripts/build.sh --install` to compile all binaries and install them on your PATH. On Termux this installs to `$PREFIX/bin`; on normal Linux it installs to `~/.local/bin` (and prints the one-line PATH setup if needed). `sh deploy/termux/install.sh` remains the phone-focused setup script and also enables the Termux:Boot launcher.

There is intentionally no remote command execution yet. It belongs after mutual TLS, command allow-lists, audit logs, execution timeouts, and signed workload manifests are in place.
