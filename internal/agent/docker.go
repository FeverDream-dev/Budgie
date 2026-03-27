package agent

import (
	"context"
	"fmt"
	"io"
	"time"

	"strconv"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	docker "github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"

	"github.com/feverdream-dev/budgie/pkg/runtime"
	budgietypes "github.com/feverdream-dev/budgie/pkg/types"
)

type Adapter struct {
	client *docker.Client
}

func NewDockerAdapter() (*Adapter, error) {
	client, err := docker.NewClientWithOpts(docker.FromEnv, docker.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}
	return &Adapter{client: client}, nil
}

func (a *Adapter) ListContainers(ctx context.Context) ([]runtime.ContainerInfo, error) {
	containers, err := a.client.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	result := make([]runtime.ContainerInfo, 0, len(containers))
	for _, c := range containers {
		info := runtime.ContainerInfo{
			ID:        runtime.ContainerID(c.ID),
			Image:     c.Image,
			Status:    c.Status,
			CreatedAt: c.Created,
		}
		for _, p := range c.Ports {
			info.Ports = append(info.Ports, budgietypes.PortMapping{
				HostPort:      int(p.PublicPort),
				ContainerPort: int(p.PrivatePort),
				HostAddr:      p.IP,
				Protocol:      p.Type,
			})
		}
		result = append(result, info)
	}
	return result, nil
}

func (a *Adapter) InspectContainer(ctx context.Context, id runtime.ContainerID) (*runtime.ContainerInfo, error) {
	raw, err := a.client.ContainerInspect(ctx, string(id))
	if err != nil {
		return nil, fmt.Errorf("inspect container: %w", err)
	}
	info := &runtime.ContainerInfo{
		ID:       runtime.ContainerID(raw.ID),
		Image:    raw.Config.Image,
		Status:   raw.State.Status,
		Healthy:  raw.State.Health != nil && raw.State.Health.Status == "healthy",
		ExitCode: raw.State.ExitCode,
	}
	for port, bindings := range raw.NetworkSettings.Ports {
		containerPort, _ := strconv.Atoi(port.Port())
		for _, pp := range bindings {
			hostPort, _ := strconv.Atoi(pp.HostPort)
			info.Ports = append(info.Ports, budgietypes.PortMapping{
				HostPort:      hostPort,
				ContainerPort: containerPort,
				HostAddr:      pp.HostIP,
				Protocol:      port.Proto(),
			})
		}
	}
	return info, nil
}

func (a *Adapter) StartContainer(ctx context.Context, spec runtime.ContainerSpec) (runtime.ContainerID, error) {
	labels := map[string]string{
		"dev.feverdream.budgie.managed": "true",
		"dev.feverdream.budgie.app":     spec.App,
	}

	config := &container.Config{
		Image:  spec.Image,
		Env:    spec.Env,
		Labels: labels,
	}

	hostConfig := &container.HostConfig{
		PortBindings: portBindings(spec.Ports),
		Binds:        volumeBinds(spec.Volumes),
		AutoRemove:   spec.AutoRemove,
	}

	if spec.Resources != nil && spec.Resources.Limits != nil {
		hostConfig.Resources = container.Resources{}
		if spec.Resources.Limits.CPU != "" {
			hostConfig.Resources.NanoCPUs = parseCPU(spec.Resources.Limits.CPU)
		}
		if spec.Resources.Limits.Memory != "" {
			mem, err := parseMemory(spec.Resources.Limits.Memory)
			if err == nil {
				hostConfig.Resources.Memory = mem
			}
		}
	}

	healthcheck := buildHealthCheck(spec.HealthCheck, spec.Ports)
	if healthcheck != nil {
		config.Healthcheck = healthcheck
	}

	resp, err := a.client.ContainerCreate(ctx, config, hostConfig, nil, nil, "")
	if err != nil {
		return "", fmt.Errorf("create container: %w", err)
	}

	if err := a.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		a.client.ContainerRemove(ctx, resp.ID, container.RemoveOptions{})
		return "", fmt.Errorf("start container: %w", err)
	}

	return runtime.ContainerID(resp.ID), nil
}

func (a *Adapter) StopContainer(ctx context.Context, id runtime.ContainerID, timeout int) error {
	opts := container.StopOptions{}
	if timeout > 0 {
		t := timeout
		opts.Timeout = &t
	}
	return a.client.ContainerStop(ctx, string(id), opts)
}

func (a *Adapter) RemoveContainer(ctx context.Context, id runtime.ContainerID) error {
	return a.client.ContainerRemove(ctx, string(id), container.RemoveOptions{Force: true})
}

func (a *Adapter) ContainerLogs(ctx context.Context, id runtime.ContainerID, opts runtime.LogOpts) (io.ReadCloser, error) {
	options := container.LogsOptions{
		Follow:     opts.Follow,
		ShowStdout: true,
		ShowStderr: true,
		Timestamps: opts.Timestamps,
	}
	if opts.Tail != "" {
		options.Tail = opts.Tail
	}
	return a.client.ContainerLogs(ctx, string(id), options)
}

