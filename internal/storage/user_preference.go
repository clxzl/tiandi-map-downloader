package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	log "github.com/sirupsen/logrus"
)

// UserPreference 用户界面偏好。
type UserPreference struct {
	// 地图视图
	Bounds [4]float64 `json:"bounds"` // [west, south, east, north]

	// 下载参数面板
	MinZoom   int      `json:"minZoom"`
	MaxZoom   int      `json:"maxZoom"`
	Layers    []string `json:"layers"`    // 选中的图层类型列表，如 ["img_w","cia_w"]
	TaskName  string   `json:"taskName"`  // 上次使用的任务名称
	Workers   int      `json:"workers"`   // 上次使用的并发数
	OutputDir string   `json:"outputDir"` // 上次使用的输出目录

	// 行政区划选择
	SelectedRegionAdcode string `json:"selectedRegionAdcode,omitempty"` // 上次选中的区划 adcode，空字符串表示无选中
}

// DefaultUserPreference 默认用户偏好（中国大陆范围）。
var DefaultUserPreference = UserPreference{
	Bounds:    [4]float64{73, 3, 136, 54},
	MinZoom:   1,
	MaxZoom:   16,
	Layers:    []string{"img_w"},
	TaskName:  "",
	Workers:   4,
	OutputDir: "output",
}

// SaveUserPreference 将 UserPreference 写入 DataStore（覆盖）。
// 若 ds.readOnly 为 true，记录 Error 日志并返回错误，不 panic。
//
// 验证：需求 3.1、3.2、3.3、3.4、3.5
func (ds *DataStore) SaveUserPreference(pref UserPreference) error {
	if ds.readOnly {
		err := fmt.Errorf("DataStore 处于只读模式，无法写入 UserPreference")
		log.Errorf("SaveUserPreference 失败: %v", err)
		return err
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

	data, err := json.Marshal(pref)
	if err != nil {
		log.Errorf("序列化 UserPreference 失败: %v", err)
		return fmt.Errorf("序列化 UserPreference 失败: %w", err)
	}

	tx, err := ds.db.Begin()
	if err != nil {
		log.Errorf("SaveUserPreference 开启事务失败: %v", err)
		return fmt.Errorf("开启事务失败: %w", err)
	}

	_, err = tx.Exec(
		`INSERT OR REPLACE INTO user_preferences (id, data) VALUES (1, ?)`,
		string(data),
	)
	if err != nil {
		_ = tx.Rollback()
		log.Errorf("写入 user_preferences 失败: %v", err)
		return fmt.Errorf("写入 user_preferences 失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		log.Errorf("提交 UserPreference 事务失败: %v", err)
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// LoadUserPreference 从 DataStore 读取 UserPreference。
// 若无记录（sql.ErrNoRows），返回 DefaultUserPreference, nil。
//
// 验证：需求 3.1、3.2、3.3、3.4、3.5
func (ds *DataStore) LoadUserPreference() (UserPreference, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var data string
	err := ds.db.QueryRow(`SELECT data FROM user_preferences WHERE id = 1`).Scan(&data)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DefaultUserPreference, nil
		}
		log.Errorf("查询 user_preferences 失败: %v", err)
		return DefaultUserPreference, fmt.Errorf("查询 user_preferences 失败: %w", err)
	}

	var pref UserPreference
	if err := json.Unmarshal([]byte(data), &pref); err != nil {
		log.Errorf("反序列化 UserPreference 失败: %v", err)
		return DefaultUserPreference, fmt.Errorf("反序列化 UserPreference 失败: %w", err)
	}

	return pref, nil
}
