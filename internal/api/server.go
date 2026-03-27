package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
	"github.com/feverdream-dev/budgie/pkg/version"
)

type Server struct {
	store     *state.Store
	config    *config.Config
	node      *types.Node
	resources *types.NodeResources
	logger    *slog.Logger
	mu        sync.RWMutex
	eventSubs map[chan types.Event]struct{}
	eventMu   sync.RWMutex
}

func NewServer(store *state.Store, cfg *config.Config, logger *slog.Logger) *Server {
	return &Server{
		store:     store,
		config:    cfg,
		logger:    logger,
		eventSubs: make(map[chan types.Event]struct{}),
	}
}

func (s *Server) SetNode(node *types.Node) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.node = node
}

func (s *Server) SetResources(res *types.NodeResources) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resources = res
}

func (s *Server) PublishEvent(event types.Event) {
	s.eventMu.RLock()
	defer s.eventMu.RUnlock()
	for ch := range s.eventSubs {
		select {
		case ch <- event:
		default:
		}
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/status", s.handleStatus)
	mux.HandleFunc("/api/v1/nodes", s.handleNodes)
	mux.HandleFunc("/api/v1/nodes/", s.handleNodeDetail)
	mux.HandleFunc("/api/v1/workloads", s.handleWorkloads)
	mux.HandleFunc("/api/v1/workloads/", s.handleWorkloadDetail)
	mux.HandleFunc("/api/v1/events", s.handleEvents)
	mux.HandleFunc("/api/v1/config", s.handleConfig)
	mux.HandleFunc("/api/v1/version", s.handleVersion)

	addr := net.JoinHostPort(s.config.API.BindAddress, fmt.Sprintf("%d", s.config.API.Port))
	s.logger.Info("starting API server", "addr", addr)
	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	return server.ListenAndServe()
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	node := s.node
	res := s.resources
	s.mu.RUnlock()

	workloads, _ := s.store.ListWorkloads()

	resp := map[string]interface{}{
		"version":         version.Version,
		"node":            node,
		"resources":       res,
		"workload_count":  len(workloads),
		"cluster_members": 1,
		"timestamp":       time.Now().UTC(),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	s.mu.RLock()
	node := s.node
	s.mu.RUnlock()
	if node == nil {
		writeJSON(w, http.StatusOK, []types.Node{})
		return
	}
	writeJSON(w, http.StatusOK, []types.Node{*node})
}

func (s *Server) handleNodeDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	s.mu.RLock()
	node := s.node
	res := s.resources
	s.mu.RUnlock()
	if node == nil {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	resp := map[string]interface{}{
		"node":      node,
		"resources": res,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleWorkloads(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		workloads, err := s.store.ListWorkloads()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, workloads)
	case http.MethodPost:
		var wl types.Workload
		if err := json.NewDecoder(r.Body).Decode(&wl); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
			return
		}
		if err := s.store.PutWorkload(wl); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		event := types.Event{
			ID:        types.EventID(fmt.Sprintf("deploy-%s-%d", wl.App, time.Now().UnixNano())),
			Type:      types.EventWorkloadDeployed,
			Severity:  types.SeverityInfo,
			Source:    s.config.Node.Hostname,
			Message:   fmt.Sprintf("workload %s deployed", wl.App),
			Timestamp: time.Now(),
		}
		s.store.AppendEvent(event)
		s.PublishEvent(event)
		writeJSON(w, http.StatusCreated, wl)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleWorkloadDetail(w http.ResponseWriter, r *http.Request) {
	app := r.URL.Path[len("/api/v1/workloads/"):]
	if app == "" {
		writeError(w, http.StatusBadRequest, "app name required")
		return
	}
	switch r.Method {
	case http.MethodGet:
		wl, err := s.store.GetWorkload(app)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, wl)
	case http.MethodDelete:
		if err := s.store.DeleteWorkload(app); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		event := types.Event{
			ID:        types.EventID(fmt.Sprintf("undeploy-%s-%d", app, time.Now().UnixNano())),
			Type:      types.EventWorkloadUndeployed,
			Severity:  types.SeverityInfo,
			Source:    s.config.Node.Hostname,
			Message:   fmt.Sprintf("workload %s undeployed", app),
			Timestamp: time.Now(),
		}
		s.store.AppendEvent(event)
		s.PublishEvent(event)
		writeJSON(w, http.StatusOK, map[string]string{"status": "undeployed"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan types.Event, 100)
	s.eventMu.Lock()
	s.eventSubs[ch] = struct{}{}
	s.eventMu.Unlock()
	defer func() {
		s.eventMu.Lock()
		delete(s.eventSubs, ch)
		s.eventMu.Unlock()
		close(ch)
	}()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-ch:
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.config)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"version":    version.Version,
		"git_commit": version.GitCommit,
		"build_date": version.BuildDate,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error":   true,
		"message": message,
		"status":  status,
	})
}
