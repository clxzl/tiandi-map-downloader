// Package config 负责应用配置的读写
package config

import (
	"github.com/spf13/viper"
)

// AppConfig 应用配置
type AppConfig struct {
	Workers         int    `json:"workers"`
	OutputDirectory string `json:"outputDirectory"`
	TimeDelay       int    `json:"timeDelay"`
}

// DefaultConfig 内置默认配置
var DefaultConfig = AppConfig{
	Workers:         4,
	OutputDirectory: "output",
	TimeDelay:       50,
}

// Load 从 conf.toml 读取配置，失败时返回 DefaultConfig
func Load() (*AppConfig, error) {
	viper.SetConfigType("toml")
	viper.SetConfigFile("conf.toml")
	if err := viper.ReadInConfig(); err != nil {
		c := DefaultConfig
		return &c, err
	}
	cfg := &AppConfig{
		Workers:         viper.GetInt("task.workers"),
		OutputDirectory: viper.GetString("output.directory"),
		TimeDelay:       viper.GetInt("task.timedelay"),
	}
	if cfg.Workers == 0 {
		cfg.Workers = DefaultConfig.Workers
	}
	if cfg.OutputDirectory == "" {
		cfg.OutputDirectory = DefaultConfig.OutputDirectory
	}
	return cfg, nil
}

// Save 将配置写入 conf.toml
func Save(cfg AppConfig) error {
	viper.Set("task.workers", cfg.Workers)
	viper.Set("output.directory", cfg.OutputDirectory)
	viper.Set("task.timedelay", cfg.TimeDelay)
	return viper.WriteConfigAs("conf.toml")
}
