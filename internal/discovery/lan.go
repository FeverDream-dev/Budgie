package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/pkg/types"
)

type PeerInfo struct {
	NodeID       string   `json:"node_id"`
	Version      string   `json:"version"`
	Capabilities []string `json:"capabilities"`
	Addresses    []string `json:"addresses"`
	Timestamp    int64    `json:"timestamp"`
}

type Discovery struct {
	config  *config.Config
	nodeID  string
	version string
	peers   map[string]PeerInfo
	mu      sync.RWMutex
	conn    *net.UDPConn
	handler func(PeerInfo)
	logger  interface{ Printf(string, ...interface{}) }
}

func NewLANDiscovery(cfg *config.Config, nodeID, version string) *Discovery {
	return &Discovery{
		config:  cfg,
		nodeID:  nodeID,
		version: version,
		peers:   make(map[string]PeerInfo),
	}
}

func (d *Discovery) OnPeerDiscovered(handler func(PeerInfo)) {
	d.handler = handler
}

func (d *Discovery) Start(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", d.config.Discovery.LAN.MulticastAddr, d.config.Discovery.LAN.Port)
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return fmt.Errorf("resolve multicast address: %w", err)
	}

	conn, err := net.ListenMulticastUDP("udp", nil, udpAddr)
	if err != nil {
		return fmt.Errorf("listen multicast: %w", err)
	}
	conn.SetReadBuffer(1024 * 64)
	d.conn = conn

	go d.readLoop(ctx)
	go d.broadcastLoop(ctx)

	return nil
}

func (d *Discovery) Stop() {
	if d.conn != nil {
		d.conn.Close()
	}
}

func (d *Discovery) Peers() []PeerInfo {
	d.mu.RLock()
	defer d.mu.RUnlock()
	result := make([]PeerInfo, 0, len(d.peers))
	for _, p := range d.peers {
		result = append(result, p)
	}
	return result
}

func (d *Discovery) readLoop(ctx context.Context) {
	buf := make([]byte, 4096)
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		d.conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		n, _, err := d.conn.ReadFromUDP(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			continue
		}
		if n == 0 {
			continue
		}

		var peer PeerInfo
		if err := json.Unmarshal(buf[:n], &peer); err != nil {
			continue
		}

		if peer.NodeID == d.nodeID {
			continue
		}

		peerAge := time.Since(time.UnixMilli(peer.Timestamp))
		if peerAge > 30*time.Second {
			continue
		}

		d.mu.Lock()
		d.peers[peer.NodeID] = peer
		d.mu.Unlock()

		if d.handler != nil {
			go d.handler(peer)
		}
	}
}

func (d *Discovery) broadcastLoop(ctx context.Context) {
	ticker := time.NewTicker(d.config.Discovery.LAN.Interval)
	defer ticker.Stop()

	message := PeerInfo{
		NodeID:    d.nodeID,
		Version:   d.version,
		Timestamp: time.Now().UnixMilli(),
	}

	data, _ := json.Marshal(message)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			message.Timestamp = time.Now().UnixMilli()
			data, _ = json.Marshal(message)

			addr := fmt.Sprintf("%s:%d", d.config.Discovery.LAN.MulticastAddr, d.config.Discovery.LAN.Port)
			udpAddr, err := net.ResolveUDPAddr("udp", addr)
			if err != nil {
				continue
			}

			conn, err := net.DialUDP("udp", nil, udpAddr)
			if err != nil {
				continue
			}
			conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
			conn.Write(data)
			conn.Close()
		}
	}
}

type StaticDiscovery struct {
	peers []string
}

func NewStaticDiscovery(peers []string) *StaticDiscovery {
	return &StaticDiscovery{peers: peers}
}

func (s *StaticDiscovery) Discover(_ context.Context) ([]PeerInfo, error) {
	result := make([]PeerInfo, 0, len(s.peers))
	for _, addr := range s.peers {
		result = append(result, PeerInfo{
			Addresses: []string{addr},
			Timestamp: time.Now().UnixMilli(),
		})
	}
	return result, nil
}

func (s *StaticDiscovery) Advertise(_ context.Context, _ PeerInfo) error {
	return nil
}

func PeerToNode(p PeerInfo) *types.Node {
	return &types.Node{
		ID:        types.NodeID(p.NodeID),
		Version:   p.Version,
		Addresses: p.Addresses,
		Status:    types.NodeStatusHealthy,
	}
}
