package main

import (
	"fmt"
	"path/filepath"
	"pkg/config"
	"pkg/models"
	"pkg/sandbox"
	"pkg/utils/logger"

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

	// 获取测试输入
	input := models.GetCppTest()
	// input := models.GetPythonTest()
	// 创建沙箱并判题
	sb := sandbox.NewSandbox(input)
	result, err := sb.Judge()
	if err != nil {
		fmt.Printf("Judge failed: %v\n", err)
		return
	}

	// 输出结果
	fmt.Println(result.String())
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
