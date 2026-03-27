package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/feverdream-dev/budgie/pkg/types"
)

func TestParseMinimal(t *testing.T) {
	data := []byte(`
app: my-app
image: nginx:latest
`)
	wl, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if wl.App != "my-app" {
		t.Errorf("got app %q, want %q", wl.App, "my-app")
	}
	if wl.Image != "nginx:latest" {
		t.Errorf("got image %q, want %q", wl.Image, "nginx:latest")
	}
	if wl.Replicas != 1 {
		t.Errorf("got replicas %d, want 1", wl.Replicas)
	}
	if wl.RestartPolicy != types.RestartAlways {
		t.Errorf("got restart_policy %q, want %q", wl.RestartPolicy, types.RestartAlways)
	}
	if wl.StorageMode != types.StorageEphemeral {
		t.Errorf("got storage_mode %q, want %q", wl.StorageMode, types.StorageEphemeral)
	}
	if wl.AntiAffinity != true {
		t.Error("anti_affinity should default to true")
	}
}

func TestParseFull(t *testing.T) {
	data := []byte(`
app: my-api
image: ghcr.io/myorg/api:v1.0
replicas: 3
restart_policy: on_failure
failover_priority: high
anti_affinity: false
ports:
  - 8080:80
  - 127.0.0.1:8443:443/udp
env:
  - FOO=bar
  - BAZ
storage_mode: host_local
volumes:
  - /var/data/app:/data:ro
healthcheck:
  type: http
  path: /health
  port: 8080
  interval: 15s
  timeout: 5s
  retries: 5
resources:
  limits:
    cpu: "2"
    memory: 1g
  requests:
    cpu: "0.5"
    memory: 256m
node_selector:
  role: worker
labels:
  team: backend
`)
	wl, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if wl.Replicas != 3 {
		t.Errorf("got replicas %d, want 3", wl.Replicas)
	}
	if wl.RestartPolicy != types.RestartOnFailure {
		t.Errorf("got restart_policy %q", wl.RestartPolicy)
	}
	if wl.FailoverPriority != types.FailoverHigh {
		t.Errorf("got failover_priority %q", wl.FailoverPriority)
	}
	if len(wl.Ports) != 2 {
		t.Fatalf("got %d ports, want 2", len(wl.Ports))
	}
	if wl.Ports[0].HostPort != 8080 || wl.Ports[0].ContainerPort != 80 {
		t.Errorf("got port %+v", wl.Ports[0])
	}
	if wl.Ports[1].HostAddr != "127.0.0.1" || wl.Ports[1].Protocol != "udp" {
		t.Errorf("got port %+v", wl.Ports[1])
	}
	if wl.StorageMode != types.StorageHostLocal {
		t.Errorf("got storage_mode %q", wl.StorageMode)
	}
	if len(wl.Volumes) != 1 || wl.Volumes[0].Mode != "ro" {
		t.Errorf("got volumes %+v", wl.Volumes)
	}
	if wl.HealthCheck.Path != "/health" || wl.HealthCheck.Port != 8080 {
		t.Errorf("got healthcheck %+v", wl.HealthCheck)
	}
	if wl.Resources.Limits.CPU != "2" || wl.Resources.Limits.Memory != "1g" {
		t.Errorf("got resource limits %+v", wl.Resources.Limits)
	}
	if wl.NodeSelector["role"] != "worker" {
		t.Errorf("got node_selector %v", wl.NodeSelector)
	}
}

func TestParseMissingApp(t *testing.T) {
	_, err := Parse([]byte("image: nginx"))
	if err == nil {
		t.Error("expected error for missing app")
	}
}

func TestParseMissingImage(t *testing.T) {
	_, err := Parse([]byte("app: my-app"))
	if err == nil {
		t.Error("expected error for missing image")
	}
}

func TestParseInvalidAppName(t *testing.T) {
	cases := []string{
		"MY-APP",
		"123app",
		"-app",
		"app-",
	}
	for _, name := range cases {
		_, err := Parse([]byte("app: " + name + "\nimage: nginx"))
		if err == nil {
			t.Errorf("expected error for invalid app name %q", name)
		}
	}
}

func TestParseInvalidAppNameTooLong(t *testing.T) {
	name := "a" + strings.Repeat("b", 63)
	_, err := Parse([]byte("app: " + name + "\nimage: nginx"))
	if err == nil {
		t.Error("expected error for app name too long")
	}
}

func TestParseVolumesWithoutStorageMode(t *testing.T) {
	_, err := Parse([]byte("app: a\nimage: nginx\nvolumes:\n  - /data:/data"))
	if err == nil {
		t.Error("expected error for volumes with ephemeral storage")
	}
}

func TestParseReplicationWithoutStorageMode(t *testing.T) {
	_, err := Parse([]byte("app: test-replication\nimage: nginx\nstorage_mode: replicated\nreplication:\n  factor: 2"))
	if err != nil {
		t.Error("unexpected error:", err)
	}
}

func TestParseReplicationWithWrongStorageMode(t *testing.T) {
	_, err := Parse([]byte("app: a\nimage: nginx\nstorage_mode: ephemeral\nreplication:\n  factor: 2"))
	if err == nil {
		t.Error("expected error for replication with ephemeral storage")
	}
}

func TestParseInvalidPort(t *testing.T) {
	cases := []string{
		"abc",
		"8080",
		"8080:80:443:22",
		"99999:80",
		"80:99999",
	}
	for _, p := range cases {
		_, err := Parse([]byte("app: a\nimage: nginx\nports:\n  - " + p))
		if err == nil {
			t.Errorf("expected error for invalid port %q", p)
		}
	}
}

func TestParseInvalidVolume(t *testing.T) {
	cases := []string{
		"data:/data",
		"/data",
		"/data:/data:xyz",
	}
	for _, v := range cases {
		_, err := Parse([]byte("app: a\nimage: nginx\nstorage_mode: host_local\nvolumes:\n  - " + v))
		if err == nil {
			t.Errorf("expected error for invalid volume %q", v)
		}
	}
}

func TestParseInvalidRestartPolicy(t *testing.T) {
	_, err := Parse([]byte("app: a\nimage: nginx\nrestart_policy: invalid"))
	if err == nil {
		t.Error("expected error for invalid restart_policy")
	}
}

func TestParseInvalidReplicas(t *testing.T) {
	_, err := Parse([]byte("app: a\nimage: nginx\nreplicas: 101"))
	if err == nil {
		t.Error("expected error for replicas > 100")
	}
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "budgie.yaml")
	os.WriteFile(path, []byte("app: test\nimage: nginx"), 0644)
	wl, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if wl.App != "test" {
		t.Errorf("got app %q, want %q", wl.App, "test")
	}
}

func TestParseFileNotFound(t *testing.T) {
	_, err := ParseFile("/nonexistent/budgie.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestParseInvalidYAML(t *testing.T) {
	_, err := Parse([]byte("{{invalid yaml"))
	if err == nil {
		t.Error("expected error for invalid yaml")
	}
}
