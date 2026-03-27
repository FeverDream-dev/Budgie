package types

import "time"

type Workload struct {
	App                 string            `json:"app"`
	Image               string            `json:"image"`
	Replicas            int               `json:"replicas"`
	RestartPolicy       RestartPolicy     `json:"restart_policy"`
	FailoverPriority    FailoverPriority  `json:"failover_priority"`
	PlacementPreference string            `json:"placement_preference,omitempty"`
	AntiAffinity        bool              `json:"anti_affinity"`
	Ports               []PortMapping     `json:"ports,omitempty"`
	Env                 []string          `json:"env,omitempty"`
	StorageMode         StorageMode       `json:"storage_mode"`
	Volumes             []VolumeMount     `json:"volumes,omitempty"`
	Resources           *ResourceSpec     `json:"resources,omitempty"`
	HealthCheck         *HealthCheckSpec  `json:"healthcheck,omitempty"`
	NodeSelector        map[string]string `json:"node_selector,omitempty"`
	Labels              map[string]string `json:"labels,omitempty"`
	Annotations         map[string]string `json:"annotations,omitempty"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

type RestartPolicy string

const (
	RestartNever     RestartPolicy = "never"
	RestartOnFailure RestartPolicy = "on_failure"
	RestartAlways    RestartPolicy = "always"
)

type FailoverPriority string

const (
	FailoverLow      FailoverPriority = "low"
	FailoverNormal   FailoverPriority = "normal"
	FailoverHigh     FailoverPriority = "high"
	FailoverCritical FailoverPriority = "critical"
)

type StorageMode string

const (
	StorageEphemeral  StorageMode = "ephemeral"
	StorageHostLocal  StorageMode = "host_local"
	StorageReplicated StorageMode = "replicated"
)

type PortMapping struct {
	HostPort      int    `json:"host_port"`
	ContainerPort int    `json:"container_port"`
	HostAddr      string `json:"host_addr,omitempty"`
	Protocol      string `json:"protocol,omitempty"`
}

type VolumeMount struct {
	HostPath      string `json:"host_path"`
	ContainerPath string `json:"container_path"`
	Mode          string `json:"mode,omitempty"`
}

type ResourceSpec struct {
	Limits   *ResourceLimits   `json:"limits,omitempty"`
	Requests *ResourceRequests `json:"requests,omitempty"`
}

type ResourceLimits struct {
	CPU    string `json:"cpu,omitempty"`
	Memory string `json:"memory,omitempty"`
}

type ResourceRequests struct {
	CPU    string `json:"cpu,omitempty"`
	Memory string `json:"memory,omitempty"`
}

type HealthCheckSpec struct {
	Type        string `json:"type"`
	Path        string `json:"path,omitempty"`
	Port        int    `json:"port,omitempty"`
	Command     string `json:"command,omitempty"`
	Interval    string `json:"interval,omitempty"`
	Timeout     string `json:"timeout,omitempty"`
	Retries     int    `json:"retries,omitempty"`
	StartPeriod string `json:"start_period,omitempty"`
}

type ReplicationSpec struct {
	Factor           int    `json:"factor"`
	SnapshotInterval string `json:"snapshot_interval"`
	Retention        string `json:"retention"`
}

type BackupSpec struct {
	Enabled   bool   `json:"enabled"`
	Schedule  string `json:"schedule,omitempty"`
	Retention string `json:"retention,omitempty"`
}

type Container struct {
	ID        string        `json:"id"`
	App       string        `json:"app"`
	NodeID    NodeID        `json:"node_id"`
	Image     string        `json:"image"`
	Status    string        `json:"status"`
	Healthy   bool          `json:"healthy"`
	CreatedAt time.Time     `json:"created_at"`
	Ports     []PortMapping `json:"ports,omitempty"`
}

type WorkloadStatus struct {
	App             string            `json:"app"`
	DesiredReplicas int               `json:"desired_replicas"`
	ReadyReplicas   int               `json:"ready_replicas"`
	Containers      []ContainerStatus `json:"containers"`
	Health          string            `json:"health"`
	LastEvent       string            `json:"last_event,omitempty"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

type ContainerStatus struct {
	ContainerID string    `json:"container_id"`
	NodeID      NodeID    `json:"node_id"`
	Status      string    `json:"status"`
	Healthy     bool      `json:"healthy"`
	Restarts    int       `json:"restarts"`
	CreatedAt   time.Time `json:"created_at"`
}
