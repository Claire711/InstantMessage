package conf

import (
	"NeauIM/conf"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

type RegistryConfig struct {
	Addr string `yaml:"addr"`
}

type Config struct {
	Registry RegistryConfig `yaml:"registry"`
	Gin      conf.GinConfig `yaml:"gin"`
	Log      conf.LogConfig `yaml:"log"`
	Jwt      conf.JwtConfig `yaml:"jwt"`
}

func Init() (*Config, error) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("无法获取当前文件路径")
	}
	dir := filepath.Dir(filename)
	configPath := filepath.Join(dir, "config.yaml")
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	var config Config
	if err := yaml.Unmarshal(configData, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	return &config, nil
}
