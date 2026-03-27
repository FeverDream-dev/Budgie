package types

type ClusterStatus struct {
	NodeCount        int     `json:"node_count"`
	HealthyNodes     int     `json:"healthy_nodes"`
	WorkloadCount    int     `json:"workload_count"`
	HealthyWorkloads int     `json:"healthy_workloads"`
	ClusterID        string  `json:"cluster_id"`
	Nodes            []Node  `json:"nodes,omitempty"`
	Events           []Event `json:"events,omitempty"`
}
