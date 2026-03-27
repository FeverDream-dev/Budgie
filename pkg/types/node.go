package types

import "time"

type NodeID string

type Node struct {
	ID            NodeID            `json:"id"`
	Hostname      string            `json:"hostname"`
	OS            string            `json:"os"`
	Arch          string            `json:"arch"`
	Addresses     []string          `json:"addresses"`
	Version       string            `json:"version"`
	Status        NodeStatus        `json:"status"`
	Labels        map[string]string `json:"labels,omitempty"`
	Capabilities  []string          `json:"capabilities,omitempty"`
	ShareCompute  bool              `json:"share_compute"`
	ShareStorage  bool              `json:"share_storage"`
	MaxWorkloads  int               `json:"max_workloads,omitempty"`
	LastHeartbeat time.Time         `json:"last_heartbeat"`
	JoinedAt      time.Time         `json:"joined_at"`
}

type NodeStatus string

const (
	NodeStatusHealthy  NodeStatus = "healthy"
	NodeStatusSuspect  NodeStatus = "suspect"
	NodeStatusDead     NodeStatus = "dead"
	NodeStatusDrained  NodeStatus = "drained"
	NodeStatusCordoned NodeStatus = "cordoned"
	NodeStatusLeft     NodeStatus = "left"
)

type NodeResources struct {
	CPUCores        int     `json:"cpu_cores"`
	CPUUsage        float64 `json:"cpu_usage"`
	MemoryTotal     uint64  `json:"memory_total"`
	MemoryAvailable uint64  `json:"memory_available"`
	MemoryUsage     float64 `json:"memory_usage"`
	DiskTotal       uint64  `json:"disk_total"`
	DiskAvailable   uint64  `json:"disk_available"`
	DiskUsage       float64 `json:"disk_usage"`
	WorkloadCount   int     `json:"workload_count"`
}
