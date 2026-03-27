package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()

	if c == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	if c.API.Port != 1234 {
		t.Errorf("API.Port = %d, want 1234", c.API.Port)
	}

	if c.API.BindAddress != "127.0.0.1" {
		t.Errorf("API.BindAddress = %q, want 127.0.0.1", c.API.BindAddress)
	}

	if c.Node.ShareCompute {
		t.Error("Node.ShareCompute should default to false")
	}

	if c.Node.ShareStorage {
		t.Error("Node.ShareStorage should default to false")
	}

	if c.Node.MaxWorkloads != 50 {
		t.Errorf("Node.MaxWorkloads = %d, want 50", c.Node.MaxWorkloads)
	}

	if c.Node.DataDir != "/var/lib/budgie" {
		t.Errorf("Node.DataDir = %q, want /var/lib/budgie", c.Node.DataDir)
	}

	if !c.Discovery.LAN.Enabled {
		t.Error("Discovery.LAN.Enabled should default to true")
	}

	if c.Scheduler.ScoreWeights.Memory != 0.4 {
		t.Errorf("Scheduler.ScoreWeights.Memory = %f, want 0.4", c.Scheduler.ScoreWeights.Memory)
	}

	if c.Logging.Level != "info" {
		t.Errorf("Logging.Level = %q, want info", c.Logging.Level)
	}
}

func TestScoreWeightsSum(t *testing.T) {
	c := DefaultConfig()
	w := c.Scheduler.ScoreWeights
	sum := w.CPU + w.Memory + w.Disk + w.WorkloadCount + w.Preference
	if sum < 0.99 || sum > 1.01 {
		t.Errorf("ScoreWeights sum = %f, want approximately 1.0", sum)
	}
}
