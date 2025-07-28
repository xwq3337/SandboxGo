package sandbox

import (
	"sandbox/models"
	"sandbox/sandbox/cgroups"
	"sandbox/sandbox/namespaces"
	"sandbox/sandbox/seccomp"
)

type Sandbox struct {
	NameSpaces *namespaces.NameSpacesManager // 创建隔离环境
	Cgroup     *cgroups.CgroupManager        // 资源限制
	Seccomp    *seccomp.SeccompFilter        // 拦截危险调用
}

func NewSandbox() *Sandbox {
	return &Sandbox{
		Seccomp: seccomp.NewSeccompFilter(seccomp.ActErrno),
	}
}

// 设置资源限制
func (sb *Sandbox) SetResourceLimits(limits models.ResourcesLimits) {

}

// 设置工作目录
func (sb *Sandbox) SetWorkingDirectory(path string) {

}

// 挂载只读目录
func (sb *Sandbox) MountReadOnlyDirectory(path string) {

}

// 执行命令
// 在sandbox.go中使用
func (sb *Sandbox) Exec(command string, args []string) error {
	// 创建命名空间配置
	nsConfig := &namespaces.NamespaceConfig{
		UTS:    true,
		PID:    true,
		Mount:  true,
		IPC:    true,
		Net:    true,
		RootFS: "/path/to/rootfs",
	}

	nsm := namespaces.NewNameSpacesManager(nsConfig)

	// 启动子进程
	if err := nsm.CreateChildProcess(command, args); err != nil {
		return err
	}

	// 等待子进程退出
	return nsm.Wait()
}

// 如果需要编译，使用此函数
func (sb *Sandbox) Compile() {

}

// 标准判题接口
func (sb *Sandbox) Judge() *models.OutputResult {

	return nil
}

// 清理沙盒资源(cgroups)
func (sb *Sandbox) Close() {

}
