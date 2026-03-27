package state

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/feverdream-dev/budgie/pkg/types"
)

func tempDB(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	store, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestNewStore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	store, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error("database file should exist")
	}
}

func TestPutGetNode(t *testing.T) {
	s := tempDB(t)
	node := types.Node{
		ID:       "node-1",
		Hostname: "test-host",
		OS:       "linux",
		Arch:     "amd64",
		Status:   types.NodeStatusHealthy,
		JoinedAt: time.Now(),
	}
	if err := s.PutNode(node); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetNode("node-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Hostname != "test-host" {
		t.Errorf("got hostname %q, want %q", got.Hostname, "test-host")
	}
}

func TestListNodes(t *testing.T) {
	s := tempDB(t)
	for i := 0; i < 3; i++ {
		node := types.Node{
			ID:       types.NodeID(fmt.Sprintf("node-%d", i)),
			Hostname: fmt.Sprintf("host-%d", i),
		}
		if err := s.PutNode(node); err != nil {
			t.Fatal(err)
		}
	}
	nodes, err := s.ListNodes()
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 3 {
		t.Errorf("got %d nodes, want 3", len(nodes))
	}
}

func TestDeleteNode(t *testing.T) {
	s := tempDB(t)
	node := types.Node{ID: "node-1"}
	s.PutNode(node)
	s.DeleteNode("node-1")
	_, err := s.GetNode("node-1")
	if err == nil {
		t.Error("expected error after deletion")
	}
}

func TestPutGetWorkload(t *testing.T) {
	s := tempDB(t)
	wl := types.Workload{
		App:      "my-app",
		Image:    "nginx:latest",
		Replicas: 2,
	}
	if err := s.PutWorkload(wl); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetWorkload("my-app")
	if err != nil {
		t.Fatal(err)
	}
	if got.Image != "nginx:latest" {
		t.Errorf("got image %q, want %q", got.Image, "nginx:latest")
	}
}

func TestDeleteWorkload(t *testing.T) {
	s := tempDB(t)
	wl := types.Workload{App: "my-app"}
	s.PutWorkload(wl)
	s.DeleteWorkload("my-app")
	_, err := s.GetWorkload("my-app")
	if err == nil {
		t.Error("expected error after deletion")
	}
}

func TestAppendListEvents(t *testing.T) {
	s := tempDB(t)
	for i := 0; i < 5; i++ {
		event := types.Event{
			ID:        types.EventID(fmt.Sprintf("evt-%d", i)),
			Type:      types.EventNodeJoined,
			Severity:  types.SeverityInfo,
			Message:   "test event",
			Timestamp: time.Now(),
		}
		if err := s.AppendEvent(event); err != nil {
			t.Fatal(err)
		}
	}
	events, err := s.ListEvents(3)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Errorf("got %d events, want 3", len(events))
	}
	if events[0].ID != "evt-4" {
		t.Errorf("expected most recent event first, got %q", events[0].ID)
	}
}

func TestPutGetPlacement(t *testing.T) {
	s := tempDB(t)
	p := Placement{
		WorkloadApp: "my-app",
		NodeID:      "node-1",
		Replica:     0,
		Version:     1,
		Timestamp:   time.Now(),
	}
	if err := s.PutPlacement("my-app:0", p); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetPlacement("my-app:0")
	if err != nil {
		t.Fatal(err)
	}
	if got.NodeID != "node-1" {
		t.Errorf("got node %q, want %q", got.NodeID, "node-1")
	}
}
