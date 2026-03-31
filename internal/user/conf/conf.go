package conf

import (
	"NeauIM/conf"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v3"
)

type ServiceConfig struct {
	Name string `yaml:"name"`
}

type RegistryConfig struct {
	Addr string `yaml:"addr"`
}

type Config struct {
	Service  ServiceConfig    `yaml:"service"`
	GRPC     conf.GRPConfig   `yaml:"grpc"`
	Registry RegistryConfig   `yaml:"registry"`
	Mysql    conf.MysqlConfig `yaml:"mysql"`
	Redis    conf.RedisConfig `yaml:"redis"`
	Email    conf.EmailConfig `yaml:"email"`
	Jwt      conf.JwtConfig   `yaml:"jwt"`
	Log      conf.LogConfig   `yaml:"log"`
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
