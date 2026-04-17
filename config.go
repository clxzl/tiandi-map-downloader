package main

import (
	"github.com/spf13/viper"
)

// loadConfig 从 conf.toml 读取配置，失败时返回 DefaultConfig
func loadConfig() (*AppConfig, error) {
	viper.SetConfigType("toml")
	viper.SetConfigFile("conf.toml")
	if err := viper.ReadInConfig(); err != nil {
		return &DefaultConfig, err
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

// saveConfig 将配置写入 conf.toml
func saveConfig(config AppConfig) error {
	viper.Set("task.workers", config.Workers)
	viper.Set("output.directory", config.OutputDirectory)
	viper.Set("task.timedelay", config.TimeDelay)
	return viper.WriteConfigAs("conf.toml")
}
