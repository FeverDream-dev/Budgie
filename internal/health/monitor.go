package health

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
)

type Monitor struct {
	store         *state.Store
	nodeID        types.NodeID
	runtime       RuntimeAdapter
	logger        *slog.Logger
	checkInterval time.Duration
}

type RuntimeAdapter interface {
	InspectContainer(ctx context.Context, id string) (*ContainerHealth, error)
}

type ContainerHealth struct {
	ID      string
	Status  string
	Healthy bool
}

func NewMonitor(store *state.Store, nodeID types.NodeID, runtime RuntimeAdapter, logger *slog.Logger) *Monitor {
	return &Monitor{
		store:         store,
		nodeID:        nodeID,
		runtime:       runtime,
		logger:        logger,
		checkInterval: 10 * time.Second,
	}
}

func (m *Monitor) SetInterval(d time.Duration) {
	m.checkInterval = d
}

func (m *Monitor) Run(ctx context.Context) error {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			m.checkWorkloads(ctx)
		}
	}
}

func (m *Monitor) checkWorkloads(ctx context.Context) {
	workloads, err := m.store.ListWorkloads()
	if err != nil {
		m.logger.Debug("failed to list workloads for health check", "error", err)
		return
	}

	placements, err := m.store.ListPlacements()
	if err != nil {
		m.logger.Debug("failed to list placements for health check", "error", err)
		return
	}

	for _, wl := range workloads {
		nodePlacements := m.placementsForWorkload(placements, wl.App, m.nodeID)
		if len(nodePlacements) == 0 {
			continue
		}

		for _, p := range nodePlacements {
			containerID := m.containerIDFromPlacement(wl.App, p)
			if containerID == "" {
				continue
			}

			health, err := m.runtime.InspectContainer(ctx, containerID)
			if err != nil {
				m.logger.Warn("health check failed",
					"app", wl.App,
					"container", containerID,
					"error", err,
				)
				m.emitUnhealthyEvent(wl.App, containerID, err.Error())
				continue
			}

			if !health.Healthy && health.Status != "running" {
				m.logger.Warn("workload unhealthy",
					"app", wl.App,
					"container", containerID,
					"status", health.Status,
				)
				m.emitUnhealthyEvent(wl.App, containerID, fmt.Sprintf("status: %s", health.Status))
			}
		}
	}
}

func (m *Monitor) placementsForWorkload(placements map[string]state.Placement, app string, nodeID types.NodeID) []state.Placement {
	var result []state.Placement
	for _, p := range placements {
		if p.WorkloadApp == app && p.NodeID == nodeID {
			result = append(result, p)
		}
	}
	return result
}

func (m *Monitor) containerIDFromPlacement(app string, p state.Placement) string {
	return fmt.Sprintf("budgie-%s-%d", app, p.Replica)
}

func (m *Monitor) emitUnhealthyEvent(app, containerID, reason string) {
	event := types.Event{
		ID:        types.EventID(fmt.Sprintf("unhealthy-%s-%d", app, time.Now().UnixNano())),
		Type:      types.EventWorkloadUnhealthy,
		Severity:  types.SeverityWarn,
		Source:    string(m.nodeID),
		Message:   fmt.Sprintf("workload %s container %s unhealthy: %s", app, containerID, reason),
		Timestamp: time.Now(),
	}
	m.store.AppendEvent(event)
}
