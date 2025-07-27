package sandbox

import (
	"os/exec"

	cgroupsv2 "github.com/containerd/cgroups/v3/cgroup2"
	seccomp "github.com/seccomp/libseccomp-golang"
)

type Config struct {
	cpu int
}
type Sandbox struct {
	Config  *Config
	Cgroup  *cgroupsv2.Manager
	Seccomp *seccomp.ScmpFilter
}
type Result struct {
	stdin  []byte
	stdout []byte
	stderr []byte
}

// 更新Run方法中的cgroup添加
func (sb *Sandbox) Run(cmd *exec.Cmd) (*Result, error) {
	// ...其他设置
	// 启动进程
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	// 将进程添加到cgroup
	if err := sb.Cgroup.AddProc(cmd); err != nil {
		cmd.Process.Kill()
		return nil, err
	}

	// ...监控逻辑
	return nil, nil
}
