# Safety and reliability model

## Important realities

- Termux processes may be killed by Android battery management. Termux:Boot and battery-optimization exemptions help, but do not create server-grade availability.
- Phones are ARM devices. x86-only binaries and many game-server distributions will not run.
- Home Wi-Fi SSID alone can be spoofed. Treat it as a convenience signal; private-network membership plus mutual TLS is the access boundary.
- Phone storage is not a durable distributed volume. Keep authoritative data outside the grid and back it up.
- Never run arbitrary untrusted tenant code on personal phones. The owner of a node must trust every permitted workload.

## Default admission policy

```yaml
nodePolicy:
  allowedNetworks:
    - ssid: "HomeWiFi"
      # Optional BSSID allow-list prevents accidental joins to similarly named Wi-Fi.
  requireCharging: true
  minBatteryPercent: 65
  maxThermalStatus: moderate
  minFreeStorageGiB: 8
  maxConcurrentWorkloads: 2
  leaveGraceSeconds: 45
```

The agent should immediately enter `draining` if it loses the approved network. A short grace period avoids flapping when a phone walks between rooms. It should not wait for the controller to notice.

## Identity and access

1. Generate a unique key pair during agent enrollment.
2. An operator approves the displayed one-time enrollment code on the controller.
3. Controller signs a node certificate with a short lifetime; agents rotate it.
4. Agents accept only the controller CA pin and verify signed assignments.
5. `pocketctl` uses separate operator credentials and roles: viewer, scheduler, operator, admin.

Do not reuse the same private key or SSH password across phones. Secrets provided to a workload should be short-lived and scoped; do not place them in YAML, shell history, or logs.

## Recovery

- Heartbeat interval: 15 seconds; offline threshold: 60 seconds initially.
- Every allocation carries an expiry lease; the runner stops when it cannot renew it for a bounded period.
- Use idempotency keys for queued jobs, because replacement may overlap after a network partition.
- Persist controller data and back up its SQLite database before upgrades.
- Keep a physical/manual kill switch: `pocket-agent pause` and a controller-side global pause.
