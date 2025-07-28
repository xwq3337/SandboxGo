package seccomp

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/unix"
)

// BPFProgram 封装 BPF 程序
type BPFProgram struct {
	Program []uint16
}

// NewBPFProgram 创建空 BPF 程序
func NewBPFProgram() *BPFProgram {
	return &BPFProgram{Program: []uint16{}}
}

// Load 加载 Seccomp 过滤器
func (b *BPFProgram) Load() error {
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("prctl PR_SET_NO_NEW_PRIVS failed: %w", err)
	}

	// 转换为 C 指针
	progPtr := (*[1 << 28]uint16)(unsafe.Pointer(&b.Program[0]))[:len(b.Program):len(b.Program)]

	// 调用 prctl 加载过滤器
	_, _, errno := unix.RawSyscall(
		unix.SYS_PRCTL,
		unix.PR_SET_SECCOMP,
		unix.SECCOMP_MODE_FILTER,
		uintptr(unsafe.Pointer(&progPtr[0])),
	)
	if errno != 0 {
		return fmt.Errorf("prctl PR_SET_SECCOMP failed: %v", errno)
	}
	return nil
}

// DefaultSandbox 创建默认沙箱规则
// 生成允许 read/write 的 BPF 程序
func DefaultSandbox() *BPFProgram {
	filter := NewBPFProgram()
	filter.Program = append(filter.Program,
		// 允许 read
		0x20, 0x00, 0x00, 0x00, // LD arg0
		0x35, 0x00, 0x00, 0x05, // JGE 5 (跳过 KILL)
		0x15, 0x00, 0x00, 0x00, // JEQ 0 (read) → ALLOW
		// 允许 write
		0x20, 0x00, 0x00, 0x00, // LD arg0
		0x35, 0x00, 0x00, 0x04, // JGE 4 (跳过 KILL)
		0x15, 0x00, 0x00, 0x01, // JEQ 1 (write) → ALLOW
		// 默认 KILL
		0x06, 0x00, 0x00, 0x70, // RET KILL (0x70000000)
	)
	return filter
}

// BlockSyscall 阻止指定系统调用
// 动态添加规则（示例：阻止 openat）
func (b *BPFProgram) BlockSyscall(syscallNr int) {
	b.Program = append(b.Program,
		0x20, 0x00, 0x00, 0x00, // LD arg0
		0x35, 0x00, 0x00, 0x05, // JGE 5 (跳过 KILL)
		0x15, 0x00, 0x00, 0x02, // JEQ syscallNr → KILL
		0x06, 0x00, 0x00, 0x70, // RET KILL
	)
}

/*
func main() {
    filter := seccomp.DefaultSandbox()
    filter.BlockSyscall(syscall.SYS_EXECVE) // 阻止 execve

    if err := filter.Load(); err != nil {
        panic(err)
    }

    // 后续代码受 Seccomp 保护
    syscall.Write(1, []byte("Hello, Seccomp!"))
}
*/
