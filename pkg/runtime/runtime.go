package runtime

import (
	"context"
	"io"

	"github.com/feverdream-dev/budgie/pkg/types"
)

type ContainerID string

type ContainerSpec struct {
	App         string
	Image       string
	Env         []string
	Ports       []types.PortMapping
	Volumes     []types.VolumeMount
	Resources   *types.ResourceSpec
	HealthCheck *types.HealthCheckSpec
	StorageMode types.StorageMode
	AutoRemove  bool
}

type ContainerInfo struct {
	ID        ContainerID
	App       string
	Image     string
	Status    string
	Healthy   bool
	CreatedAt int64
	Ports     []types.PortMapping
	ExitCode  int
}

type ContainerEvent struct {
	ContainerID ContainerID
	Action      string
	App         string
}

type LogOpts struct {
	Follow     bool
	Tail       string
	Timestamps bool
	Since      string
}

type Runtime interface {
	ListContainers(ctx context.Context) ([]ContainerInfo, error)
	InspectContainer(ctx context.Context, id ContainerID) (*ContainerInfo, error)
	StartContainer(ctx context.Context, spec ContainerSpec) (ContainerID, error)
	StopContainer(ctx context.Context, id ContainerID, timeout int) error
	RemoveContainer(ctx context.Context, id ContainerID) error
	ContainerLogs(ctx context.Context, id ContainerID, opts LogOpts) (io.ReadCloser, error)
	PullImage(ctx context.Context, ref string) error
	ImageExists(ctx context.Context, ref string) (bool, error)
	Events(ctx context.Context) (<-chan ContainerEvent, error)
	Close() error
}
