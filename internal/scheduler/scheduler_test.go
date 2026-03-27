package scheduler

import (
	"testing"

	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
)

func testScheduler(t *testing.T) *Scheduler {
	t.Helper()
	dir := t.TempDir()
	store, err := state.NewStore(dir + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return New(config.DefaultConfig(), store)
}

func healthyNode(id string, shareCompute bool) types.Node {
	return types.Node{
		ID:           types.NodeID(id),
		Hostname:     id,
		Status:       types.NodeStatusHealthy,
		ShareCompute: shareCompute,
		MaxWorkloads: 50,
	}
}

func TestScheduleSingleReplica(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{
		App:      "test-app",
		Image:    "nginx",
		Replicas: 1,
	}
	nodes := []types.Node{healthyNode("node-1", true)}

	decisions, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 1 {
		t.Fatalf("got %d decisions, want 1", len(decisions))
	}
	if decisions[0].NodeID != "node-1" {
		t.Errorf("got node %q", decisions[0].NodeID)
	}
}

func TestScheduleMultipleReplicas(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{
		App:          "test-app",
		Image:        "nginx",
		Replicas:     3,
		AntiAffinity: true,
	}
	nodes := []types.Node{
		healthyNode("node-1", true),
		healthyNode("node-2", true),
		healthyNode("node-3", true),
	}

	decisions, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 3 {
		t.Fatalf("got %d decisions, want 3", len(decisions))
	}
}

func TestScheduleNoNodes(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{App: "test", Image: "nginx", Replicas: 1}
	_, err := s.Schedule(wl, []types.Node{}, map[string]state.Placement{})
	if err == nil {
		t.Error("expected error for no nodes")
	}
}

func TestScheduleNoEligibleNodes(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{App: "test", Image: "nginx", Replicas: 1}
	nodes := []types.Node{healthyNode("node-1", false)}
	_, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err == nil {
		t.Error("expected error when no nodes share compute")
	}
}

func TestScheduleNodeSelector(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{
		App:          "test",
		Image:        "nginx",
		Replicas:     1,
		NodeSelector: map[string]string{"role": "worker"},
	}
	nodes := []types.Node{
		healthyNode("node-1", true),
		{ID: "node-2", Status: types.NodeStatusHealthy, ShareCompute: true, Labels: map[string]string{"role": "worker"}},
	}

	decisions, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 1 || decisions[0].NodeID != "node-2" {
		t.Errorf("expected placement on node-2, got %+v", decisions)
	}
}

func TestSchedulePlacementPreference(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{
		App:                 "test",
		Image:               "nginx",
		Replicas:            1,
		PlacementPreference: "preferred-node",
	}
	nodes := []types.Node{
		healthyNode("other-node", true),
		healthyNode("preferred-node", true),
	}

	decisions, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err != nil {
		t.Fatal(err)
	}
	if decisions[0].NodeID != "preferred-node" {
		t.Errorf("expected preferred-node, got %q", decisions[0].NodeID)
	}
}

func TestRescheduleForNode(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{App: "test", Image: "nginx"}
	nodes := []types.Node{
		healthyNode("dead-node", true),
		healthyNode("alive-node", true),
	}
	existing := map[string]state.Placement{
		"test:0": {WorkloadApp: "test", NodeID: "dead-node", Replica: 0, Version: 1},
	}

	decisions, err := s.RescheduleForNode("dead-node", []types.Workload{wl}, nodes, existing)
	if err != nil {
		t.Fatal(err)
	}
	if len(decisions) != 1 {
		t.Fatalf("got %d decisions, want 1", len(decisions))
	}
	if decisions[0].NodeID != "alive-node" {
		t.Errorf("expected alive-node, got %q", decisions[0].NodeID)
	}
}

func TestMaxWorkloads(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{App: "test", Image: "nginx", Replicas: 2}
	node := healthyNode("small-node", true)
	node.MaxWorkloads = 1
	nodes := []types.Node{node, healthyNode("another-node", true)}

	decisions, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(decisions) != 2 {
		t.Fatalf("got %d decisions, want 2", len(decisions))
	}
}

func TestFilterUnhealthyNodes(t *testing.T) {
	s := testScheduler(t)
	wl := types.Workload{App: "test", Image: "nginx", Replicas: 1}
	nodes := []types.Node{
		{ID: "sick", Status: types.NodeStatusDead, ShareCompute: true},
		{ID: "cordoned", Status: types.NodeStatusCordoned, ShareCompute: true},
	}

	_, err := s.Schedule(wl, nodes, map[string]state.Placement{})
	if err == nil {
		t.Error("expected error when all nodes are unhealthy")
	}
}
