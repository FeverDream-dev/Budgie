package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/feverdream-dev/budgie/pkg/types"
)

func testManager(t *testing.T) *Manager {
	t.Helper()
	dir := t.TempDir()
	return NewManager(dir)
}

func TestCreateAndRestoreSnapshot(t *testing.T) {
	m := testManager(t)
	srcDir := t.TempDir()
	srcFile := filepath.Join(srcDir, "data.txt")
	os.WriteFile(srcFile, []byte("hello budgie"), 0644)

	snap, err := m.CreateSnapshot(nil, "my-app", "node-1", 0, srcFile)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Size != 12 {
		t.Errorf("got size %d, want 12", snap.Size)
	}
	if snap.SnapPath == "" {
		t.Error("SnapPath should not be empty")
	}

	dstFile := filepath.Join(t.TempDir(), "restored.txt")
	err = m.RestoreSnapshot(nil, snap, dstFile)
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(dstFile)
	if string(data) != "hello budgie" {
		t.Errorf("got %q", string(data))
	}
}

func TestSnapshotMissingSource(t *testing.T) {
	m := testManager(t)
	_, err := m.CreateSnapshot(nil, "my-app", "node-1", 0, "/nonexistent/file")
	if err == nil {
		t.Error("expected error for missing source")
	}
}

func TestRestoreDestinationExists(t *testing.T) {
	m := testManager(t)
	srcFile := filepath.Join(t.TempDir(), "src.txt")
	os.WriteFile(srcFile, []byte("data"), 0644)
	snap, _ := m.CreateSnapshot(nil, "app", "node", 0, srcFile)

	dstFile := filepath.Join(t.TempDir(), "dst.txt")
	os.WriteFile(dstFile, []byte("existing"), 0644)
	err := m.RestoreSnapshot(nil, snap, dstFile)
	if err == nil {
		t.Error("expected error when destination exists")
	}
}

func TestListSnapshots(t *testing.T) {
	m := testManager(t)
	srcFile := filepath.Join(t.TempDir(), "src.txt")
	os.WriteFile(srcFile, []byte("data"), 0644)
	m.CreateSnapshot(nil, "app-1", "node", 0, srcFile)
	m.CreateSnapshot(nil, "app-2", "node", 0, srcFile)

	snaps, err := m.ListSnapshots("app-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(snaps) != 2 {
		t.Errorf("got %d snapshots, want 2", len(snaps))
	}
}

func TestCleanupSnapshots(t *testing.T) {
	m := testManager(t)
	srcFile := filepath.Join(t.TempDir(), "src.txt")
	os.WriteFile(srcFile, []byte("data"), 0644)
	m.CreateSnapshot(nil, "app", "node", 0, srcFile)

	err := m.CleanupSnapshots(0)
	if err != nil {
		t.Fatal(err)
	}

	snaps, _ := m.ListSnapshots("app")
	if len(snaps) != 0 {
		t.Error("expected 0 snapshots after cleanup with 0 retention")
	}
}

func TestValidateStorageMode(t *testing.T) {
	tests := []struct {
		name    string
		wl      types.Workload
		wantErr bool
	}{
		{"ephemeral no volumes", types.Workload{App: "a", StorageMode: types.StorageEphemeral}, false},
		{"ephemeral with volumes", types.Workload{App: "a", StorageMode: types.StorageEphemeral, Volumes: []types.VolumeMount{{HostPath: "/data", ContainerPath: "/data"}}}, true},
		{"host_local", types.Workload{App: "a", StorageMode: types.StorageHostLocal}, false},
		{"replicated", types.Workload{App: "a", StorageMode: types.StorageReplicated}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStorageMode(tt.wl)
			if (err != nil) != tt.wantErr {
				t.Errorf("got err=%v, wantErr=%v", err, tt.wantErr)
			}
		})
	}
}

func TestStorageModeDescription(t *testing.T) {
	tests := []struct {
		mode  types.StorageMode
		empty bool
	}{
		{types.StorageEphemeral, false},
		{types.StorageHostLocal, false},
		{types.StorageReplicated, false},
	}
	for _, tt := range tests {
		desc := StorageModeDescription(tt.mode)
		if tt.empty && desc != "" {
			t.Errorf("expected empty for %v", tt.mode)
		}
		if !tt.empty && desc == "" {
			t.Errorf("expected non-empty for %v", tt.mode)
		}
	}
}

func TestCreateSnapshotEmptyPath(t *testing.T) {
	m := testManager(t)
	_, err := m.CreateSnapshot(nil, "app", "node", 0, "")
	if err == nil {
		t.Error("expected error for empty path")
	}
}
