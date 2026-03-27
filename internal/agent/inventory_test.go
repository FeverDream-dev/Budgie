package agent

import (
	"testing"
)

func TestCollect(t *testing.T) {
	info, err := Collect()
	if err != nil {
		t.Fatal(err)
	}
	if info.Hostname == "" {
		t.Error("Hostname should not be empty")
	}
	if info.OS == "" {
		t.Error("OS should not be empty")
	}
	if info.Arch == "" {
		t.Error("Arch should not be empty")
	}
	if info.CPUCores <= 0 {
		t.Errorf("CPUCores should be > 0, got %d", info.CPUCores)
	}
	if info.MemoryTotal == 0 {
		t.Error("MemoryTotal should not be 0")
	}
}

func TestCollectResources(t *testing.T) {
	res, err := CollectResources()
	if err != nil {
		t.Fatal(err)
	}
	if res.CPUCores <= 0 {
		t.Errorf("CPUCores should be > 0, got %d", res.CPUCores)
	}
	if res.MemoryTotal == 0 {
		t.Error("MemoryTotal should not be 0")
	}
	if res.MemoryAvailable == 0 {
		t.Error("MemoryAvailable should not be 0")
	}
	if res.DiskTotal == 0 {
		t.Error("DiskTotal should not be 0")
	}
	if res.DiskAvailable == 0 {
		t.Error("DiskAvailable should not be 0")
	}
}
