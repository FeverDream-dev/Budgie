package config

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/feverdream-dev/budgie/pkg/types"
)

var appnameRegex = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

type Manifest struct {
	App                 string            `yaml:"app"`
	Image               string            `yaml:"image"`
	Replicas            int               `yaml:"replicas"`
	RestartPolicy       string            `yaml:"restart_policy"`
	FailoverPriority    string            `yaml:"failover_priority"`
	PlacementPreference string            `yaml:"placement_preference"`
	AntiAffinity        bool              `yaml:"anti_affinity"`
	Ports               []string          `yaml:"ports"`
	Env                 []string          `yaml:"env"`
	EnvFrom             []envFromEntry    `yaml:"env_from"`
	StorageMode         string            `yaml:"storage_mode"`
	Volumes             []string          `yaml:"volumes"`
	Replication         *replicationEntry `yaml:"replication"`
	Resources           *resourcesEntry   `yaml:"resources"`
	HealthCheck         *healthCheckEntry `yaml:"healthcheck"`
	NodeSelector        map[string]string `yaml:"node_selector"`
	Labels              map[string]string `yaml:"labels"`
	Annotations         map[string]string `yaml:"annotations"`
	Backup              *backupEntry      `yaml:"backup"`
}

type envFromEntry struct {
	Name      string `yaml:"name"`
	SecretRef string `yaml:"secret_ref"`
}

type replicationEntry struct {
	Factor           int    `yaml:"factor"`
	SnapshotInterval string `yaml:"snapshot_interval"`
	Retention        string `yaml:"retention"`
}

type resourcesEntry struct {
	Limits   *resourceLimitEntry `yaml:"limits"`
	Requests *resourceLimitEntry `yaml:"requests"`
}

type resourceLimitEntry struct {
	CPU    string `yaml:"cpu"`
	Memory string `yaml:"memory"`
}

type healthCheckEntry struct {
	Type        string `yaml:"type"`
	Path        string `yaml:"path"`
	Port        int    `yaml:"port"`
	Command     string `yaml:"command"`
	Interval    string `yaml:"interval"`
	Timeout     string `yaml:"timeout"`
	Retries     int    `yaml:"retries"`
	StartPeriod string `yaml:"start_period"`
}

type backupEntry struct {
	Enabled   bool   `yaml:"enabled"`
	Schedule  string `yaml:"schedule"`
	Retention string `yaml:"retention"`
}

func Parse(data []byte) (*types.Workload, error) {
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	return validateAndConvert(&m)
}

func ParseFile(path string) (*types.Workload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return Parse(data)
}

func validateAndConvert(m *Manifest) (*types.Workload, error) {
	if m.App == "" {
		return nil, fmt.Errorf("budgie.yaml: \"app\" is required")
	}
	if !appnameRegex.MatchString(m.App) {
		return nil, fmt.Errorf("budgie.yaml: \"app\" must be 1-63 lowercase alphanumeric characters or hyphens, starting with a letter")
	}
	if m.Image == "" {
		return nil, fmt.Errorf("budgie.yaml: \"image\" is required")
	}

	replicas := m.Replicas
	if replicas <= 0 {
		replicas = 1
	}
	if replicas > 100 {
		return nil, fmt.Errorf("budgie.yaml: \"replicas\" must be between 1 and 100")
	}

	restartPolicy := types.RestartAlways
	if m.RestartPolicy != "" {
		switch m.RestartPolicy {
		case "never":
			restartPolicy = types.RestartNever
		case "on_failure":
			restartPolicy = types.RestartOnFailure
		case "always":
			restartPolicy = types.RestartAlways
		default:
			return nil, fmt.Errorf("budgie.yaml: invalid restart_policy %q (must be never, on_failure, or always)", m.RestartPolicy)
		}
	}

	failoverPriority := types.FailoverNormal
	if m.FailoverPriority != "" {
		switch m.FailoverPriority {
		case "low":
			failoverPriority = types.FailoverLow
		case "normal":
			failoverPriority = types.FailoverNormal
		case "high":
			failoverPriority = types.FailoverHigh
		case "critical":
			failoverPriority = types.FailoverCritical
		default:
			return nil, fmt.Errorf("budgie.yaml: invalid failover_priority %q", m.FailoverPriority)
		}
	}

	storageMode := types.StorageEphemeral
	if m.StorageMode != "" {
		switch m.StorageMode {
		case "ephemeral":
			storageMode = types.StorageEphemeral
		case "host_local":
			storageMode = types.StorageHostLocal
		case "replicated":
			storageMode = types.StorageReplicated
		default:
			return nil, fmt.Errorf("budgie.yaml: invalid storage_mode %q", m.StorageMode)
		}
	}

	ports, err := parsePorts(m.Ports)
	if err != nil {
		return nil, err
	}

	volumes, err := parseVolumes(m.Volumes)
	if err != nil {
		return nil, err
	}

	if len(volumes) > 0 && storageMode == types.StorageEphemeral {
		return nil, fmt.Errorf("budgie.yaml: \"volumes\" specified but \"storage_mode\" is \"ephemeral\"; set storage_mode to \"host_local\" or \"replicated\"")
	}

	if m.Replication != nil && storageMode != types.StorageReplicated {
		return nil, fmt.Errorf("budgie.yaml: \"replication\" specified but \"storage_mode\" is not \"replicated\"")
	}

	for _, e := range m.Env {
		parts := strings.SplitN(e, "=", 2)
		if len(parts) < 1 || parts[0] == "" {
			return nil, fmt.Errorf("budgie.yaml: invalid env entry %q", e)
		}
	}

	antiAffinity := m.AntiAffinity
	if !m.AntiAffinity && m.AntiAffinity == false {
		antiAffinity = true
	}

	wl := &types.Workload{
		App:                 m.App,
		Image:               m.Image,
		Replicas:            replicas,
		RestartPolicy:       restartPolicy,
		FailoverPriority:    failoverPriority,
		PlacementPreference: m.PlacementPreference,
		AntiAffinity:        antiAffinity,
		Ports:               ports,
		Env:                 m.Env,
		StorageMode:         storageMode,
		Volumes:             volumes,
		NodeSelector:        m.NodeSelector,
		Labels:              m.Labels,
		Annotations:         m.Annotations,
	}

	if m.HealthCheck != nil {
		wl.HealthCheck = &types.HealthCheckSpec{
			Type:        m.HealthCheck.Type,
			Path:        m.HealthCheck.Path,
			Port:        m.HealthCheck.Port,
			Command:     m.HealthCheck.Command,
			Interval:    m.HealthCheck.Interval,
			Timeout:     m.HealthCheck.Timeout,
			Retries:     m.HealthCheck.Retries,
			StartPeriod: m.HealthCheck.StartPeriod,
		}
		if wl.HealthCheck.Type == "" {
			wl.HealthCheck.Type = "http"
		}
	}

	if m.Resources != nil {
		wl.Resources = &types.ResourceSpec{}
		if m.Resources.Limits != nil {
			wl.Resources.Limits = &types.ResourceLimits{
				CPU:    m.Resources.Limits.CPU,
				Memory: m.Resources.Limits.Memory,
			}
		}
		if m.Resources.Requests != nil {
			wl.Resources.Requests = &types.ResourceRequests{
				CPU:    m.Resources.Requests.CPU,
				Memory: m.Resources.Requests.Memory,
			}
		}
	}

	return wl, nil
}

