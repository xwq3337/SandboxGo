// namespaces.go
package namespaces

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// NameSpacesManager 管理进程的命名空间隔离
type NameSpacesManager struct {
	config   *NamespaceConfig
	childCmd *exec.Cmd
	childPid int
	syncPipe *os.File
}

// NamespaceConfig 包含命名空间的配置选项
type NamespaceConfig struct {
	UTS    bool   // 隔离主机名和域名
	PID    bool   // 隔离进程ID
	Mount  bool   // 隔离文件系统挂载点
	IPC    bool   // 隔离System V IPC和POSIX消息队列
	Net    bool   // 隔离网络栈
	RootFS string // 新的根文件系统路径(chroot)
}

// NewNameSpacesManager 创建新的命名空间管理器
func NewNameSpacesManager(config *NamespaceConfig) *NameSpacesManager {
	return &NameSpacesManager{
		config: config,
	}
}

// CreateChildProcess 创建带有指定命名空间的子进程
func (nsm *NameSpacesManager) CreateChildProcess(command string, args []string) error {
	// 创建用于父子进程同步的管道
	parentPipe, childPipe, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("failed to create sync pipe: %w", err)
	}
	defer parentPipe.Close()

	// 创建命令
	nsm.childCmd = exec.Command(command, args...)
	nsm.childCmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: nsm.cloneFlags(),
	}

	// 设置子进程的标准IO
	nsm.childCmd.Stdin = os.Stdin
	nsm.childCmd.Stdout = os.Stdout
	nsm.childCmd.Stderr = os.Stderr

	// 传递同步管道到子进程
	nsm.childCmd.ExtraFiles = []*os.File{childPipe}
	nsm.syncPipe = parentPipe

	// 启动子进程
	if err := nsm.childCmd.Start(); err != nil {
		return fmt.Errorf("failed to start child process: %w", err)
	}
	nsm.childPid = nsm.childCmd.Process.Pid

	// 等待子进程初始化完成
	if err := nsm.waitForChild(); err != nil {
		return fmt.Errorf("child process initialization failed: %w", err)
	}

	return nil
}

// 生成命名空间的clone标志位
func (nsm *NameSpacesManager) cloneFlags() uintptr {
	var flags uintptr

	if nsm.config.UTS {
		flags |= syscall.CLONE_NEWUTS
	}
	if nsm.config.PID {
		flags |= syscall.CLONE_NEWPID
	}
	if nsm.config.Mount {
		flags |= syscall.CLONE_NEWNS
	}
	if nsm.config.IPC {
		flags |= syscall.CLONE_NEWIPC
	}
	if nsm.config.Net {
		flags |= syscall.CLONE_NEWNET
	}

	return flags
}

// 等待子进程完成初始化
func (nsm *NameSpacesManager) waitForChild() error {
	// 读取子进程发来的初始化状态
	status := make([]byte, 1)
	_, err := nsm.syncPipe.Read(status)
	if err != nil {
		return fmt.Errorf("failed to read sync status: %w", err)
	}

	if status[0] != 0 {
		return fmt.Errorf("child initialization failed with code %d", status[0])
	}

	return nil
}

// 初始化子进程环境（在子进程中调用）
func (nsm *NameSpacesManager) InitChildProcess() error {
	// 确保此函数在子进程中运行
	if nsm.childPid != 0 {
		return fmt.Errorf("InitChildProcess must be called in child process")
	}

	// 获取同步管道（文件描述符3）
	pipe := os.NewFile(3, "syncPipe")
	defer pipe.Close()

	// 设置主机名（UTS命名空间）
	if nsm.config.UTS {
		if err := syscall.Sethostname([]byte("sandbox")); err != nil {
			return notifyParent(pipe, err)
		}
	}

	// 设置新的根文件系统（Mount命名空间）
	if nsm.config.RootFS != "" {
		if err := nsm.setupRootFS(); err != nil {
			return notifyParent(pipe, err)
		}
	}

	// 挂载proc文件系统（PID命名空间）
	if nsm.config.PID {
		if err := syscall.Mount("proc", "/proc", "proc", 0, ""); err != nil {
			return notifyParent(pipe, fmt.Errorf("failed to mount proc: %w", err))
		}
	}

	// 通知父进程初始化成功
	if _, err := pipe.Write([]byte{0}); err != nil {
		return fmt.Errorf("failed to notify parent: %w", err)
	}

	return nil
}

// 设置新的根文件系统
func (nsm *NameSpacesManager) setupRootFS() error {
	// 挂载新的rootfs
	if err := syscall.Mount(nsm.config.RootFS, nsm.config.RootFS, "", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("failed to bind mount rootfs: %w", err)
	}

	// 创建必要的目录
	pivotRoot := filepath.Join(nsm.config.RootFS, ".pivot_root")
	if err := os.Mkdir(pivotRoot, 0777); err != nil && !os.IsExist(err) {
		return fmt.Errorf("failed to create pivot_root dir: %w", err)
	}

	// 切换根文件系统
	if err := syscall.PivotRoot(nsm.config.RootFS, pivotRoot); err != nil {
		return fmt.Errorf("pivot_root failed: %w", err)
	}

	// 切换到新的根目录
	if err := syscall.Chdir("/"); err != nil {
		return fmt.Errorf("chdir failed: %w", err)
	}

	// 卸载旧的根文件系统
	if err := syscall.Unmount("/.pivot_root", syscall.MNT_DETACH); err != nil {
		return fmt.Errorf("unmount pivot_root failed: %w", err)
	}

	// 删除临时目录
	if err := os.Remove("/.pivot_root"); err != nil {
		return fmt.Errorf("remove pivot_root failed: %w", err)
	}

	return nil
}

// 通知父进程初始化状态
func notifyParent(pipe *os.File, err error) error {
	code := byte(1)
	if err == nil {
		code = 0
	} else {
		fmt.Fprintf(os.Stderr, "Child init error: %v\n", err)
	}

	if _, writeErr := pipe.Write([]byte{code}); writeErr != nil {
		return fmt.Errorf("failed to notify parent: %w (original error: %v)", writeErr, err)
	}

	return err
}

// Wait 等待子进程退出并返回状态
func (nsm *NameSpacesManager) Wait() error {
	return nsm.childCmd.Wait()
}

// Cleanup 清理命名空间资源
func (nsm *NameSpacesManager) Cleanup() {
	if nsm.config.PID && nsm.childPid != 0 {
		// 强制终止命名空间内的所有进程
		syscall.Kill(-nsm.childPid, syscall.SIGKILL)
	}
}
