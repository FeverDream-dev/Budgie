package discovery

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/feverdream-dev/budgie/pkg/types"
)

func TestPeerInfoJSON(t *testing.T) {
	p := PeerInfo{
		NodeID:       "test-node-123",
		Version:      "0.1.0",
		Capabilities: []string{"compute", "storage"},
		Addresses:    []string{"192.168.1.10"},
		Timestamp:    time.Now().UnixMilli(),
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}

	var decoded PeerInfo
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.NodeID != "test-node-123" {
		t.Errorf("got node_id %q", decoded.NodeID)
	}
	if decoded.Version != "0.1.0" {
		t.Errorf("got version %q", decoded.Version)
	}
	if len(decoded.Addresses) != 1 {
		t.Errorf("got %d addresses", len(decoded.Addresses))
	}
}

func TestStaticDiscovery(t *testing.T) {
	sd := NewStaticDiscovery([]string{"192.168.1.10:7946", "192.168.1.11:7946"})
	peers, err := sd.Discover(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(peers) != 2 {
		t.Errorf("got %d peers, want 2", len(peers))
	}
}

func TestPeerToNode(t *testing.T) {
	p := PeerInfo{
		NodeID:    "node-abc",
		Version:   "0.1.0",
		Addresses: []string{"10.0.0.1"},
	}
	node := PeerToNode(p)
	if string(node.ID) != "node-abc" {
		t.Errorf("got ID %q", node.ID)
	}
	if node.Status != types.NodeStatusHealthy {
		t.Errorf("got status %q", node.Status)
	}
}
