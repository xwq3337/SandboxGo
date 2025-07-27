package namespaces

import (
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	MS_BIND       = 4096 // 0x1000
	MS_RDONLY     = 1    // 0x1
	MS_REMOUNT    = 32   // 0x20
	MS_SHARED     = 16   // 0x10
	MS_SLAVE      = 64   // 0x40
	MS_UNBINDABLE = 256  // 0x100
	MS_NODEV      = 4    // 0x4
	MS_NOSUID     = 2    // 0x2
)

func SetupIsolatedFS(workDir string) error {
	// 确保目录存在
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return err
	}

	// 创建内存文件系统
	if err := unix.Mount("tmpfs", workDir, 0, unsafe.Pointer(&[]byte("size=64m,mode=0755")[0])); err != nil {
		return err
	}

	// 创建必要的只读绑定挂载
	essentialDirs := []struct {
		src  string
		dest string
	}{
		{"/lib", "lib"},
		{"/lib64", "lib64"},
		{"/usr/lib", "usr/lib"},
		{"/usr/lib64", "usr/lib64"},
	}

	for _, dir := range essentialDirs {
		target := filepath.Join(workDir, dir.dest)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := unix.Mount(dir.src, target, "", MS_BIND|MS_RDONLY, ""); err != nil {
			// 忽略不存在的目录错误
			if !os.IsNotExist(err) {
				return err
			}
		}
	}

	return nil
}
