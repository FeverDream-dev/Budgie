package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Node      NodeConfig      `yaml:"node"`
	API       APIConfig       `yaml:"api"`
	Discovery DiscoveryConfig `yaml:"discovery"`
	Cluster   ClusterConfig   `yaml:"cluster"`
	Scheduler SchedulerConfig `yaml:"scheduler"`
	Health    HealthConfig    `yaml:"health"`
	Logging   LoggingConfig   `yaml:"logging"`
}

type NodeConfig struct {
	Hostname     string            `yaml:"hostname"`
	DataDir      string            `yaml:"data_dir"`
	ShareCompute bool              `yaml:"share_compute"`
	ShareStorage bool              `yaml:"share_storage"`
	MaxWorkloads int               `yaml:"max_workloads"`
	Labels       map[string]string `yaml:"labels"`
}

type APIConfig struct {
	BindAddress string `yaml:"bind_address"`
	Port        int    `yaml:"port"`
	AuthToken   string `yaml:"auth_token"`
}

type DiscoveryConfig struct {
	LAN   LANDiscoveryConfig `yaml:"lan"`
	Peers []string           `yaml:"peers"`
}

type LANDiscoveryConfig struct {
	Enabled       bool          `yaml:"enabled"`
	MulticastAddr string        `yaml:"multicast_addr"`
	Port          int           `yaml:"port"`
	Interval      time.Duration `yaml:"interval"`
}

type ClusterConfig struct {
	ID                string        `yaml:"id"`
	HeartbeatInterval time.Duration `yaml:"heartbeat_interval"`
	DeadThreshold     time.Duration `yaml:"dead_threshold"`
	GossipInterval    time.Duration `yaml:"gossip_interval"`
}

type SchedulerConfig struct {
	ScoreWeights ScoreWeights `yaml:"score_weights"`
}

type ScoreWeights struct {
	CPU           float64 `yaml:"cpu"`
	Memory        float64 `yaml:"memory"`
	Disk          float64 `yaml:"disk"`
	WorkloadCount float64 `yaml:"workload_count"`
	Preference    float64 `yaml:"preference"`
}

type HealthConfig struct {
	CheckInterval time.Duration `yaml:"check_interval"`
	Timeout       time.Duration `yaml:"timeout"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

func DefaultConfig() *Config {
	return &Config{
		Node: NodeConfig{
			DataDir:      "/var/lib/budgie",
			ShareCompute: false,
			ShareStorage: false,
			MaxWorkloads: 50,
			Labels:       make(map[string]string),
		},
		API: APIConfig{
			BindAddress: "127.0.0.1",
			Port:        1234,
		},
		Discovery: DiscoveryConfig{
			LAN: LANDiscoveryConfig{
				Enabled:       true,
				MulticastAddr: "239.192.0.1",
				Port:          19520,
				Interval:      5 * time.Second,
			},
		},
		Cluster: ClusterConfig{
			HeartbeatInterval: 5 * time.Second,
			DeadThreshold:     30 * time.Second,
			GossipInterval:    1 * time.Second,
		},
		Scheduler: SchedulerConfig{
			ScoreWeights: ScoreWeights{
				CPU:           0.3,
				Memory:        0.4,
				Disk:          0.1,
				WorkloadCount: 0.1,
				Preference:    0.1,
			},
		},
		Health: HealthConfig{
			CheckInterval: 10 * time.Second,
			Timeout:       5 * time.Second,
		},
		Logging: LoggingConfig{
			Level: "info",
		},
	}
}

func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}
	return cfg, nil
}
