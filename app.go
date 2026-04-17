package main

import (
	"context"
	"fmt"
	goruntime "runtime"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/spf13/viper"
)

// TiandituToken 天地图访问令牌
const TiandituToken = "75f0434f240669f4a2df6359275146d2"

// TiandituURLTemplates 天地图图层 URL 模板映射
var TiandituURLTemplates = map[string]string{
	"img_w": "https://t{s}.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
	"cia_w": "https://t{s}.tianditu.gov.cn/DataServer?T=cia_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
	"vec_w": "https://t{s}.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
	"cva_w": "https://t{s}.tianditu.gov.cn/DataServer?T=cva_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
}

// App Wails 应用结构体
type App struct {
	ctx         context.Context
	taskManager *TaskManager
}

// NewApp 创建 App 实例
func NewApp() *App {
	return &App{
		taskManager: NewTaskManager(),
	}
}

// startup 在应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfg, _ := loadConfig()
	viper.SetDefault("task.workers", cfg.Workers)
	viper.SetDefault("output.directory", cfg.OutputDirectory)
	viper.SetDefault("task.timedelay", cfg.TimeDelay)
	viper.Set("task.workers", cfg.Workers)
	viper.Set("output.directory", cfg.OutputDirectory)
	viper.Set("task.timedelay", cfg.TimeDelay)

	// 其他默认配置
	viper.SetDefault("app.version", "v 0.3.0")
	viper.SetDefault("app.title", "Tiler Map Downloader")
	viper.SetDefault("output.format", "file")
	viper.SetDefault("task.savepipe", 1)
}

// CreateDownloadTask 创建并异步执行下载任务（Wails 前端调用）
func (a *App) CreateDownloadTask(req DownloadRequest) (string, error) {
	// 校验 LayerType
	validLayerTypes := map[string]bool{
		"img_w": true,
		"cia_w": true,
		"vec_w": true,
		"cva_w": true,
	}
	if !validLayerTypes[req.LayerType] {
		return "", fmt.Errorf("invalid layerType %q: must be one of img_w, cia_w, vec_w, cva_w", req.LayerType)
	}

	// 校验 Bounds
	if len(req.Bounds) != 4 {
		return "", fmt.Errorf("invalid bounds: expected [west, south, east, north]")
	}

	// 校验缩放级别
	if req.MinZoom > req.MaxZoom {
		return "", fmt.Errorf("minZoom (%d) cannot be greater than maxZoom (%d)", req.MinZoom, req.MaxZoom)
	}
	if req.MinZoom < 1 || req.MinZoom > 18 {
		return "", fmt.Errorf("minZoom (%d) must be between 1 and 18 for Tianditu", req.MinZoom)
	}
	if req.MaxZoom < 1 || req.MaxZoom > 18 {
		return "", fmt.Errorf("maxZoom (%d) must be between 1 and 18 for Tianditu", req.MaxZoom)
	}

	// 根据 LayerType 填充 URL
	req.URL = TiandituURLTemplates[req.LayerType]

	// 天地图影像格式
	req.Format = "jpg"

	setRequestDefaults(&req)

	// 生成任务 ID
	taskID := fmt.Sprintf("%s_%s_%d", req.Name, req.LayerType, time.Now().UnixNano())

	// 确定输出目录
	outputDir := req.Output
	if outputDir == "" {
		outputDir = "output"
	}

	dt := &DownloadTask{
		ID:        taskID,
		Name:      req.Name,
		LayerType: req.LayerType,
		Status:    "pending",
		Progress:  0,
		Message:   "Task created",
		OutputDir: outputDir,
		StartTime: time.Now(),
	}
	a.taskManager.AddTask(taskID, dt)

	go func() {
		runDownload(a.taskManager, taskID, req, func(event TaskProgressEvent) {
			runtime.EventsEmit(a.ctx, "task:progress", event)
		})
		// 任务结束后推送最终状态
		if finalTask, ok := a.taskManager.GetTask(taskID); ok {
			runtime.EventsEmit(a.ctx, "task:progress", TaskProgressEvent{
				TaskID:    taskID,
				Name:      finalTask.Name,
				LayerType: finalTask.LayerType,
				Status:    finalTask.Status,
				Progress:  finalTask.Progress,
				Message:   finalTask.Message,
				OutputDir: finalTask.OutputDir,
				Error:     finalTask.Error,
			})
		}
	}()

	return taskID, nil
}

