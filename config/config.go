package config

type TomlConfig struct {
	Default DefaultConfig `toml:"default"`
	App     AppConfig     `toml:"app"`
}

type DefaultConfig struct {
	DefaultCpuLimit    string `toml:"default_cpu_limit"`
	DefaultMemoryLimit string `toml:"default_memory_limit"`
	DefaultGpuLimit    string `toml:"default_gpu_limit"`
}

type AppConfig struct {
	AppName string `toml:"app_name"`
	Version string `toml:"version"`
	Port    string `toml:"port"`
}
