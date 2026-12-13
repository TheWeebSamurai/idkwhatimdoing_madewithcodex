# MVP plan

## Milestone 0 — prove the environment

On two disposable/low-risk phones, validate Termux:Boot, battery-optimization behavior, Wi-Fi detection, charging/battery readings, outbound private-network connectivity, and a long-running process. This research prevents building a scheduler around signals Android does not expose consistently on the target devices.

## Milestone 1 — inventory and presence

Deliverables:

- Go binaries: `pocket-controller`, `pocket-agent`, `pocketctl`.
- One-time enrollment and mutually authenticated agent connection.
- Heartbeats and `pocketctl nodes` showing `ready`, `busy`, `draining`, `offline`.
- Local policy evaluator and automatic drain/rejoin based on approved Wi-Fi and charging state.

Acceptance test: disconnect a worker from home Wi-Fi; within 45 seconds it drains, then reports offline; reconnect it and it becomes ready without manual intervention.

## Milestone 2 — safe process execution

Deliverables:

- Signed workload manifest and a single ephemeral `exec` workload.
- Assignment leases, stdout/stderr capture with size retention, graceful stop.
- `pocketctl jobs apply`, `status`, and `logs`.
- Capacity/concurrency guardrails and an audited `exec` limited to an operator allow-list.

Acceptance test: submit two replicas, remove one worker, verify the eligible replica is restarted on another worker and duplicate side effects are avoided.

## Milestone 3 — operational hardening

Add metrics, versioned upgrades with rollback, encrypted secret delivery, placement constraints, anti-affinity, controller backup/restore, and integration with a real Linux/Pterodactyl host for Docker-only workloads.

## Suggested repository layout

```text
cmd/controller/        controller entry point
cmd/agent/             Termux agent entry point
cmd/pocketctl/         laptop CLI
internal/api/          protocol and auth
internal/scheduler/    reconciliation and placement
internal/agent/        policy, telemetry, runner
deploy/termux/         install and Termux:Boot scripts
docs/                  this design
```

## Decisions needed before coding Milestone 1

1. The preferred controller host (old phone, Raspberry Pi/mini PC, or VPS).
2. Whether all devices can use Tailscale, or WireGuard must be self-hosted.
3. The first real workload and whether it is safe to restart/duplicate.
4. Android versions and Termux source (F-Droid or GitHub releases recommended; do not mix sources).