// GetTaskStatus 获取指定任务状态（Wails 前端调用）
func (a *App) GetTaskStatus(taskID string) (*DownloadTask, error) {
	task, ok := a.taskManager.GetTask(taskID)
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	return task, nil
}

// GetAllTasks 获取所有任务列表（Wails 前端调用）
func (a *App) GetAllTasks() []*DownloadTask {
	return a.taskManager.GetAllTasks()
}

// PauseTask 暂停任务（Wails 前端调用）
func (a *App) PauseTask(taskID string) error {
	err := a.taskManager.PauseTask(taskID)
	if err == nil {
		runtime.EventsEmit(a.ctx, "task:progress", TaskProgressEvent{
			TaskID: taskID, Status: "paused",
		})
	}
	return err
}

// ResumeTask 恢复任务（Wails 前端调用）
func (a *App) ResumeTask(taskID string) error {
	err := a.taskManager.ResumeTask(taskID)
	if err == nil {
		runtime.EventsEmit(a.ctx, "task:progress", TaskProgressEvent{
			TaskID: taskID, Status: "running",
		})
	}
	return err
}

// CancelTask 取消任务（Wails 前端调用）
func (a *App) CancelTask(taskID string) error {
	err := a.taskManager.CancelTask(taskID)
	if err == nil {
		runtime.EventsEmit(a.ctx, "task:progress", TaskProgressEvent{
			TaskID: taskID, Status: "cancelled",
		})
	}
	return err
}

// ClearCompletedTasks 清除已完成/已取消任务（Wails 前端调用）
func (a *App) ClearCompletedTasks() int {
	return a.taskManager.ClearCompleted()
}

// EstimateTiles 估算瓦片数量（Wails 前端调用）
func (a *App) EstimateTiles(bounds []float64, minZoom, maxZoom int) (*TileEstimate, error) {
	return estimateTilesInternal(bounds, minZoom, maxZoom)
}

// GetConfig 获取应用配置（Wails 前端调用）
func (a *App) GetConfig() (*AppConfig, error) {
	cfg, err := loadConfig()
	if err != nil {
		c := DefaultConfig
		return &c, nil
	}
	return cfg, nil
}

// SaveConfig 保存应用配置（Wails 前端调用）
func (a *App) SaveConfig(config AppConfig) error {
	return saveConfig(config)
}

// ResetConfig 重置为默认配置（Wails 前端调用）
func (a *App) ResetConfig() error {
	return saveConfig(DefaultConfig)
}

// SelectOutputDirectory 打开目录选择对话框（Wails 前端调用）
func (a *App) SelectOutputDirectory() (string, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择输出目录",
	})
	if err != nil {
		return "", err
	}
	return dir, nil
}

// OpenDirectory 用系统文件管理器打开目录（Wails 前端调用）
func (a *App) OpenDirectory(path string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}

// GetOutputFiles 获取输出目录文件列表（Wails 前端调用）
func (a *App) GetOutputFiles() ([]*OutputFileInfo, error) {
	cfg, _ := a.GetConfig()
	outDir := cfg.OutputDirectory

	entries, err := os.ReadDir(outDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*OutputFileInfo{}, nil
		}
		return nil, err
	}

	var files []*OutputFileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		size := info.Size()
		if entry.IsDir() {
			size = dirSize(filepath.Join(outDir, entry.Name()))
		}
		files = append(files, &OutputFileInfo{
			Name:    entry.Name(),
			Path:    filepath.Join(outDir, entry.Name()),
			Size:    size,
			ModTime: info.ModTime(),
			IsDir:   entry.IsDir(),
		})
	}
	return files, nil
}

// dirSize 计算目录大小（字节）
func dirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}
