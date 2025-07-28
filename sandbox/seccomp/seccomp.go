package seccomp

import (
	"fmt"
	"os"
	"runtime"

	"golang.org/x/sys/unix"
)

// SeccompFilter 管理 seccomp 规则
type SeccompFilter struct {
	defaultAction uint32
	rules         []Rule
}

// Rule 定义单个系统调用规则
type Rule struct {
	syscall int
	action  uint32
	args    []ArgRule
	comment string
}

// ArgRule 定义系统调用参数规则
type ArgRule struct {
	index    uint
	op       uint32
	value    uint64
	valueTwo uint64
}

// 定义常用动作常量
const (
	ActKill  = unix.SECCOMP_RET_KILL_PROCESS
	ActTrap  = unix.SECCOMP_RET_TRAP
	ActErrno = unix.SECCOMP_RET_ERRNO
	ActAllow = unix.SECCOMP_RET_ALLOW
)

// 定义常用参数比较操作
const (
	CmpEq = unix.SECCOMP_CMP_EQ
	CmpNe = unix.SECCOMP_CMP_NE
	CmpLt = unix.SECCOMP_CMP_LT
	CmpLe = unix.SECCOMP_CMP_LE
	CmpGe = unix.SECCOMP_CMP_GE
	CmpGt = unix.SECCOMP_CMP_GT
)

// NewSeccompFilter 创建新的 seccomp 过滤器
func NewSeccompFilter(defaultAction uint32) *SeccompFilter {
	return &SeccompFilter{
		defaultAction: defaultAction,
		rules:         make([]Rule, 0),
	}
}

// AddRule 添加系统调用规则
func (sf *SeccompFilter) AddRule(syscall int, action uint32, args []ArgRule, comment string) {
	sf.rules = append(sf.rules, Rule{
		syscall: syscall,
		action:  action,
		args:    args,
		comment: comment,
	})
}

// AllowSyscall 允许特定系统调用
func (sf *SeccompFilter) AllowSyscall(syscall int, comment string) {
	sf.AddRule(syscall, ActAllow, nil, comment)
}

// BlockSyscall 阻止特定系统调用
func (sf *SeccompFilter) BlockSyscall(syscall int, action uint32, comment string) {
	sf.AddRule(syscall, action, nil, comment)
}

// Load 加载 seccomp 规则到当前进程
func (sf *SeccompFilter) Load() error {
	// 初始化 seccomp 过滤器
	filter, err := unix.SeccompInit(sf.defaultAction)
	if err != nil {
		return fmt.Errorf("seccomp init failed: %w", err)
	}
	defer unix.SeccompRelease(filter)

	// 添加所有规则
	for _, rule := range sf.rules {
		if len(rule.args) == 0 {
			// 没有参数条件的规则
			if err := unix.SeccompRuleAdd(filter, rule.action, rule.syscall, 0); err != nil {
				return fmt.Errorf("failed to add rule for syscall %d: %w", rule.syscall, err)
			}
		} else {
			// 带参数条件的规则
			scmpArgs := make([]unix.ScmpFilterArg, len(rule.args))
			for i, arg := range rule.args {
				scmpArgs[i] = unix.ScmpFilterArg{
					Op:       arg.op,
					Index:    arg.index,
					Value:    arg.value,
					ValueTwo: arg.valueTwo,
				}
			}

			if err := unix.SeccompRuleAddArray(filter, rule.action, rule.syscall, len(rule.args), scmpArgs); err != nil {
				return fmt.Errorf("failed to add rule with args for syscall %d: %w", rule.syscall, err)
			}
		}
	}

	// 加载过滤器
	if err := unix.SeccompLoad(filter); err != nil {
		return fmt.Errorf("seccomp load failed: %w", err)
	}

	return nil
}

