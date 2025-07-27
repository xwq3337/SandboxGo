package cgroups

import (
	"path/filepath"
	"strconv"
	"time"

	cgroupsv2 "github.com/containerd/cgroups/v3/cgroup2"
)

func CreateCgroup(timeLimit int, memoryLimit int) (*cgroupsv2.Manager, error) {
	// 创建cgroups管理器路径
	path := filepath.Join("/", "sandbox", strconv.Itoa(int(time.Now().UnixNano())))

	// 内存限制转换为字节
	memoryMax := int64(memoryLimit) * 1024

	// CPU时间限制转换为微秒
	cpuMax := int64(timeLimit) * 1000
	// 内存限制转换为字节
	period := uint64(100000) // 100ms
	// 创建cgroup v2资源限制配置
	resources := &cgroupsv2.Resources{
		CPU: &cgroupsv2.CPU{
			Max: cgroupsv2.NewCPUMax(&cpuMax, &period), // cpuMax for quota, 100ms period
		},
		Memory: &cgroupsv2.Memory{
			Max: &memoryMax,
		},
		Pids: &cgroupsv2.Pids{
			Max: 20, // 限制最大进程数
		},
	}

	// 创建cgroup v2管理器
	return cgroupsv2.NewManager("/sys/fs/cgroup", path, resources)
}
