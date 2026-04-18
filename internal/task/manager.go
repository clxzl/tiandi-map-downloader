// Package task - TaskManager 负责管理所有下载任务的生命周期
package task

import (
	"fmt"
	"sync"
	"time"
)

// DownloadTask 下载任务的外部状态（用于 API 响应和事件推送）
// Status 取值：pending / running / paused / completed / failed / cancelled
type DownloadTask struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	LayerType string    `json:"layerType"`
	Status    string    `json:"status"`
	Progress  float64   `json:"progress"`
	Current   int64     `json:"current"`
	Total     int64     `json:"total"`
	Speed     float64   `json:"speed"` // 瓦片/秒
	Message   string    `json:"message"`
	OutputDir string    `json:"outputDir"`
	Error     string    `json:"error"`
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
	Inner     *Task     `json:"-"` // 内部任务引擎（不序列化）
}

// Manager 任务管理器，线程安全
type Manager struct {
	tasks map[string]*DownloadTask
	mu    sync.RWMutex
}

// NewManager 创建任务管理器
func NewManager() *Manager {
	return &Manager{
		tasks: make(map[string]*DownloadTask),
	}
}

// Add 添加任务
func (m *Manager) Add(id string, dt *DownloadTask) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks[id] = dt
}

// Get 获取任务
func (m *Manager) Get(id string) (*DownloadTask, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	dt, ok := m.tasks[id]
	return dt, ok
}

// UpdateStatus 更新任务状态、进度和消息
func (m *Manager) UpdateStatus(id, status string, progress float64, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	dt, ok := m.tasks[id]
	if !ok {
		return
	}
	dt.Status = status
	dt.Progress = progress
	dt.Message = message
	if status == "completed" || status == "failed" || status == "cancelled" {
		dt.EndTime = time.Now()
	}
}

// All 返回所有任务列表
func (m *Manager) All() []*DownloadTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]*DownloadTask, 0, len(m.tasks))
	for _, dt := range m.tasks {
		list = append(list, dt)
	}
	return list
}

// FilterByStatus 按状态筛选任务；status 为 "all" 时返回全部
func (m *Manager) FilterByStatus(status string) []*DownloadTask {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]*DownloadTask, 0)
	for _, dt := range m.tasks {
		if status == "all" || dt.Status == status {
			list = append(list, dt)
		}
	}
	return list
}

// Pause 暂停运行中的任务
func (m *Manager) Pause(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dt, ok := m.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	if dt.Status != "running" {
		return fmt.Errorf("task %s is not running (current status: %s)", id, dt.Status)
	}
	if dt.Inner != nil {
		dt.Inner.Pause()
	}
	dt.Status = "paused"
	return nil
}

// Resume 恢复暂停的任务
func (m *Manager) Resume(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dt, ok := m.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	if dt.Status != "paused" {
		return fmt.Errorf("task %s is not paused (current status: %s)", id, dt.Status)
	}
	if dt.Inner != nil {
		dt.Inner.Play()
	}
	dt.Status = "running"
	return nil
}

// Cancel 取消运行中或暂停的任务
func (m *Manager) Cancel(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dt, ok := m.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	if dt.Status != "running" && dt.Status != "paused" {
		return fmt.Errorf("task %s cannot be cancelled (current status: %s)", id, dt.Status)
	}
	if dt.Inner != nil {
		dt.Inner.Abort()
	}
	dt.Status = "cancelled"
	dt.EndTime = time.Now()
	return nil
}

// ClearCompleted 清除已完成/已取消任务，返回清除数量
func (m *Manager) ClearCompleted() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for id, dt := range m.tasks {
		if dt.Status == "completed" || dt.Status == "cancelled" {
			delete(m.tasks, id)
			count++
		}
	}
	return count
}

// ClearCompletedWithIDs 清除已完成/已取消任务，返回被清除的任务 ID 列表
func (m *Manager) ClearCompletedWithIDs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for id, dt := range m.tasks {
		if dt.Status == "completed" || dt.Status == "cancelled" {
			ids = append(ids, id)
			delete(m.tasks, id)
		}
	}
	return ids
}
