package health

import (
	"fmt"
	"runtime"
	"time"
)

type Collector struct {
	startTime time.Time
}

func NewCollector() *Collector {
	return &Collector{startTime: time.Now()}
}

type Metrics struct {
	UptimeSeconds float64                `json:"uptime_seconds"`
	GoStats       GoRuntimeStats         `json:"go_runtime"`
	NodeMetrics   map[string]interface{} `json:"node,omitempty"`
}

type GoRuntimeStats struct {
	Goroutines   int     `json:"goroutines"`
	MemoryAlloc  uint64  `json:"memory_alloc_bytes"`
	MemorySys    uint64  `json:"memory_sys_bytes"`
	GCPauseTotal float64 `json:"gc_pause_seconds"`
}

func (c *Collector) Collect() Metrics {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	uptime := time.Since(c.startTime).Seconds()

	return Metrics{
		UptimeSeconds: uptime,
		GoStats: GoRuntimeStats{
			Goroutines:  runtime.NumGoroutine(),
			MemoryAlloc: memStats.Alloc,
			MemorySys:   memStats.Sys,
		},
	}
}

func (c *Collector) Prometheus() string {
	m := c.Collect()
	return fmt.Sprintf(`# HELP budgie_uptime_seconds Time since Budgie started
# TYPE budgie_uptime_seconds gauge
budgie_uptime_seconds %f

# HELP budgie_go_goroutines Number of goroutines
# TYPE budgie_go_goroutines gauge
budgie_go_goroutines %d

# HELP budgie_go_memory_alloc_bytes Bytes of allocated memory
# TYPE budgie_go_memory_alloc_bytes gauge
budgie_go_memory_alloc_bytes %d

# HELP budgie_go_memory_sys_bytes Bytes of memory obtained from system
# TYPE budgie_go_memory_sys_bytes gauge
budgie_go_memory_sys_bytes %d
`, m.UptimeSeconds, m.GoStats.Goroutines, m.GoStats.MemoryAlloc, m.GoStats.MemorySys)
}
