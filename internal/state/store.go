package state

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/feverdream-dev/budgie/pkg/types"
	bolt "go.etcd.io/bbolt"
)

var (
	bucketNodes      = []byte("nodes")
	bucketWorkloads  = []byte("workloads")
	bucketPlacements = []byte("placements")
	bucketEvents     = []byte("events")
	bucketConfig     = []byte("config")
)

type Store struct {
	db *bolt.DB
}

func NewStore(path string) (*Store, error) {
	db, err := bolt.Open(path, 0600, &bolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	err = db.Update(func(tx *bolt.Tx) error {
		buckets := [][]byte{bucketNodes, bucketWorkloads, bucketPlacements, bucketEvents, bucketConfig}
		for _, b := range buckets {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return fmt.Errorf("create bucket %s: %w", b, err)
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) PutNode(node types.Node) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketNodes)
		data, err := json.Marshal(node)
		if err != nil {
			return err
		}
		return b.Put([]byte(node.ID), data)
	})
}

func (s *Store) GetNode(id types.NodeID) (*types.Node, error) {
	var node types.Node
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketNodes)
		data := b.Get([]byte(id))
		if data == nil {
			return fmt.Errorf("node %s not found", id)
		}
		return json.Unmarshal(data, &node)
	})
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func (s *Store) ListNodes() ([]types.Node, error) {
	var nodes []types.Node
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketNodes)
		return b.ForEach(func(_, v []byte) error {
			var node types.Node
			if err := json.Unmarshal(v, &node); err != nil {
				return err
			}
			nodes = append(nodes, node)
			return nil
		})
	})
	return nodes, err
}

func (s *Store) DeleteNode(id types.NodeID) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucketNodes).Delete([]byte(id))
	})
}

func (s *Store) PutWorkload(wl types.Workload) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketWorkloads)
		data, err := json.Marshal(wl)
		if err != nil {
			return err
		}
		return b.Put([]byte(wl.App), data)
	})
}

func (s *Store) GetWorkload(app string) (*types.Workload, error) {
	var wl types.Workload
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketWorkloads)
		data := b.Get([]byte(app))
		if data == nil {
			return fmt.Errorf("workload %s not found", app)
		}
		return json.Unmarshal(data, &wl)
	})
	if err != nil {
		return nil, err
	}
	return &wl, nil
}

func (s *Store) ListWorkloads() ([]types.Workload, error) {
	var workloads []types.Workload
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketWorkloads)
		return b.ForEach(func(_, v []byte) error {
			var wl types.Workload
			if err := json.Unmarshal(v, &wl); err != nil {
				return err
			}
			workloads = append(workloads, wl)
			return nil
		})
	})
	return workloads, err
}

func (s *Store) DeleteWorkload(app string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(bucketWorkloads).Delete([]byte(app))
	})
}

func (s *Store) PutPlacement(key string, p Placement) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketPlacements)
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		return b.Put([]byte(key), data)
	})
}

func (s *Store) GetPlacement(key string) (*Placement, error) {
	var p Placement
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketPlacements)
		data := b.Get([]byte(key))
		if data == nil {
			return fmt.Errorf("placement %s not found", key)
		}
		return json.Unmarshal(data, &p)
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) ListPlacements() (map[string]Placement, error) {
	placements := make(map[string]Placement)
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketPlacements)
		return b.ForEach(func(k, v []byte) error {
			var p Placement
			if err := json.Unmarshal(v, &p); err != nil {
				return err
			}
			placements[string(k)] = p
			return nil
		})
	})
	return placements, err
}

type Placement struct {
	WorkloadApp string       `json:"workload_app"`
	NodeID      types.NodeID `json:"node_id"`
	Replica     int          `json:"replica"`
	Version     int          `json:"version"`
	Timestamp   time.Time    `json:"timestamp"`
}

func (s *Store) AppendEvent(event types.Event) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketEvents)
		data, err := json.Marshal(event)
		if err != nil {
			return err
		}
		key := fmt.Sprintf("%d:%s", event.Timestamp.UnixNano(), event.ID)
		return b.Put([]byte(key), data)
	})
}

func (s *Store) ListEvents(limit int) ([]types.Event, error) {
	var events []types.Event
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketEvents)
		c := b.Cursor()
		count := 0
		for k, v := c.Last(); k != nil; k, v = c.Prev() {
			if count >= limit {
				break
			}
			var event types.Event
			if err := json.Unmarshal(v, &event); err != nil {
				continue
			}
			events = append(events, event)
			count++
		}
		return nil
	})
	return events, err
}
