package sandbox_test

import (
	"fmt"
	"os/exec"
	"pkg/models"
	"pkg/sandbox"
	"pkg/sandbox/cgroups"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Add(a, b int) int {
	return a + b
}
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	assert.Equal(t, result, 5)
}
func TestSandbox(t *testing.T) {
	input := models.GetCppTest()
	// input := models.GetPythonTest()
	sb := sandbox.NewSandbox(input)
	result, err := sb.Judge()
	if err != nil {
		fmt.Printf("Judge failed: %v\n", err)
		return
	}
	fmt.Println(result)
}
func TestCgroup(t *testing.T) {
	cgName := "sandbox-test-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	cg := cgroups.NewCgroupManager(cgName)
	defer cg.Destroy()

	if err := cg.Create(); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// 设置合理的资源限制
	if err := cg.SetLimits("100000", 50, 10); err != nil { // 50% CPU限制
		t.Fatalf("SetLimits failed: %v", err)
	}

	// 使用消耗CPU的测试命令
	cmd := exec.Command("bash", "-c", "for i in {1..1000000}; do :; done")
	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start process: %v", err)
	}
	defer cmd.Process.Kill() // 确保进程终止

	if err := cg.AddProcess(cmd.Process.Pid); err != nil {
		t.Fatalf("AddProcess failed: %v", err)
	}

	// 等待进程完成
	cmd.Wait()

	// 验证资源统计
	cpu, err := cg.GetCPUUsage()
	if err != nil {
		t.Fatalf("GetCPUUsage failed: %v", err)
	}

	mem, err := cg.GetMemoryUsage()
	if err != nil {
		t.Fatalf("GetMemoryUsage failed: %v", err)
	}

	t.Logf("CPU usage: %d ns, Memory usage: %d bytes", cpu, mem)

	// 添加合理性检查
	if cpu == 0 {
		t.Error("CPU usage should not be zero")
	}
	if int64(cpu) > 2*time.Second.Nanoseconds() { // 假设测试应在2秒内完成
		t.Errorf("Excessive CPU usage: %v", time.Duration(cpu))
	}
}
