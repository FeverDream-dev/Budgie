package types

import "time"

type EventID string

type Event struct {
	ID        EventID           `json:"id"`
	Type      EventType         `json:"type"`
	Severity  Severity          `json:"severity"`
	Source    string            `json:"source"`
	Message   string            `json:"message"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

type EventType string

const (
	EventNodeJoined     EventType = "node_joined"
	EventNodeLeft       EventType = "node_left"
	EventNodeSuspect    EventType = "node_suspect"
	EventNodeDead       EventType = "node_dead"
	EventNodeDrained    EventType = "node_drained"
	EventNodeUncordoned EventType = "node_uncordoned"
	EventNodeRejoined   EventType = "node_rejoined"

	EventWorkloadDeployed    EventType = "workload_deployed"
	EventWorkloadUndeployed  EventType = "workload_undeployed"
	EventWorkloadStarted     EventType = "workload_started"
	EventWorkloadStopped     EventType = "workload_stopped"
	EventWorkloadFailed      EventType = "workload_failed"
	EventWorkloadRescheduled EventType = "workload_rescheduled"
	EventWorkloadHealthy     EventType = "workload_healthy"
	EventWorkloadUnhealthy   EventType = "workload_unhealthy"

	EventSnapshotCreated  EventType = "snapshot_created"
	EventSnapshotRestored EventType = "snapshot_restored"
	EventBackupCreated    EventType = "backup_created"
	EventBackupRestored   EventType = "backup_restored"

	EventConfigChanged EventType = "config_changed"
)

type Severity string

const (
	SeverityInfo  Severity = "info"
	SeverityWarn  Severity = "warn"
	SeverityError Severity = "error"
)
