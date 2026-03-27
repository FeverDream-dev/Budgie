package health

import (
	"testing"
	"time"
)

func TestCollect(t *testing.T) {
	c := NewCollector()
	m := c.Collect()

	if m.UptimeSeconds < 0 {
		t.Errorf("uptime should be >= 0, got %f", m.UptimeSeconds)
	}
	if m.GoStats.Goroutines < 1 {
		t.Errorf("goroutines should be >= 1, got %d", m.GoStats.Goroutines)
	}
	if m.GoStats.MemoryAlloc == 0 {
		t.Error("memory alloc should be > 0")
	}
}

func TestPrometheus(t *testing.T) {
	c := NewCollector()
	output := c.Prometheus()

	if len(output) == 0 {
		t.Error("prometheus output should not be empty")
	}
	if len(output) < 50 {
		t.Errorf("prometheus output too short: %d bytes", len(output))
	}
}

func TestMetricsAfterDelay(t *testing.T) {
	c := NewCollector()
	time.Sleep(10 * time.Millisecond)
	m := c.Collect()

	if m.UptimeSeconds < 0.01 {
		t.Errorf("uptime should be >= 0.01s after 10ms, got %f", m.UptimeSeconds)
	}
}
