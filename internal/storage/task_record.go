package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// TaskRecord 持久化的下载任务历史记录。
// 时间字段在数据库中以 RFC3339 格式存储为 TEXT。
type TaskRecord struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	LayerType string    `json:"layerType"`
	Status    string    `json:"status"`
	Progress  float64   `json:"progress"`
	Current   int64     `json:"current"`
	Total     int64     `json:"total"`
	OutputDir string    `json:"outputDir"`
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
	ErrorMsg  string    `json:"errorMsg"`
}

// SaveTaskRecord 写入或更新一条 TaskRecord（upsert）。
// 写入后自动调用 TrimTaskRecords(500) 保持记录上限。
// 若 ds.readOnly 为 true，直接返回错误。
// 需求：1.1、1.3、5.1、5.2
func (ds *DataStore) SaveTaskRecord(record TaskRecord) error {
	if ds.readOnly {
		return fmt.Errorf("DataStore 处于只读模式，无法写入 TaskRecord")
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

	tx, err := ds.db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}

	startTimeStr := record.StartTime.UTC().Format(time.RFC3339)
	endTimeStr := record.EndTime.UTC().Format(time.RFC3339)

	_, err = tx.Exec(
		`INSERT OR REPLACE INTO task_records
			(id, name, layer_type, status, progress, current, total, output_dir, start_time, end_time, error_msg)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		record.ID,
		record.Name,
		record.LayerType,
		record.Status,
		record.Progress,
		record.Current,
		record.Total,
		record.OutputDir,
		startTimeStr,
		endTimeStr,
		record.ErrorMsg,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("写入 TaskRecord 失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("提交事务失败: %w", err)
	}

	// 写入成功后自动裁剪，保持记录上限 500 条（需求 1.5）
	// 此处已持有 mu.Lock()，调用不加锁的内部版本避免死锁
	return ds.trimTaskRecordsLocked(500)
}

// LoadAllTaskRecords 加载所有 TaskRecord，按 start_time 降序排列。
// 需求：1.2、1.3
func (ds *DataStore) LoadAllTaskRecords() ([]TaskRecord, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	rows, err := ds.db.Query(
		`SELECT id, name, layer_type, status, progress, current, total, output_dir, start_time, end_time, error_msg
		FROM task_records
		ORDER BY start_time DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("查询 TaskRecord 失败: %w", err)
	}
	defer rows.Close()

	var records []TaskRecord
	for rows.Next() {
		var r TaskRecord
		var startTimeStr, endTimeStr string

		if err := rows.Scan(
			&r.ID,
			&r.Name,
			&r.LayerType,
			&r.Status,
			&r.Progress,
			&r.Current,
			&r.Total,
			&r.OutputDir,
			&startTimeStr,
			&endTimeStr,
			&r.ErrorMsg,
		); err != nil {
			return nil, fmt.Errorf("扫描 TaskRecord 行失败: %w", err)
		}

		// 反序列化时间字段（RFC3339）
		r.StartTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			return nil, fmt.Errorf("解析 start_time 失败 (%s): %w", startTimeStr, err)
		}

		if endTimeStr != "" {
			r.EndTime, err = time.Parse(time.RFC3339, endTimeStr)
			if err != nil {
				return nil, fmt.Errorf("解析 end_time 失败 (%s): %w", endTimeStr, err)
			}
		}

		records = append(records, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历 TaskRecord 行失败: %w", err)
	}

	return records, nil
}

// DeleteTaskRecords 按 ID 列表批量删除 TaskRecord。
// 若 ids 为空直接返回 nil。
// 若 ds.readOnly 为 true，直接返回错误。
// 需求：1.4、5.1、5.2
func (ds *DataStore) DeleteTaskRecords(ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	if ds.readOnly {
		return fmt.Errorf("DataStore 处于只读模式，无法删除 TaskRecord")
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

	tx, err := ds.db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}

	// 构造 IN 子句占位符
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(
		"DELETE FROM task_records WHERE id IN (%s)",
		strings.Join(placeholders, ", "),
	)

	if _, err := tx.Exec(query, args...); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("批量删除 TaskRecord 失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// TrimTaskRecords 删除最旧的记录，保持总数不超过 maxRecords。
// 若当前记录数 <= maxRecords，直接返回 nil。
// 若 ds.readOnly 为 true，直接返回错误。
// 需求：1.5、5.1、5.2
func (ds *DataStore) TrimTaskRecords(maxRecords int) error {
	if ds.readOnly {
		return fmt.Errorf("DataStore 处于只读模式，无法裁剪 TaskRecord")
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

	return ds.trimTaskRecordsLocked(maxRecords)
}

// trimTaskRecordsLocked 是 TrimTaskRecords 的内部实现，调用方必须已持有 mu.Lock()。
// 删除最旧的记录，保持总数不超过 maxRecords。
func (ds *DataStore) trimTaskRecordsLocked(maxRecords int) error {
	// 查询当前总数
	var count int
	row := ds.db.QueryRow("SELECT COUNT(*) FROM task_records")
	if err := row.Scan(&count); err != nil {
		return fmt.Errorf("查询 TaskRecord 总数失败: %w", err)
	}

	if count <= maxRecords {
		return nil
	}

	// 需要删除的数量
	deleteCount := count - maxRecords

	tx, err := ds.db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}

	// 删除最旧的记录（按 start_time ASC 取最旧的 deleteCount 条）
	_, err = tx.Exec(
		`DELETE FROM task_records
		WHERE id IN (
			SELECT id FROM task_records
			ORDER BY start_time ASC
			LIMIT ?
		)`,
		deleteCount,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("裁剪 TaskRecord 失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// scanTaskRecord 从 sql.Row 扫描单条 TaskRecord（内部辅助函数）
func scanTaskRecord(row *sql.Row) (TaskRecord, error) {
	var r TaskRecord
	var startTimeStr, endTimeStr string

	if err := row.Scan(
		&r.ID,
		&r.Name,
		&r.LayerType,
		&r.Status,
		&r.Progress,
		&r.Current,
		&r.Total,
		&r.OutputDir,
		&startTimeStr,
		&endTimeStr,
		&r.ErrorMsg,
	); err != nil {
		return TaskRecord{}, err
	}

	var err error
	r.StartTime, err = time.Parse(time.RFC3339, startTimeStr)
	if err != nil {
		return TaskRecord{}, fmt.Errorf("解析 start_time 失败: %w", err)
	}

	if endTimeStr != "" {
		r.EndTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			return TaskRecord{}, fmt.Errorf("解析 end_time 失败: %w", err)
		}
	}

	return r, nil
}
