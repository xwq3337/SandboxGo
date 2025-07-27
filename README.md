# 在线评测系统（OJ）沙箱

基于Linux Namespaces、Cgroups和seccomp的安全代码执行环境，支持多种编程语言的编译和运行时资源限制。

## 功能特点
- **进程隔离**：使用PID、Mount和Network命名空间创建独立执行环境
- **资源限制**：通过Cgroups限制CPU时间和内存使用
- **系统调用过滤**：基于seccomp的系统调用白名单机制
- **多语言支持**：目前支持C++和Python3，可扩展至其他语言
- **容器化测试**：提供Docker环境确保跨平台一致性

## 环境要求
- **运行环境**：Linux内核3.10+（支持Namespaces和Cgroups）
- **开发环境**：Go 1.24+, Docker（可选，用于测试）
- **依赖库**：libseccomp-dev

## 快速开始

### 本地构建与测试
```bash
# 构建项目
make build

# 运行单个测试用例
make run TEST_CASE=cpp_test.json

# 运行所有测试用例
make test
```

### Docker容器化测试
```bash
# 构建Docker镜像
make docker-build

# 在容器中运行测试
make docker-test

# 清理Docker镜像
make docker-clean
```

## 项目结构
- `main.go`: 沙箱主程序，包含隔离环境创建和代码执行逻辑
- `Dockerfile`: 构建测试环境的Docker配置
- `Makefile`: 项目构建和测试自动化脚本
- `testcases/`: 存放JSON格式的测试用例
- `prd.md`: 项目需求文档

## 测试用例格式
测试用例为JSON格式文件，示例：
```json
{
  "submission_id": "test-cpp-1",
  "language": "cpp",
  "code": "#include <iostream>\nint main(){int a,b;std::cin>>a>>b;std::cout<<a+b<<std::endl;return 0;}",
  "time_limit": 1000,
  "memory_limit": 262144,
  "test_cases": [
    {
      "case_id": 1,
      "input": "1 2\n",
      "expected_output": "3\n"
    }
  ]
}
```

## Makefile命令说明
- `make build`: 构建沙箱可执行文件
- `make run`: 运行指定测试用例（需设置TEST_CASE变量）
- `make test`: 运行所有测试用例
- `make clean`: 清理构建产物
- `make docker-build`: 构建Docker测试镜像
- `make docker-test`: 在Docker中运行测试
- `make docker-clean`: 删除Docker镜像
- `make help`: 显示帮助信息

## 注意事项
- 沙箱功能仅在Linux系统上可用
- 运行本地测试需要root权限（sudo）
- Docker测试需要--privileged标志以支持Cgroups和Namespaces
- 添加新语言支持需更新seccomp规则和编译/执行命令