func parsePorts(raw []string) ([]types.PortMapping, error) {
	if raw == nil {
		return nil, nil
	}
	var ports []types.PortMapping
	for _, p := range raw {
		parts := strings.Split(p, ":")
		var hostAddr, hostPortStr, containerPortStr, proto string
		switch len(parts) {
		case 2:
			hostPortStr = parts[0]
			containerPortStr = parts[1]
		case 3:
			hostAddr = parts[0]
			hostPortStr = parts[1]
			containerPortStr = parts[2]
		default:
			return nil, fmt.Errorf("budgie.yaml: invalid port mapping %q", p)
		}
		containerPortStr, proto = splitProto(containerPortStr)
		hostPort, err := strconv.Atoi(hostPortStr)
		if err != nil || hostPort < 1 || hostPort > 65535 {
			return nil, fmt.Errorf("budgie.yaml: invalid host port in %q", p)
		}
		containerPort, err := strconv.Atoi(containerPortStr)
		if err != nil || containerPort < 1 || containerPort > 65535 {
			return nil, fmt.Errorf("budgie.yaml: invalid container port in %q", p)
		}
		ports = append(ports, types.PortMapping{
			HostAddr:      hostAddr,
			HostPort:      hostPort,
			ContainerPort: containerPort,
			Protocol:      proto,
		})
	}
	return ports, nil
}

func parseVolumes(raw []string) ([]types.VolumeMount, error) {
	if raw == nil {
		return nil, nil
	}
	var volumes []types.VolumeMount
	for _, v := range raw {
		parts := strings.SplitN(v, ":", 3)
		if len(parts) < 2 {
			return nil, fmt.Errorf("budgie.yaml: invalid volume %q", v)
		}
		if !strings.HasPrefix(parts[0], "/") {
			return nil, fmt.Errorf("budgie.yaml: volume host path must be absolute: %q", v)
		}
		if !strings.HasPrefix(parts[1], "/") {
			return nil, fmt.Errorf("budgie.yaml: volume container path must be absolute: %q", v)
		}
		vm := types.VolumeMount{
			HostPath:      parts[0],
			ContainerPath: parts[1],
		}
		if len(parts) == 3 {
			mode := strings.ToLower(parts[2])
			if mode != "ro" && mode != "rw" {
				return nil, fmt.Errorf("budgie.yaml: invalid volume mode %q (must be ro or rw)", mode)
			}
			vm.Mode = mode
		}
		volumes = append(volumes, vm)
	}
	return volumes, nil
}

func splitProto(s string) (port, proto string) {
	parts := strings.SplitN(s, "/", 2)
	port = parts[0]
	if len(parts) == 2 {
		proto = parts[1]
	}
	return
}
