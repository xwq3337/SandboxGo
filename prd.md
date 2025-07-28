# 在线评测系统（OJ）沙箱的实现方案。
## 使用 Linux Namespaces + Cgroups + seccomp
- 进程隔离（namespaces）
- 资源限制（cgroups）
- 系统调用限制（seccomp）
- 毫秒级启动
- 最小的资源开销


## 推荐使用的库：
github.com/containerd/containerd
github.com/containerd/cgroups
golang.org/x/sys/unix

## 编译和构建：
- 使用golang构建系统
- 目标环境: Ubuntu 22.04
## 项目目录结构
```
.
├── config
│   └── config.go
|---models // input and output struct
|---|---input.go
|---|---output.go
├── sandbox
|   |── sandbox.go
│   ├── cgroups
│   │   ├── cgroups.go
│   └── seccomp
│   │   └── seccomp.go
│   ├── namespaces
│   │   ├── namespaces.go
│   └── utils
│       └── utils.go
├── sandbox_test.go
├── LICENSE
├── go.mod
├── go.sum
├── Dockerfile
├── config.toml
├── main.go
├── Makefile
├── README.md
```

## 输入格式（判题系统接收的配置）

```json
{
  "submission_id": "20250709-001",   // 提交唯一标识
  "language": "cpp",                 // 语言类型 (cpp/java/python3/go/rust/...)
  "code": "#include <iostream>...",  // 源代码
  "time_limit": 1000,                // 时间限制 (ms)
  "memory_limit": 262144,            // 内存限制 (KB, 256MB=262144KB)
  "test_cases": [
    {
        "case_id": 1,
        "input": "1 2\n",  // 输入数据
        "expected_output": "3\n"  // 期望输出
    },
    {
        "case_id": 2,
        "input": "1000000000 1000000000\n",
        "expected_output": "2000000000\n"
    }
    // 更多测试用例...
  ],
  "seccomp_profile": "cpp"           // 可选: seccomp 规则模板 (cpp/java/general)
}
```

### 关键字段说明
1. language 支持语言标识：
   - cpp/java/python3/c/golang 等，决定编译/执行命令。
2. code : 源代码，避免转义问题，支持多语言特殊字符。
3. test_cases 每个用例包含：
   - input：输入数据（模拟 stdin）
   - expected_output：期望输出（用于比对）
   - seccomp_profile（可选）:指定预设的 seccomp 规则模板，缺省时使用严格默认规则。

## 输出格式（判题结果）
```json
{
  "submission_id": "20250709-001",
  "verdict": "Accepted",           // 最终判决 (见下方状态码)
  "total_time": 45,                // 总耗时 (ms)
  "max_memory": 131072,            // 峰值内存 (KB)
  "message" : "main Line1 .. a is redeclared"
  "results": [
    {
      "case_id": 1,
      "verdict": "Accepted",       // 本测试点状态
      "time_used": 20,             // 本点耗时 (ms)
      "memory_used": 65536,        // 本点内存 (KB)
      "output": "3\n"              // 实际输出（错误时返回）
    },
    {
      "case_id": 2,
      "verdict": "Time Limit Exceeded",
      "time_used": 1000,
      "memory_used": 8192,
      "output": ""
    }
  ]
}

```
## 判决状态码 (verdict)
状态码	含义
- Accepted	通过（输出完全匹配）
- Wrong Answer	输出错误
- Time Limit Exceeded	超时（Cgroups 触发）
- Memory Limit Exceeded	内存超限（Cgroups 触发）
- Runtime Error	运行时错误（除零/段错误等）
- Restricted System Call	非法系统调用（seccomp 拦截）
- Compilation Error	编译失败（返回错误日志）
- System Error	判题系统内部错误

## 安全与隔离设计
- Namespaces
    使用 CLONE_NEWPID | CLONE_NEWNS | CLONE_NEWNET 创建隔离环境。
    挂载内存文件系统 (tmpfs) 作为工作目录，防止文件系统攻击。

- Cgroups
    cpuacct,cpuset：监控/限制 CPU 时间（防御死循环）。
    memory：限制内存使用（防御内存溢出攻击）。

- seccomp
    预定义语言相关白名单（如 C++ 允许 read/write/exit_group,Python 允许 read 等）。
    拦截危险调用：fork/execve/ptrace/socket（防止逃逸）。