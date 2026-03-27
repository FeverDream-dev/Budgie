package scheduler

import (
	"fmt"
	"sort"
	"sync"

	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
)

type Scheduler struct {
	config *config.Config
	store  *state.Store
	mu     sync.Mutex
}

func New(cfg *config.Config, store *state.Store) *Scheduler {
	return &Scheduler{
		config: cfg,
		store:  store,
	}
}

type PlacementDecision struct {
	WorkloadApp string
	NodeID      types.NodeID
	Replica     int
	Score       float64
}

type NodeScore struct {
	NodeID types.NodeID
	Score  float64
}

func (s *Scheduler) Schedule(wl types.Workload, nodes []types.Node, existingPlacements map[string]state.Placement) ([]PlacementDecision, error) {
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no available nodes")
	}

	candidates := s.filterNodes(wl, nodes)
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no nodes match workload constraints")
	}

	var decisions []PlacementDecision
	occupiedNodes := make(map[types.NodeID]int)

	for i := 0; i < wl.Replicas; i++ {
		scores := s.scoreNodes(wl, candidates, existingPlacements, occupiedNodes)
		if len(scores) == 0 {
			return decisions, fmt.Errorf("not enough nodes for %d replicas (placed %d)", wl.Replicas, len(decisions))
		}

		sort.Slice(scores, func(i, j int) bool {
			return scores[i].Score > scores[j].Score
		})

		selected := scores[0]
		occupiedNodes[selected.NodeID]++

		decisions = append(decisions, PlacementDecision{
			WorkloadApp: wl.App,
			NodeID:      selected.NodeID,
			Replica:     i,
			Score:       selected.Score,
		})
	}

	return decisions, nil
}

func (s *Scheduler) filterNodes(wl types.Workload, nodes []types.Node) []types.Node {
	var filtered []types.Node
	for _, node := range nodes {
		if node.Status != types.NodeStatusHealthy {
			continue
		}
		if !node.ShareCompute {
			continue
		}
		if node.MaxWorkloads > 0 {
			existing := s.countNodeWorkloads(node.ID)
			if existing >= node.MaxWorkloads {
				continue
			}
		}
		if len(wl.NodeSelector) > 0 {
			if !matchesSelector(node.Labels, wl.NodeSelector) {
				continue
			}
		}
		filtered = append(filtered, node)
	}
	return filtered
}

func (s *Scheduler) scoreNodes(wl types.Workload, nodes []types.Node, existing map[string]state.Placement, occupied map[types.NodeID]int) []NodeScore {
	weights := s.config.Scheduler.ScoreWeights
	var scores []NodeScore

	for _, node := range nodes {
		score := 0.0

		score += nodeResourceScore(node) * weights.Memory
		score += nodeResourceScore(node) * weights.Disk

		workloadCount := s.countNodeWorkloads(node.ID) + occupied[node.ID]
		maxWL := float64(node.MaxWorkloads)
		if maxWL <= 0 {
			maxWL = 50
		}
		workloadScore := 1.0 - (float64(workloadCount) / maxWL)
		if workloadScore < 0 {
			workloadScore = 0
		}
		score += workloadScore * weights.WorkloadCount

		if wl.PlacementPreference != "" && string(node.ID) == wl.PlacementPreference {
			score += 1.0 * weights.Preference
		}

		if wl.AntiAffinity && occupied[node.ID] > 0 {
			score -= 0.5
		}

		scores = append(scores, NodeScore{
			NodeID: node.ID,
			Score:  score,
		})
	}

	return scores
}

func (s *Scheduler) countNodeWorkloads(nodeID types.NodeID) int {
	workloads, _ := s.store.ListWorkloads()
	count := 0
	for _, wl := range workloads {
		placements, _ := s.store.ListPlacements()
		for _, p := range placements {
			if p.NodeID == nodeID && p.WorkloadApp == wl.App {
				count++
			}
		}
	}
	return count
}

func nodeResourceScore(node types.Node) float64 {
	return 1.0
}

func matchesSelector(labels, selector map[string]string) bool {
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

func (s *Scheduler) RescheduleForNode(deadNodeID types.NodeID, workloads []types.Workload, nodes []types.Node, existingPlacements map[string]state.Placement) ([]PlacementDecision, error) {
	aliveNodes := make([]types.Node, 0, len(nodes))
	for _, n := range nodes {
		if n.ID != deadNodeID {
			aliveNodes = append(aliveNodes, n)
		}
	}

	var decisions []PlacementDecision
	for _, wl := range workloads {
		deadPlacements := s.findPlacementsForNode(deadNodeID, wl.App, existingPlacements)
		if len(deadPlacements) == 0 {
			continue
		}

		reducedWL := wl
		reducedWL.Replicas = len(deadPlacements)

		newDecisions, err := s.Schedule(reducedWL, aliveNodes, existingPlacements)
		if err != nil {
			continue
		}
		decisions = append(decisions, newDecisions...)
	}

	return decisions, nil
}

func (s *Scheduler) findPlacementsForNode(nodeID types.NodeID, app string, placements map[string]state.Placement) []state.Placement {
	var result []state.Placement
	for _, p := range placements {
		if p.NodeID == nodeID && p.WorkloadApp == app {
			result = append(result, p)
		}
	}
	return result
}
