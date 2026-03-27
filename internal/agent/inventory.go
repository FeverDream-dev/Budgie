package agent

import (
	"fmt"
	"net"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"

	"github.com/feverdream-dev/budgie/pkg/types"
)

type HostInfo struct {
	Hostname      string
	OS            string
	Arch          string
	CPUCores      int
	MemoryTotal   uint64
	DiskTotal     uint64
	DiskAvailable uint64
	Addresses     []string
}

func Collect() (*HostInfo, error) {
	h, err := host.Info()
	if err != nil {
		return nil, fmt.Errorf("host info: %w", err)
	}

	addrs, err := localAddresses()
	if err != nil {
		return nil, fmt.Errorf("addresses: %w", err)
	}

	cpuInfo, err := cpu.Info()
	if err != nil {
		return nil, fmt.Errorf("cpu info: %w", err)
	}
	cpuCores := runtime.NumCPU()
	if len(cpuInfo) > 0 && cpuInfo[0].Cores > 0 {
		cpuCores = int(cpuInfo[0].Cores)
	}

	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("memory info: %w", err)
	}

	diskStat, err := disk.Usage("/")
	if err != nil {
		return nil, fmt.Errorf("disk info: %w", err)
	}

	return &HostInfo{
		Hostname:      h.Hostname,
		OS:            fmt.Sprintf("%s %s", strings.Title(h.Platform), h.PlatformVersion),
		Arch:          runtime.GOARCH,
		CPUCores:      cpuCores,
		MemoryTotal:   vmStat.Total,
		DiskTotal:     diskStat.Total,
		DiskAvailable: diskStat.Free,
		Addresses:     addrs,
	}, nil
}

func CollectResources() (*types.NodeResources, error) {
	cpuPercents, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("cpu percent: %w", err)
	}
	cpuUsage := 0.0
	if len(cpuPercents) > 0 {
		cpuUsage = cpuPercents[0]
	}

	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("memory: %w", err)
	}

	diskStat, err := disk.Usage("/")
	if err != nil {
		return nil, fmt.Errorf("disk: %w", err)
	}

	return &types.NodeResources{
		CPUCores:        runtime.NumCPU(),
		CPUUsage:        cpuUsage,
		MemoryTotal:     vmStat.Total,
		MemoryAvailable: vmStat.Available,
		MemoryUsage:     vmStat.UsedPercent,
		DiskTotal:       diskStat.Total,
		DiskAvailable:   diskStat.Free,
		DiskUsage:       diskStat.UsedPercent,
	}, nil
}

func localAddresses() ([]string, error) {
	var result []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		ifaceAddrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range ifaceAddrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			if ip.To4() != nil {
				result = append(result, ip.String())
			}
		}
	}
	return result, nil
}
