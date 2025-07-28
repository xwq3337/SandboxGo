package sandbox

type SandboxManager struct {
	Sandbox []Sandbox     // 管理所有沙箱
	Monitor chan struct{} // 监听kill进程消息
}
