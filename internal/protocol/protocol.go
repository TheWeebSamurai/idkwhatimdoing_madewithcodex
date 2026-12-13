package protocol

import "time"

// NodeState is controlled by the agent's local safety policy and controller liveness.
type NodeState string

const (
	StateReady    NodeState = "ready"
	StateBusy     NodeState = "busy"
	StateDraining NodeState = "draining"
	StateOffline  NodeState = "offline"
)

type Health struct {
	WiFiSSID      string `json:"wifi_ssid,omitempty"`
	WiFiBSSID     string `json:"wifi_bssid,omitempty"`
	BatteryPct    int    `json:"battery_pct,omitempty"`
	IsCharging    bool   `json:"is_charging"`
	FreeStorageMB int64  `json:"free_storage_mb,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

type Node struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Labels        map[string]string `json:"labels,omitempty"`
	State         NodeState         `json:"state"`
	Health        Health            `json:"health"`
	JoinedAt      time.Time         `json:"joined_at"`
	LastHeartbeat time.Time         `json:"last_heartbeat"`
}

type RegisterRequest struct {
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels,omitempty"`
}

type RegisterResponse struct {
	Node  Node   `json:"node"`
	Token string `json:"token"`
}

type HeartbeatRequest struct {
	State  NodeState `json:"state"`
	Health Health    `json:"health"`
}

type DrainRequest struct {
	Reason string `json:"reason"`
}
