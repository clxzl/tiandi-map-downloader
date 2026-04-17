package main

import (
	"fmt"
	"sync"
	"time"
)

// DownloadRequest 下载请求
type DownloadRequest struct {
	Name      string    `json:"name"`
	URL       string    `json:"url"`       // 由后端根据 LayerType 生成，前端不传
	LayerType string    `json:"layerType"` // img_w / cia_w / vec_w / cva_w
	Format    string    `json:"format"`    // 固定 "png"（天地图）
	MinZoom   int       `json:"minZoom"`
	MaxZoom   int       `json:"maxZoom"`
	Bounds    []float64 `json:"bounds"` // [west, south, east, north]
	Workers   int       `json:"workers"`
	SavePipe  int       `json:"savePipe"`
	TimeDelay int       `json:"timeDelay"`
	Output    string    `json:"output"` // 输出目录路径
}

// DownloadTask 下载任务状态
// Status 取值：pending / running / paused / completed / failed / cancelled
type DownloadTask struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	LayerType string    `json:"layerType"`
	Status    string    `json:"status"`    // pending/running/paused/completed/failed/cancelled
	Progress  float64   `json:"progress"`
	Current   int64     `json:"current"`
	Total     int64     `json:"total"`
	Speed     float64   `json:"speed"`     // 瓦片/秒
	Message   string    `json:"message"`
	OutputDir string    `json:"outputDir"`
	Error     string    `json:"error"`
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
	task      *Task     // 内部任务对象（不序列化）
}

// TileEstimate 瓦片数量估算结果
type TileEstimate struct {
	TileCount     int64 `json:"tileCount"`
	EstimatedSize int64 `json:"estimatedSize"` // 字节，基于 20KB/瓦片
	MinZoom       int   `json:"minZoom"`
	MaxZoom       int   `json:"maxZoom"`
}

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

// OutputFileInfo 输出文件信息
type OutputFileInfo struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	IsDir   bool      `json:"isDir"`
}

// TaskProgressEvent Wails 事件推送 payload
type TaskProgressEvent struct {
	TaskID    string  `json:"taskId"`
	Name      string  `json:"name"`
	LayerType string  `json:"layerType"`
	Status    string  `json:"status"`
	Progress  float64 `json:"progress"`
	Current   int64   `json:"current"`
	Total     int64   `json:"total"`
	Speed     float64 `json:"speed"`
	Message   string  `json:"message"`
	OutputDir string  `json:"outputDir,omitempty"`
	Error     string  `json:"error,omitempty"`
}

// TaskManager 任务管理器
type TaskManager struct {
	tasks map[string]*DownloadTask
	mu    sync.RWMutex
}

// NewTaskManager 创建任务管理器
func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks: make(map[string]*DownloadTask),
	}
}

// AddTask 添加任务
func (tm *TaskManager) AddTask(id string, task *DownloadTask) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.tasks[id] = task
}

// GetTask 获取任务
func (tm *TaskManager) GetTask(id string) (*DownloadTask, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	task, ok := tm.tasks[id]
	return task, ok
}

// UpdateTask 更新任务状态
func (tm *TaskManager) UpdateTask(id string, status string, progress float64, message string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if task, ok := tm.tasks[id]; ok {
		task.Status = status
		task.Progress = progress
		task.Message = message
		if status == "completed" || status == "failed" || status == "cancelled" {
			task.EndTime = time.Now()
		}
	}
}

// GetAllTasks 获取所有任务
func (tm *TaskManager) GetAllTasks() []*DownloadTask {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	tasks := make([]*DownloadTask, 0, len(tm.tasks))
	for _, task := range tm.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// PauseTask 暂停任务
func (tm *TaskManager) PauseTask(id string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	dt, ok := tm.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	if dt.Status != "running" {
		return fmt.Errorf("task %s is not running (current status: %s)", id, dt.Status)
	}
	if dt.task != nil {
		select {
		case dt.task.pause <- struct{}{}:
		default:
		}
	}
	dt.Status = "paused"
	return nil
}

// ResumeTask 恢复任务
func (tm *TaskManager) ResumeTask(id string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	dt, ok := tm.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	if dt.Status != "paused" {
		return fmt.Errorf("task %s is not paused (current status: %s)", id, dt.Status)
	}
	if dt.task != nil {
		select {
		case dt.task.play <- struct{}{}:
		default:
		}
	}
	dt.Status = "running"
	return nil
}

// CancelTask 取消任务
func (tm *TaskManager) CancelTask(id string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	dt, ok := tm.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	if dt.Status != "running" && dt.Status != "paused" {
		return fmt.Errorf("task %s cannot be cancelled (current status: %s)", id, dt.Status)
	}
	if dt.task != nil {
		select {
		case dt.task.abort <- struct{}{}:
		default:
		}
	}
	dt.Status = "cancelled"
	dt.EndTime = time.Now()
	return nil
}

// ClearCompleted 清除已完成/已取消任务，返回清除数量
func (tm *TaskManager) ClearCompleted() int {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	count := 0
	for id, dt := range tm.tasks {
		if dt.Status == "completed" || dt.Status == "cancelled" {
			delete(tm.tasks, id)
			count++
		}
	}
	return count
}

// FilterByStatus 按状态筛选任务；status 为 "all" 时返回全部
func (tm *TaskManager) FilterByStatus(status string) []*DownloadTask {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	tasks := make([]*DownloadTask, 0)
	for _, dt := range tm.tasks {
		if status == "all" || dt.Status == status {
			tasks = append(tasks, dt)
		}
	}
	return tasks
}
