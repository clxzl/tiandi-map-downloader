package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	log "github.com/sirupsen/logrus"
)

// DataStore 封装用户数据 SQLite 连接，线程安全。
// readOnly 为 true 时表示 Migration 失败后进入只读降级模式。
type DataStore struct {
	db       *sql.DB
	readOnly bool
	mu       sync.RWMutex
}

// GetDataStorePath 返回当前平台的 DataStore 文件路径。
//
// 路径规则：
//   - Windows:  %APPDATA%\tiler\tiler.db
//   - macOS:    ~/Library/Application Support/tiler/tiler.db
//   - Linux:    ~/.local/share/tiler/tiler.db
func GetDataStorePath() (string, error) {
	var userDataDir string

	switch runtime.GOOS {
	case "windows":
		// os.UserConfigDir() 在 Windows 上返回 %APPDATA%
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("获取用户数据目录失败 (Windows): %w", err)
		}
		userDataDir = dir

	case "darwin":
		// os.UserConfigDir() 在 macOS 上返回 ~/Library/Application Support
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("获取用户数据目录失败 (macOS): %w", err)
		}
		userDataDir = dir

	default:
		// Linux 及其他平台：~/.local/share
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("获取用户主目录失败 (Linux): %w", err)
		}
		userDataDir = filepath.Join(home, ".local", "share")
	}

	return filepath.Join(userDataDir, "tiler", "tiler.db"), nil
}

// migration 定义单次 Schema 升级操作。
// up 字段中每条 SQL 语句单独执行（不用分号拼接一次性执行）。
type migration struct {
	version int
	up      []string // 每个元素为一条独立的 SQL 语句
}

// migrations 按版本号升序排列，未来新版本在此追加。
var migrations = []migration{
	{
		version: 1,
		up: []string{
			// Schema 版本管理表
			`CREATE TABLE IF NOT EXISTS schema_version (
				version    INTEGER NOT NULL,
				applied_at TEXT    NOT NULL
			)`,
			// 任务历史记录表
			`CREATE TABLE IF NOT EXISTS task_records (
				id          TEXT    PRIMARY KEY,
				name        TEXT    NOT NULL,
				layer_type  TEXT    NOT NULL,
				status      TEXT    NOT NULL,
				progress    REAL    NOT NULL DEFAULT 0,
				current     INTEGER NOT NULL DEFAULT 0,
				total       INTEGER NOT NULL DEFAULT 0,
				output_dir  TEXT    NOT NULL DEFAULT '',
				start_time  TEXT    NOT NULL,
				end_time    TEXT    NOT NULL DEFAULT '',
				error_msg   TEXT    NOT NULL DEFAULT ''
			)`,
			// 任务记录按开始时间降序索引
			`CREATE INDEX IF NOT EXISTS idx_task_records_start_time ON task_records(start_time DESC)`,
			// 应用配置表（key-value）
			`CREATE TABLE IF NOT EXISTS app_config (
				key   TEXT PRIMARY KEY,
				value TEXT NOT NULL
			)`,
			// 用户界面偏好表（单行 JSON，id 固定为 1）
			`CREATE TABLE IF NOT EXISTS user_preferences (
				id   INTEGER PRIMARY KEY CHECK (id = 1),
				data TEXT    NOT NULL
			)`,
			// 插入版本记录
			`INSERT INTO schema_version (version, applied_at) VALUES (1, '` + time.Now().UTC().Format(time.RFC3339) + `')`,
		},
	},
}

// runMigrations 读取当前 schema 版本，执行所有待执行的 migration。
// 每个 migration 在独立事务中执行；失败时回滚，记录 Error 日志。
// 返回 readOnly = true 表示有 migration 失败，应进入只读降级模式。
func runMigrations(db *sql.DB) (readOnly bool) {
	// 读取当前版本（若 schema_version 表不存在则版本为 0）
	currentVersion := 0
	row := db.QueryRow("SELECT MAX(version) FROM schema_version")
	var v sql.NullInt64
	if err := row.Scan(&v); err == nil && v.Valid {
		currentVersion = int(v.Int64)
	}
	// 若查询出错（表不存在等），currentVersion 保持 0

	// 筛选待执行的 migration，按版本号升序排序
	var pending []migration
	for _, m := range migrations {
		if m.version > currentVersion {
			pending = append(pending, m)
		}
	}
	sort.Slice(pending, func(i, j int) bool {
		return pending[i].version < pending[j].version
	})

	// 逐个执行 migration
	for _, m := range pending {
		if err := runSingleMigration(db, m); err != nil {
			log.Errorf("Migration v%d 执行失败，进入只读模式: %v", m.version, err)
			return true
		}
		log.Infof("Migration v%d 执行成功", m.version)
	}

	return false
}

// runSingleMigration 在独立事务中执行单个 migration 的所有 SQL 语句。
// 失败时回滚事务并返回错误。
func runSingleMigration(db *sql.DB, m migration) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}

	for _, stmt := range m.up {
		if _, err := tx.Exec(stmt); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("执行 SQL 失败 [%s]: %w", stmt[:min(len(stmt), 60)], err)
		}
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("提交事务失败: %w", err)
	}
	return nil
}

// initDataStoreAt 在指定路径打开（或创建）SQLite 数据库，启用 WAL 模式，
// 执行 Migration，并返回 DataStore 实例。供生产代码和测试共用。
func initDataStoreAt(path string) (*DataStore, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败 (%s): %w", path, err)
	}

	// 验证连接可用
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("数据库连接验证失败 (%s): %w", path, err)
	}

	// 启用 WAL 模式（需求 5.4）
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("启用 WAL 模式失败: %w", err)
	}

	// 执行 Schema Migration（需求 4.3、4.4、4.5）
	readOnly := runMigrations(db)

	ds := &DataStore{
		db:       db,
		readOnly: readOnly,
	}

	log.Debugf("DataStore 已初始化：%s（只读模式：%v）", path, readOnly)
	return ds, nil
}

// InitDataStore 初始化 DataStore：获取平台路径、创建目录、打开数据库。
// 这是对外公开的入口函数（需求 4.1、4.2）。
func InitDataStore() (*DataStore, error) {
	path, err := GetDataStorePath()
	if err != nil {
		return nil, fmt.Errorf("获取 DataStore 路径失败: %w", err)
	}

	// 确保目录存在（需求 4.1）
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("创建 DataStore 目录失败 (%s): %w", dir, err)
	}

	return initDataStoreAt(path)
}

// Close 关闭数据库连接。
func (ds *DataStore) Close() error {
	if ds == nil || ds.db == nil {
		return nil
	}
	return ds.db.Close()
}

// IsReadOnly 返回 DataStore 是否处于只读降级模式。
// 只读模式在 Migration 失败时由 runMigrations 设置（任务 2 实现）。
func (ds *DataStore) IsReadOnly() bool {
	if ds == nil {
		return true
	}
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.readOnly
}
