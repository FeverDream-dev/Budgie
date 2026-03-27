package health

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
	"log/slog"
)

type mockRuntime struct {
	containers map[string]*ContainerHealth
}

func (m *mockRuntime) InspectContainer(_ context.Context, id string) (*ContainerHealth, error) {
	if h, ok := m.containers[id]; ok {
		return h, nil
	}
	return nil, fmt.Errorf("container %s not found", id)
}

func testMonitor(t *testing.T) (*Monitor, *mockRuntime) {
	t.Helper()
	dir := t.TempDir()
	store, err := state.NewStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	runtime := &mockRuntime{containers: make(map[string]*ContainerHealth)}
	mon := NewMonitor(store, "test-node", runtime, logger)
	return mon, runtime
}

func TestCheckWorkloads(t *testing.T) {
	mon, rt := testMonitor(t)
	rt.containers["budgie-my-app-0"] = &ContainerHealth{
		ID:      "budgie-my-app-0",
		Status:  "running",
		Healthy: true,
	}

	mon.store.PutWorkload(types.Workload{
		App:      "my-app",
		Image:    "nginx",
		Replicas: 1,
	})
	mon.store.PutPlacement("my-app:0", state.Placement{
		WorkloadApp: "my-app",
		NodeID:      "test-node",
		Replica:     0,
		Version:     1,
		Timestamp:   time.Now(),
	})

	mon.checkWorkloads(context.Background())
	events, _ := mon.store.ListEvents(10)
	hasUnhealthy := false
	for _, e := range events {
		if e.Type == types.EventWorkloadUnhealthy {
			hasUnhealthy = true
		}
	}
	if hasUnhealthy {
		t.Error("should not have unhealthy event for healthy container")
	}
}

func TestCheckWorkloadsUnhealthy(t *testing.T) {
	mon, rt := testMonitor(t)
	rt.containers["budgie-my-app-0"] = &ContainerHealth{
		ID:      "budgie-my-app-0",
		Status:  "exited",
		Healthy: false,
	}

	mon.store.PutWorkload(types.Workload{App: "my-app", Image: "nginx"})
	mon.store.PutPlacement("my-app:0", state.Placement{
		WorkloadApp: "my-app",
		NodeID:      "test-node",
		Replica:     0,
		Version:     1,
		Timestamp:   time.Now(),
	})

	mon.checkWorkloads(context.Background())
	events, _ := mon.store.ListEvents(10)
	found := false
	for _, e := range events {
		if e.Type == types.EventWorkloadUnhealthy {
			found = true
		}
	}
	if !found {
		t.Error("should have unhealthy event for exited container")
	}
}

func TestCheckWorkloadsMissing(t *testing.T) {
	mon, _ := testMonitor(t)

	mon.store.PutWorkload(types.Workload{App: "my-app", Image: "nginx"})
	mon.store.PutPlacement("my-app:0", state.Placement{
		WorkloadApp: "my-app",
		NodeID:      "test-node",
		Replica:     0,
		Version:     1,
		Timestamp:   time.Now(),
	})

	mon.checkWorkloads(context.Background())
	events, _ := mon.store.ListEvents(10)
	found := false
	for _, e := range events {
		if e.Type == types.EventWorkloadUnhealthy {
			found = true
		}
	}
	if !found {
		t.Error("should have unhealthy event for missing container")
	}
}

func TestPlacementsForWorkload(t *testing.T) {
	mon, _ := testMonitor(t)
	placements := map[string]state.Placement{
		"my-app:0": {WorkloadApp: "my-app", NodeID: "test-node", Replica: 0},
		"my-app:1": {WorkloadApp: "my-app", NodeID: "other-node", Replica: 1},
		"other:0":  {WorkloadApp: "other", NodeID: "test-node", Replica: 0},
	}

	result := mon.placementsForWorkload(placements, "my-app", "test-node")
	if len(result) != 1 {
		t.Errorf("got %d placements, want 1", len(result))
	}
}

func TestContainerIDFromPlacement(t *testing.T) {
	mon, _ := testMonitor(t)
	p := state.Placement{WorkloadApp: "my-app", Replica: 2}
	id := mon.containerIDFromPlacement("my-app", p)
	if id != "budgie-my-app-2" {
		t.Errorf("got %q", id)
	}
}
