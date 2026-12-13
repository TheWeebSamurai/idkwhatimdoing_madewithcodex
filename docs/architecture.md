# Architecture

## Design choices

| Concern | Decision | Why |
| --- | --- | --- |
| Control plane | One controller with SQLite at first | Easy to audit and recover; no distributed-database fantasy on phones. |
| Connectivity | Tailscale/WireGuard, agent-initiated TLS connection | Works through NAT and avoids exposed worker ports. |
| Scheduling | Labels, resource reservations, eligibility policy, leases | A scheduler should treat a phone departure as normal. |
| Workload type | Declarative process bundles, ARM64 only | Fits Termux; no Docker/cgroup dependency. |
| Isolation | Unix user where possible; later `proot`; never assume strong sandboxing | `proot` is compatibility isolation, not a security boundary. |
| Operator access | `pocketctl` talks to controller; audited exec requests | Central authorization and logs. |

## Components

### Controller

Runs on a stable host. It stores node identity, policy, desired workload replicas, assignments, logs metadata, and events. It exposes a mutually authenticated HTTPS API to agents and an HTTPS/SSH-accessible API to `pocketctl`.

Scheduler loop:

1. Mark a node `offline` after missed heartbeats.
2. Mark it `draining` immediately when its agent reports an ineligible condition.
3. Stop assigning new work to draining/offline nodes.
4. Reconcile each declared replica onto an eligible node.
5. Fence the old assignment with a lease token so a delayed node cannot continue an obsolete replica.

### Agent

Runs in Termux under Termux:Boot (best effort) and maintains an outbound authenticated connection. It gathers only the signals needed for policy: network identity, battery, power state, thermal status if accessible, free storage, load, architecture, and runner versions.

It evaluates local safety policy before accepting an assignment. The controller may request work, but an agent can always refuse or drain itself. This prevents a stale controller from keeping a travelling or overheating phone busy.

### Runner

The runner executes a versioned bundle with declared command, environment references, working directory, CPU/memory *targets*, health check, and shutdown timeout. Since Android cannot enforce resource limits like Linux cgroups, limits are cooperative: lower process priority, an allowed-concurrency cap, and agent-side watchdogs. Start with low-impact tasks such as bots, static-site builds, queue consumers, test workers, and download/transcode queues.

## Node state machine

```text
enrolling → ready ⇄ busy
                │      │
                └──→ draining → offline
                         │
                         └────────────→ ready
```

`draining` means: no new allocations; restartable allocations receive a graceful stop; controller replaces them elsewhere. It is triggered by loss of approved Wi-Fi, battery below threshold, unplugged state (if required), thermal threshold, manual pause, low free storage, or loss of controller reachability beyond a local grace period.

## Placement rules

An allocation is eligible only when every condition matches:

- architecture and required labels match (`arm64`, `home`, `phone`);
- node is `ready` or has available capacity;
- node policy permits the workload class;
- declared CPU/memory/storage reservations fit the agent-reported capacity;
- node has a valid controller lease; and
- workload is allowed to restart elsewhere.

Rank candidates by current reservations, recent thermal pressure, battery headroom, network quality, and anti-affinity (avoid placing all replicas on the same phone).

## Workload classes

- **Ephemeral** — may be killed anytime; best first target.
- **Restartable** — controller can restart it elsewhere; its state must live on external storage/service.
- **Pinned** — stays on a named node; no automatic failover.
- **Stateful** — excluded from v1. Use a proper always-on Linux host and backups.

## CLI sketch

```text
pocketctl nodes
pocketctl node drain mum-phone --reason "leaving home"
pocketctl jobs apply worker.yaml
pocketctl jobs status
pocketctl logs image-worker --follow
pocketctl exec --selector 'label=home' -- uptime
```

`exec` must require an explicit selector, show its target list before execution (unless `--yes`), be role-authorized, time-limited, and fully logged. It should be disabled by default for unattended service accounts.