// DefaultSandboxFilter 创建适用于 OJ 沙箱的默认 seccomp 规则
func DefaultSandboxFilter() *SeccompFilter {
	filter := NewSeccompFilter(ActErrno)
	filter.AllowSyscall(unix.SYS_READ, "允许读取文件")
	filter.AllowSyscall(unix.SYS_WRITE, "允许写入文件")
	filter.AllowSyscall(unix.SYS_FSOPEN, "允许打开文件")
	filter.AllowSyscall(unix.SYS_CLOSE, "允许关闭文件")
	filter.AllowSyscall(unix.SYS_FSTAT, "允许获取文件状态")
	filter.AllowSyscall(unix.SYS_LSEEK, "允许文件寻址")
	filter.AllowSyscall(unix.SYS_MMAP, "允许内存映射")
	filter.AllowSyscall(unix.SYS_MPROTECT, "允许内存保护")
	filter.AllowSyscall(unix.SYS_MUNMAP, "允许取消内存映射")
	filter.AllowSyscall(unix.SYS_BRK, "允许调整堆大小")
	filter.AllowSyscall(unix.SYS_RT_SIGACTION, "允许信号处理")
	filter.AllowSyscall(unix.SYS_RT_SIGPROCMASK, "允许信号掩码操作")
	filter.AllowSyscall(unix.SYS_EXIT, "允许进程退出")
	filter.AllowSyscall(unix.SYS_EXIT_GROUP, "允许进程组退出")
	filter.AllowSyscall(unix.SYS_GETPID, "允许获取进程ID")
	filter.AllowSyscall(unix.SYS_GETPPID, "允许获取父进程ID")
	filter.AllowSyscall(unix.SYS_GETUID, "允许获取用户ID")
	filter.AllowSyscall(unix.SYS_GETGID, "允许获取组ID")
	filter.AllowSyscall(unix.SYS_GETEUID, "允许获取有效用户ID")
	filter.AllowSyscall(unix.SYS_GETEGID, "允许获取有效组ID")
	filter.AllowSyscall(unix.SYS_UNAME, "允许获取系统信息")
	filter.AllowSyscall(unix.SYS_CLOCK_GETTIME, "允许获取时间")
	filter.AllowSyscall(unix.SYS_GETTIMEOFDAY, "允许获取时间")
	filter.AllowSyscall(unix.SYS_FUTEX, "允许快速用户空间互斥锁")
	filter.AllowSyscall(unix.SYS_GETDENTS64, "允许读取目录项")
	filter.AllowSyscall(unix.SYS_GETRLIMIT, "允许获取资源限制")
	filter.AllowSyscall(unix.SYS_SET_ROBUST_LIST, "允许设置健壮列表")
	filter.AllowSyscall(unix.SYS_SET_TID_ADDRESS, "允许设置TID地址")
	filter.AllowSyscall(unix.SYS_SCHED_YIELD, "允许让出CPU")
	filter.AllowSyscall(unix.SYS_PPOLL, "允许等待文件描述符事件")
	filter.AllowSyscall(unix.SYS_RESTART_SYSCALL, "允许重启系统调用")
	// 限制文件打开模式为只读
	filter.AddRule(unix.SYS_OPEN, ActAllow, []ArgRule{
		{index: 1, op: CmpEq, value: unix.O_RDONLY | unix.O_LARGEFILE, comment: "只允许以只读模式打开文件"},
		{index: 1, op: CmpEq, value: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_LARGEFILE, comment: "允许以只读模式打开目录"},
		{index: 1, op: CmpEq, value: unix.O_RDONLY | unix.O_CLOEXEC | unix.O_LARGEFILE, comment: "允许以只读+close-on-exec模式打开文件"},
	}, "限制文件打开模式")

	// 阻止危险系统调用
	filter.BlockSyscall(unix.SYS_CLONE, ActKill, "阻止进程克隆")
	filter.BlockSyscall(unix.SYS_EXECVE, ActKill, "阻止执行程序")
	filter.BlockSyscall(unix.SYS_EXECVEAT, ActKill, "阻止在目录中执行程序")
	filter.BlockSyscall(unix.SYS_KILL, ActKill, "阻止发送信号")
	filter.BlockSyscall(unix.SYS_TKILL, ActKill, "阻止向线程发送信号")
	filter.BlockSyscall(unix.SYS_OPENAT, ActErrno, "阻止openat")
	filter.BlockSyscall(unix.SYS_PTRACE, ActKill, "阻止进程跟踪")
	filter.BlockSyscall(unix.SYS_SOCKET, ActKill, "阻止创建socket")
	filter.BlockSyscall(unix.SYS_CONNECT, ActKill, "阻止网络连接")
	filter.BlockSyscall(unix.SYS_ACCEPT, ActKill, "阻止接受连接")
	filter.BlockSyscall(unix.SYS_BIND, ActKill, "阻止绑定地址")
	filter.BlockSyscall(unix.SYS_LISTEN, ActKill, "阻止监听端口")
	filter.BlockSyscall(unix.SYS_FCHMOD, ActErrno, "阻止更改文件权限")
	filter.BlockSyscall(unix.SYS_FCHOWN, ActErrno, "阻止更改文件所有者")
	filter.BlockSyscall(unix.SYS_SETHOSTNAME, ActErrno, "阻止设置主机名")
	filter.BlockSyscall(unix.SYS_SETDOMAINNAME, ActErrno, "阻止设置域名")
	filter.BlockSyscall(unix.SYS_IOCTL, ActErrno, "阻止设备I/O控制")
	filter.BlockSyscall(unix.SYS_KEYCTL, ActKill, "阻止密钥管理")
	filter.BlockSyscall(unix.SYS_PRCTL, ActErrno, "阻止进程控制")
	filter.BlockSyscall(unix.SYS_PTRACE, ActKill, "阻止进程跟踪")
	filter.BlockSyscall(unix.SYS_CAPGET, ActErrno, "阻止获取权限")
	filter.BlockSyscall(unix.SYS_CAPSET, ActErrno, "阻止设置权限")
	filter.BlockSyscall(unix.SYS_ACCT, ActErrno, "阻止进程记账")
	filter.BlockSyscall(unix.SYS_REBOOT, ActKill, "阻止系统重启")
	filter.BlockSyscall(unix.SYS_SWAPON, ActKill, "阻止启用交换空间")
	filter.BlockSyscall(unix.SYS_SWAPOFF, ActKill, "阻止禁用交换空间")
	filter.BlockSyscall(unix.SYS_INIT_MODULE, ActKill, "阻止加载内核模块")
	filter.BlockSyscall(unix.SYS_DELETE_MODULE, ActKill, "阻止卸载内核模块")
	filter.BlockSyscall(unix.SYS_SETNS, ActKill, "阻止加入命名空间")
	filter.BlockSyscall(unix.SYS_UNSHARE, ActKill, "阻止取消共享命名空间")
	filter.BlockSyscall(unix.SYS_MOUNT, ActKill, "阻止挂载文件系统")
	filter.BlockSyscall(unix.SYS_UMOUNT2, ActKill, "阻止卸载文件系统")

	// 特殊处理：允许访问特定文件描述符的ioctl
	filter.AddRule(unix.SYS_IOCTL, ActAllow, []ArgRule{
		{index: 0, op: CmpEq, value: 0}, // "允许stdin的ioctl"
		{index: 0, op: CmpEq, value: 1}, // "允许stdout 的ioctl"
		{index: 0, op: CmpEq, value: 2}, // "允许stderr的ioctl"
	}, "限制ioctl仅用于标准文件描述符")

	return filter
}

// ApplyToChild 在子进程中应用 seccomp 规则
func ApplyToChild() error {
	// 确保在子进程中运行
	if os.Getpid() != 1 {
		return nil
	}

	// 仅支持amd64架构
	if runtime.GOARCH != "amd64" {
		return fmt.Errorf("seccomp only supported on amd64 architecture")
	}

	// 加载默认沙箱规则
	filter := DefaultSandboxFilter()
	if err := filter.Load(); err != nil {
		return fmt.Errorf("failed to load seccomp filter: %w", err)
	}

	return nil
}
