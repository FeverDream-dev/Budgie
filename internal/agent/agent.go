package agent

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/feverdream-dev/budgie/internal/api"
	"github.com/feverdream-dev/budgie/internal/config"
	"github.com/feverdream-dev/budgie/internal/state"
	"github.com/feverdream-dev/budgie/pkg/types"
	"github.com/feverdream-dev/budgie/pkg/version"
)

type Agent struct {
	config    *config.Config
	store     *state.Store
	apiServer *api.Server
	runtime   *Adapter
	logger    *slog.Logger
}

func New(cfg *config.Config) (*Agent, error) {
	if err := os.MkdirAll(cfg.Node.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	dbPath := filepath.Join(cfg.Node.DataDir, "budgie.db")
	store, err := state.NewStore(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open state store: %w", err)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(cfg.Logging.Level),
	}))
	slog.SetDefault(logger)

	logger.Info("initializing budgie agent", "version", version.Version)

	docker, err := NewDockerAdapter()
	if err != nil {
		logger.Warn("docker adapter failed", "error", err)
	}

	apiServer := api.NewServer(store, cfg, logger)

	return &Agent{
		config:    cfg,
		store:     store,
		apiServer: apiServer,
		runtime:   docker,
		logger:    logger,
	}, nil
}

func (a *Agent) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	hostInfo, err := Collect()
	if err != nil {
		a.logger.Warn("failed to collect host info", "error", err)
		hostInfo = &HostInfo{Hostname: "unknown"}
	}

	nodeID := types.NodeID(filepath.Base(a.config.Node.DataDir))
	if nodeID == "." || nodeID == "" {
		nodeID = types.NodeID(hostInfo.Hostname)
	}

	node := &types.Node{
		ID:           nodeID,
		Hostname:     hostInfo.Hostname,
		OS:           hostInfo.OS,
		Arch:         hostInfo.Arch,
		Addresses:    hostInfo.Addresses,
		Version:      version.Version,
		Status:       types.NodeStatusHealthy,
		ShareCompute: a.config.Node.ShareCompute,
		ShareStorage: a.config.Node.ShareStorage,
		MaxWorkloads: a.config.Node.MaxWorkloads,
		Labels:       a.config.Node.Labels,
		JoinedAt:     time.Now(),
	}
	a.apiServer.SetNode(node)

	a.store.PutNode(*node)

	a.logger.Info("node info",
		"id", node.ID,
		"hostname", node.Hostname,
		"os", node.OS,
		"arch", node.Arch,
		"addresses", node.Addresses,
	)

	go a.resourceLoop(ctx, 10*time.Second)
	go a.apiServer.Start()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	select {
	case sig := <-sigCh:
		a.logger.Info("received signal, shutting down", "signal", sig)
	case <-ctx.Done():
	}

	a.logger.Info("budgie agent stopped")
	return nil
}

func (a *Agent) Close() {
	if a.runtime != nil {
		a.runtime.Close()
	}
	a.store.Close()
}

func (a *Agent) resourceLoop(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		res, err := CollectResources()
		if err != nil {
			a.logger.Debug("failed to collect resources", "error", err)
		} else {
			a.apiServer.SetResources(res)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