func (a *Adapter) PullImage(ctx context.Context, ref string) error {
	reader, err := a.client.ImagePull(ctx, ref, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("pull image: %w", err)
	}
	defer reader.Close()
	_, err = io.ReadAll(reader)
	return err
}

func (a *Adapter) ImageExists(ctx context.Context, ref string) (bool, error) {
	_, _, err := a.client.ImageInspectWithRaw(ctx, ref)
	if err != nil {
		if docker.IsErrNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (a *Adapter) Events(ctx context.Context) (<-chan runtime.ContainerEvent, error) {
	filter := filters.NewArgs()
	filter.Add("label", "dev.feverdream.budgie.managed=true")
	options := events.ListOptions{Filters: filter}

	msgCh, errCh := a.client.Events(ctx, options)

	ch := make(chan runtime.ContainerEvent, 100)
	go func() {
		defer close(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgCh:
				if !ok {
					return
				}
				app := ""
				if len(msg.Actor.Attributes) > 0 {
					app = msg.Actor.Attributes["dev.feverdream.budgie.app"]
				}
				ch <- runtime.ContainerEvent{
					ContainerID: runtime.ContainerID(msg.Actor.ID),
					Action:      string(msg.Action),
					App:         app,
				}
			case err, ok := <-errCh:
				if !ok {
					return
				}
				fmt.Printf("docker event error: %v\n", err)
			}
		}
	}()

	return ch, nil
}

func (a *Adapter) Close() error {
	return a.client.Close()
}

func portBindings(ports []budgietypes.PortMapping) nat.PortMap {
	bindings := make(nat.PortMap)
	for _, p := range ports {
		proto := "tcp"
		if p.Protocol != "" {
			proto = p.Protocol
		}
		containerPort, _ := nat.NewPort(proto, fmt.Sprintf("%d", p.ContainerPort))
		binding := nat.PortBinding{
			HostIP:   p.HostAddr,
			HostPort: fmt.Sprintf("%d", p.HostPort),
		}
		bindings[containerPort] = append(bindings[containerPort], binding)
	}
	return bindings
}

func volumeBinds(volumes []budgietypes.VolumeMount) []string {
	binds := make([]string, 0, len(volumes))
	for _, v := range volumes {
		mode := "rw"
		if v.Mode != "" {
			mode = v.Mode
		}
		binds = append(binds, fmt.Sprintf("%s:%s:%s", v.HostPath, v.ContainerPath, mode))
	}
	return binds
}

func buildHealthCheck(hc *budgietypes.HealthCheckSpec, ports []budgietypes.PortMapping) *container.HealthConfig {
	if hc == nil {
		return nil
	}
	cfg := &container.HealthConfig{
		Interval:    parseDuration(hc.Interval, 10*time.Second),
		Timeout:     parseDuration(hc.Timeout, 3*time.Second),
		StartPeriod: parseDuration(hc.StartPeriod, 5*time.Second),
		Retries:     parseRetries(hc.Retries, 3),
	}
	switch hc.Type {
	case "http":
		port := hc.Port
		if port == 0 && len(ports) > 0 {
			port = ports[0].ContainerPort
		}
		path := hc.Path
		if path == "" {
			path = "/"
		}
		cfg.Test = []string{"CMD-SHELL", fmt.Sprintf("wget -qO- http://localhost:%d%s || exit 1", port, path)}
	case "tcp":
		port := hc.Port
		if port == 0 && len(ports) > 0 {
			port = ports[0].ContainerPort
		}
		cfg.Test = []string{"CMD-SHELL", fmt.Sprintf("nc -z localhost %d || exit 1", port)}
	case "exec":
		if hc.Command != "" {
			cfg.Test = []string{"CMD-SHELL", hc.Command}
		}
	}
	return cfg
}

func parseCPU(s string) int64 {
	if s == "" {
		return 0
	}
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return int64(v * 1e9)
}

func parseMemory(s string) (int64, error) {
	var v int64
	var unit string
	fmt.Sscanf(s, "%d%s", &v, &unit)
	switch unit {
	case "g", "G", "gb", "GB":
		return v * 1024 * 1024 * 1024, nil
	case "m", "M", "mb", "MB":
		return v * 1024 * 1024, nil
	case "k", "K", "kb", "KB":
		return v * 1024, nil
	case "b", "B", "":
		return v, nil
	default:
		return v * 1024 * 1024, nil
	}
}

func parseDuration(s string, defaultVal time.Duration) time.Duration {
	if s == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return defaultVal
	}
	return d
}

func parseRetries(n, def int) int {
	if n <= 0 {
		return def
	}
	return n
}
