//go:build linux
// +build linux

package main

import (
	"path/filepath"
	"sandbox/config"
	"sandbox/utils/logger"

	"github.com/BurntSushi/toml"
)

var Config config.TomlConfig

func main() {
	if err := logger.InitGlobalLogger(loggerConfig()); err != nil {
		panic(err)
	}
	defer logger.Sync()
	if _, err := toml.DecodeFile("config.toml", &Config); err != nil {
		logger.Debug("解析配置文件失败: ", err)
	}
	logger.Info(": 程序启动")

	// 	// 设置信号处理，防止孤儿进程
	// 	signal.Ignore(syscall.SIGCHLD)
	// 	SubmissionID := "123456"
	// 	// ...配置解析

	// 	// 创建唯一工作目录
	// 	workDir := filepath.Join("/tmp/sandbox", SubmissionID, strconv.FormatInt(time.Now().UnixNano(), 10))
	// 	defer os.RemoveAll(workDir)

	// 	// ...沙箱初始化

	// 	// 编译和执行分离
	// 	result := executeInSandbox(sb, config, workDir)

	// 	// 输出结果
	// 	outputResult(result)
	// }

	// func executeInSandbox(sb *sandbox.Sandbox, config SubmissionConfig, workDir string) *Result {
	// 	// 创建临时文件
	// 	sourceFile := filepath.Join(workDir, "program."+getExtension(config.Language))
	// 	if err := os.WriteFile(sourceFile, []byte(config.Code), 0600); err != nil {
	// 		return &Result{Verdict: "System Error", Message: "无法创建源文件"}
	// 	}

	// 	// 编译代码
	// 	executable := filepath.Join(workDir, "program")
	// 	compileCmd := buildCompileCommand(config.Language, sourceFile, executable)
	// 	if output, err := compileCmd.CombinedOutput(); err != nil {
	// 		return &Result{
	// 			Verdict: "Compilation Error",
	// 			Message: string(output),
	// 		}
	// 	}

	// // 运行测试用例
	// return runTestCases(sb, config, executable)
}

func loggerConfig() logger.Config {
	cfg := logger.Config{
		Level:      logger.DebugLevel,
		Filename:   filepath.Join("./logs", "app.log"),
		MaxSize:    100, // MB
		MaxBackups: 7,   // 保留7天
		MaxAge:     30,  // 保留30天
		Compress:   true,
		Console:    true,
	}
	return cfg
}
