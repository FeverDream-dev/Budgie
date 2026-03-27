package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
	"github.com/feverdream-dev/budgie/pkg/version"
	"log/slog"
)

func testServer(t *testing.T) (*Server, func()) {
	t.Helper()
	dir := t.TempDir()
	store, err := state.NewStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	cfg := config.DefaultConfig()
	cfg.API.BindAddress = "127.0.0.1"
	cfg.API.Port = 0
	srv := NewServer(store, cfg, logger)
	srv.SetNode(&types.Node{
		ID:       "test-node",
		Hostname: "test-host",
		OS:       "linux",
		Arch:     "amd64",
		Status:   types.NodeStatusHealthy,
		JoinedAt: time.Now(),
	})
	return srv, func() { store.Close() }
}

func TestHandleVersion(t *testing.T) {
	srv, cleanup := testServer(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/version", nil)
	w := httptest.NewRecorder()
	srv.handleVersion(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["version"] != version.Version {
		t.Errorf("got version %q, want %q", resp["version"], version.Version)
	}
}

func TestHandleStatus(t *testing.T) {
	srv, cleanup := testServer(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/status", nil)
	w := httptest.NewRecorder()
	srv.handleStatus(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["version"] != version.Version {
		t.Errorf("got version %v", resp["version"])
	}
	if resp["cluster_members"].(float64) != 1 {
		t.Errorf("got cluster_members %v", resp["cluster_members"])
	}
}

func TestHandleNodes(t *testing.T) {
	srv, cleanup := testServer(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/nodes", nil)
	w := httptest.NewRecorder()
	srv.handleNodes(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
	var resp []types.Node
	json.NewDecoder(w.Body).Decode(&resp)
	if len(resp) != 1 {
		t.Fatalf("got %d nodes, want 1", len(resp))
	}
	if resp[0].ID != "test-node" {
		t.Errorf("got node ID %q", resp[0].ID)
	}
}

func TestHandleWorkloadsCRUD(t *testing.T) {
	srv, cleanup := testServer(t)
	defer cleanup()

	wl := types.Workload{
		App:      "test-app",
		Image:    "nginx:latest",
		Replicas: 2,
	}
	body, _ := json.Marshal(wl)

	t.Run("create", func(t *testing.T) {
		r := httptest.NewRequest("POST", "/api/v1/workloads", bytes.NewReader(body))
		w := httptest.NewRecorder()
		srv.handleWorkloads(w, r)
		if w.Code != http.StatusCreated {
			t.Errorf("got status %d, want %d", w.Code, http.StatusCreated)
		}
	})

	t.Run("list", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/api/v1/workloads", nil)
		w := httptest.NewRecorder()
		srv.handleWorkloads(w, r)
		if w.Code != http.StatusOK {
			t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
		}
		var wls []types.Workload
		json.NewDecoder(w.Body).Decode(&wls)
		if len(wls) != 1 {
			t.Fatalf("got %d workloads, want 1", len(wls))
		}
	})

	t.Run("get", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/api/v1/workloads/test-app", nil)
		w := httptest.NewRecorder()
		srv.handleWorkloadDetail(w, r)
		if w.Code != http.StatusOK {
			t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
		}
	})

	t.Run("delete", func(t *testing.T) {
		r := httptest.NewRequest("DELETE", "/api/v1/workloads/test-app", nil)
		w := httptest.NewRecorder()
		srv.handleWorkloadDetail(w, r)
		if w.Code != http.StatusOK {
			t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
		}
	})

	t.Run("get after delete", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/api/v1/workloads/test-app", nil)
		w := httptest.NewRecorder()
		srv.handleWorkloadDetail(w, r)
		if w.Code != http.StatusNotFound {
			t.Errorf("got status %d, want %d", w.Code, http.StatusNotFound)
		}
	})
}

func TestHandleWorkloadsMethodNotAllowed(t *testing.T) {
	srv, cleanup := testServer(t)
	defer cleanup()

	r := httptest.NewRequest("PATCH", "/api/v1/workloads", nil)
	w := httptest.NewRecorder()
	srv.handleWorkloads(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("got status %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
}
