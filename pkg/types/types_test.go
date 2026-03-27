package types

import "testing"

func TestNodeStatusValues(t *testing.T) {
	statuses := []NodeStatus{
		NodeStatusHealthy,
		NodeStatusSuspect,
		NodeStatusDead,
		NodeStatusDrained,
		NodeStatusCordoned,
		NodeStatusLeft,
	}
	for _, s := range statuses {
		if string(s) == "" {
			t.Errorf("NodeStatus %v is empty", s)
		}
	}
}

func TestRestartPolicyValues(t *testing.T) {
	policies := []RestartPolicy{
		RestartNever,
		RestartOnFailure,
		RestartAlways,
	}
	for _, p := range policies {
		if string(p) == "" {
			t.Errorf("RestartPolicy %v is empty", p)
		}
	}
}

func TestStorageModeValues(t *testing.T) {
	modes := []StorageMode{
		StorageEphemeral,
		StorageHostLocal,
		StorageReplicated,
	}
	for _, m := range modes {
		if string(m) == "" {
			t.Errorf("StorageMode %v is empty", m)
		}
	}
}

func TestEventTypeValues(t *testing.T) {
	events := []EventType{
		EventNodeJoined,
		EventNodeLeft,
		EventNodeSuspect,
		EventNodeDead,
		EventNodeDrained,
		EventNodeUncordoned,
		EventNodeRejoined,
		EventWorkloadDeployed,
		EventWorkloadUndeployed,
		EventWorkloadStarted,
		EventWorkloadStopped,
		EventWorkloadFailed,
		EventWorkloadRescheduled,
		EventWorkloadHealthy,
		EventWorkloadUnhealthy,
		EventSnapshotCreated,
		EventSnapshotRestored,
		EventBackupCreated,
		EventBackupRestored,
		EventConfigChanged,
	}
	for _, e := range events {
		if string(e) == "" {
			t.Errorf("EventType %v is empty", e)
		}
	}
}

func TestSeverityValues(t *testing.T) {
	severities := []Severity{SeverityInfo, SeverityWarn, SeverityError}
	for _, s := range severities {
		if string(s) == "" {
			t.Errorf("Severity %v is empty", s)
		}
	}
}
