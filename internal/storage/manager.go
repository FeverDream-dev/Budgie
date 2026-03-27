package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/feverdream-dev/budgie/pkg/types"
)

type Manager struct {
	dataDir string
	snapDir string
}

func NewManager(dataDir string) *Manager {
	snapDir := filepath.Join(dataDir, "snapshots")
	os.MkdirAll(snapDir, 0755)
	return &Manager{
		dataDir: dataDir,
		snapDir: snapDir,
	}
}

type Snapshot struct {
	App        string
	NodeID     string
	Replica    int
	SourcePath string
	SnapPath   string
	Timestamp  time.Time
	Size       int64
	Checksum   string
}

func (m *Manager) CreateSnapshot(ctx context.Context, app, nodeID string, replica int, sourcePath string) (*Snapshot, error) {
	if sourcePath == "" {
		return nil, fmt.Errorf("source path is required")
	}
	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("stat source: %w", err)
	}
	_ = info

	snapID := fmt.Sprintf("%s-%s-%d-%d", app, nodeID, replica, time.Now().UnixMilli())
	snapPath := filepath.Join(m.snapDir, snapID)

	src, err := os.Open(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("open source: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(snapPath)
	if err != nil {
		return nil, fmt.Errorf("create snapshot: %w", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, src)
	if err != nil {
		os.Remove(snapPath)
		return nil, fmt.Errorf("copy data: %w", err)
	}

	snap := &Snapshot{
		App:        app,
		NodeID:     nodeID,
		Replica:    replica,
		SourcePath: sourcePath,
		SnapPath:   snapPath,
		Timestamp:  time.Now(),
		Size:       written,
	}

	return snap, nil
}

func (m *Manager) RestoreSnapshot(ctx context.Context, snap *Snapshot, destPath string) error {
	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("destination already exists: %s", destPath)
	}

	src, err := os.Open(snap.SnapPath)
	if err != nil {
		return fmt.Errorf("open snapshot: %w", err)
	}
	defer src.Close()

	os.MkdirAll(filepath.Dir(destPath), 0755)
	dst, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create destination: %w", err)
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	if err != nil {
		return fmt.Errorf("copy data: %w", err)
	}

	return nil
}

func (m *Manager) ListSnapshots(app string) ([]Snapshot, error) {
	entries, err := os.ReadDir(m.snapDir)
	if err != nil {
		return nil, err
	}

	var snapshots []Snapshot
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		snapshots = append(snapshots, Snapshot{
			App:       app,
			Timestamp: info.ModTime(),
			Size:      info.Size(),
		})
	}
	return snapshots, nil
}

func (m *Manager) CleanupSnapshots(retention time.Duration) error {
	entries, err := os.ReadDir(m.snapDir)
	if err != nil {
		return err
	}
	cutoff := time.Now().Add(-retention)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(m.snapDir, entry.Name()))
		}
	}
	return nil
}

func ValidateStorageMode(wl types.Workload) error {
	switch wl.StorageMode {
	case types.StorageEphemeral:
		if len(wl.Volumes) > 0 {
			return fmt.Errorf("workload %q: volumes specified with ephemeral storage", wl.App)
		}
	case types.StorageHostLocal:
	case types.StorageReplicated:
	default:
		return fmt.Errorf("workload %q: unknown storage mode %q", wl.App, wl.StorageMode)
	}
	return nil
}

func StorageModeDescription(mode types.StorageMode) string {
	switch mode {
	case types.StorageEphemeral:
		return "Ephemeral: data exists only while the container is running. No failover data recovery."
	case types.StorageHostLocal:
		return "Host-local: data persists on the host. NOT moved during failover. Manual recovery required."
	case types.StorageReplicated:
		return "Replicated: periodic snapshots replicated across nodes. Failover via restore with downtime."
	default:
		return "Unknown"
	}
}
