package seccomp

import (
	"strings"
	"syscall"

	seccomp "github.com/seccomp/libseccomp-golang"
)

// 系统调用白名单映射
var profileRules = map[string][]string{
	"general": {
		"read", "write", "close", "fstat",
		"lseek", "mmap", "mprotect", "munmap",
		"brk", "rt_sigaction", "rt_sigprocmask",
		"exit_group", "arch_prctl",
	},
	"cpp": {
		"futex", "getpid", "clock_gettime", "getrandom",
		"newfstatat", "pread64", "writev",
	},
	"python": {
		"ioctl", "getdents", "statx", "getcwd",
		"faccessat", "openat", "readlinkat", "prlimit64",
	},
	"java": {
		"clone", "prlimit64", "gettid", "set_tid_address",
		"set_robust_list", "futex", "epoll_wait",
	},
}

func CreateProfile(profile string) (*seccomp.ScmpFilter, error) {
	// 使用默认动作：终止进程
	filter, err := seccomp.NewFilter(seccomp.ActKillProcess)
	if err != nil {
		return nil, err
	}

	// 获取规则集，如果未定义则使用general
	rules, ok := profileRules[strings.ToLower(profile)]
	if !ok {
		rules = profileRules["general"]
	}

	// 添加允许的系统调用
	for _, call := range rules {
		syscall, err := seccomp.GetSyscallFromName(call)
		if err == nil {
			filter.AddRule(syscall, seccomp.ActAllow)
		}
	}

	// 特殊处理execve - 返回权限错误
	execveSyscall, _ := seccomp.GetSyscallFromName("execve")
	filter.AddRule(execveSyscall, seccomp.ActErrno.SetReturnCode(int16(syscall.EPERM)))

	// 加载过滤器
	return filter, filter.Load()
}
