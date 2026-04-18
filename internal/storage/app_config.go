package storage

import (
	"fmt"
	"strconv"

	"tiler/internal/config"

	log "github.com/sirupsen/logrus"
)

// validateAndFixAppConfig 对 AppConfig 字段进行范围校验，越界字段重置为默认值并记录 Warn 日志。
// 返回修正后的 AppConfig。
func validateAndFixAppConfig(cfg config.AppConfig) config.AppConfig {
	if cfg.Workers < 1 || cfg.Workers > 32 {
		log.Warnf("AppConfig.Workers 值 %d 超出范围 [1, 32]，重置为默认值 %d", cfg.Workers, config.DefaultConfig.Workers)
		cfg.Workers = config.DefaultConfig.Workers
	}
	if cfg.TimeDelay < 0 || cfg.TimeDelay > 5000 {
		log.Warnf("AppConfig.TimeDelay 值 %d 超出范围 [0, 5000]，重置为默认值 %d", cfg.TimeDelay, config.DefaultConfig.TimeDelay)
		cfg.TimeDelay = config.DefaultConfig.TimeDelay
	}
	if cfg.OutputDirectory == "" {
		log.Warnf("AppConfig.OutputDirectory 为空，重置为默认值 %q", config.DefaultConfig.OutputDirectory)
		cfg.OutputDirectory = config.DefaultConfig.OutputDirectory
	}
	return cfg
}

// SaveAppConfig 将 AppConfig 写入 DataStore（覆盖）。
// 写入前对字段值进行范围校验，越界字段重置为默认值。
// 若 DataStore 处于只读模式，直接返回错误。
//
// 验证：需求 2.1、2.2、2.3、2.4
func (ds *DataStore) SaveAppConfig(cfg config.AppConfig) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if ds.readOnly {
		return fmt.Errorf("DataStore 处于只读模式，无法写入 AppConfig")
	}

	// 写入前校验并修正字段
	cfg = validateAndFixAppConfig(cfg)

	// 使用事务批量写入所有字段
	tx, err := ds.db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}

	kvPairs := []struct {
		key   string
		value string
	}{
		{"workers", strconv.Itoa(cfg.Workers)},
		{"time_delay", strconv.Itoa(cfg.TimeDelay)},
		{"output_directory", cfg.OutputDirectory},
	}

	for _, kv := range kvPairs {
		_, err := tx.Exec(
			`INSERT OR REPLACE INTO app_config (key, value) VALUES (?, ?)`,
			kv.key, kv.value,
		)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("写入 app_config 字段 %q 失败: %w", kv.key, err)
		}
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("提交 AppConfig 事务失败: %w", err)
	}

	return nil
}

// LoadAppConfig 从 DataStore 读取 AppConfig。
// 若表中无记录，返回 config.DefaultConfig。
// 读取后对字段值进行范围校验，越界字段重置为默认值并记录 Warn 日志。
//
// 验证：需求 2.1、2.2、2.3、2.5
func (ds *DataStore) LoadAppConfig() (config.AppConfig, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	rows, err := ds.db.Query(`SELECT key, value FROM app_config`)
	if err != nil {
		return config.DefaultConfig, fmt.Errorf("查询 app_config 失败: %w", err)
	}
	defer rows.Close()

	kvMap := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return config.DefaultConfig, fmt.Errorf("读取 app_config 行失败: %w", err)
		}
		kvMap[key] = value
	}
	if err := rows.Err(); err != nil {
		return config.DefaultConfig, fmt.Errorf("遍历 app_config 结果集失败: %w", err)
	}

	// 若表中无记录，返回默认配置
	if len(kvMap) == 0 {
		return config.DefaultConfig, nil
	}

	// 从 map 中解析各字段，缺失字段使用默认值
	cfg := config.DefaultConfig

	if v, ok := kvMap["workers"]; ok {
		n, err := strconv.Atoi(v)
		if err == nil {
			cfg.Workers = n
		} else {
			log.Warnf("解析 app_config.workers 失败 (%q)，使用默认值 %d: %v", v, config.DefaultConfig.Workers, err)
		}
	}

	if v, ok := kvMap["time_delay"]; ok {
		n, err := strconv.Atoi(v)
		if err == nil {
			cfg.TimeDelay = n
		} else {
			log.Warnf("解析 app_config.time_delay 失败 (%q)，使用默认值 %d: %v", v, config.DefaultConfig.TimeDelay, err)
		}
	}

	if v, ok := kvMap["output_directory"]; ok {
		cfg.OutputDirectory = v
	}

	// 读取后同样进行范围校验
	cfg = validateAndFixAppConfig(cfg)

	return cfg, nil
}


