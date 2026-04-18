package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"tiler/internal/config"
	"tiler/internal/storage"
	"tiler/internal/task"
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
	ctx       context.Context
	manager   *task.Manager
	dataStore *storage.DataStore
}

// NewApp 创建 App 实例
func NewApp() *App {
	return &App{
		manager: task.NewManager(),
	}
}

// startup 在应用启动时调用（由 Wails 框架调用）
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 设置 viper 默认值（使用内置默认配置）
	viper.SetDefault("task.workers", config.DefaultConfig.Workers)
	viper.SetDefault("output.directory", config.DefaultConfig.OutputDirectory)
	viper.SetDefault("task.timedelay", config.DefaultConfig.TimeDelay)
	viper.SetDefault("app.version", "v 0.3.0")
	viper.SetDefault("app.title", "Tiler Map Downloader")
	viper.SetDefault("output.format", "file")
	viper.SetDefault("task.savepipe", 1)

	// 初始化 DataStore（失败时降级运行，dataStore 保持 nil）
	ds, err := storage.InitDataStore()
	if err != nil {
		log.Warnf("DataStore 初始化失败，将在无持久化模式下运行: %v", err)
	} else {
		a.dataStore = ds

		// 从 DataStore 加载持久化配置，覆盖 viper 默认值
		if persistedCfg, err := a.dataStore.LoadAppConfig(); err != nil {
			log.Warnf("加载持久化配置失败: %v", err)
		} else {
			viper.Set("task.workers", persistedCfg.Workers)
			viper.Set("output.directory", persistedCfg.OutputDirectory)
			viper.Set("task.timedelay", persistedCfg.TimeDelay)
		}

		// 加载历史任务记录到 manager
		if records, err := a.dataStore.LoadAllTaskRecords(); err != nil {
			log.Warnf("加载历史任务记录失败: %v", err)
		} else {
			for _, r := range records {
				dt := &task.DownloadTask{
					ID:        r.ID,
					Name:      r.Name,
					LayerType: r.LayerType,
					Status:    r.Status,
					Progress:  r.Progress,
					Current:   r.Current,
					Total:     r.Total,
					OutputDir: r.OutputDir,
					StartTime: r.StartTime,
					EndTime:   r.EndTime,
					Error:     r.ErrorMsg,
				}
				a.manager.Add(r.ID, dt)
			}
		}

		// 加载用户偏好（预热缓存，忽略错误）
		if _, err := a.dataStore.LoadUserPreference(); err != nil {
			log.Warnf("加载用户偏好失败: %v", err)
		}
	}
}

// ── 任务 API ──────────────────────────────────────────

// CreateDownloadTask 创建并异步执行下载任务（Wails 前端调用）
func (a *App) CreateDownloadTask(req task.DownloadRequest) (string, error) {
	// 校验 LayerType
	validLayerTypes := map[string]bool{
		"img_w": true, "cia_w": true, "vec_w": true, "cva_w": true,
	}
	if !validLayerTypes[req.LayerType] {
		return "", fmt.Errorf("invalid layerType %q: must be one of img_w, cia_w, vec_w, cva_w", req.LayerType)
	}
	if len(req.Bounds) != 4 {
		return "", fmt.Errorf("invalid bounds: expected [west, south, east, north]")
	}
	if req.MinZoom > req.MaxZoom {
		return "", fmt.Errorf("minZoom (%d) cannot be greater than maxZoom (%d)", req.MinZoom, req.MaxZoom)
	}
	if req.MinZoom < 1 || req.MinZoom > 18 {
		return "", fmt.Errorf("minZoom (%d) must be between 1 and 18", req.MinZoom)
	}
	if req.MaxZoom < 1 || req.MaxZoom > 18 {
		return "", fmt.Errorf("maxZoom (%d) must be between 1 and 18", req.MaxZoom)
	}

	req.URL = TiandituURLTemplates[req.LayerType]
	req.Format = "jpg"
	task.SetDefaults(&req)

	taskID := fmt.Sprintf("%s_%s_%d", req.Name, req.LayerType, time.Now().UnixNano())

	// 输出目录：<根目录>/<任务名_时间>/<图层类型>
	// 任务名已由前端在批次创建时附加时间戳，同批次多图层共享同一父目录
	baseDir := req.Output
	if baseDir == "" {
		baseDir = "output"
	}
	outputDir := filepath.Join(baseDir, req.Name, req.LayerType)
	req.Output = outputDir

	dt := &task.DownloadTask{
		ID:        taskID,
		Name:      req.Name,
		LayerType: req.LayerType,
		Status:    "pending",
		Progress:  0,
		Message:   "Task created",
		OutputDir: outputDir,
		StartTime: time.Now(),
	}
	a.manager.Add(taskID, dt)

	// 用户偏好已由前端实时保存，此处无需重复写入

	go func() {
		task.Run(a.manager, taskID, req, func(event task.ProgressEvent) {
			runtime.EventsEmit(a.ctx, "task:progress", event)
		}, a.dataStore)
		// 任务结束后推送最终状态
		if finalTask, ok := a.manager.Get(taskID); ok {
			runtime.EventsEmit(a.ctx, "task:progress", task.ProgressEvent{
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
func (a *App) GetTaskStatus(taskID string) (*task.DownloadTask, error) {
	dt, ok := a.manager.Get(taskID)
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	return dt, nil
}

// GetAllTasks 获取所有任务列表（Wails 前端调用）
func (a *App) GetAllTasks() []*task.DownloadTask {
	return a.manager.All()
}

// PauseTask 暂停任务（Wails 前端调用）
func (a *App) PauseTask(taskID string) error {
	err := a.manager.Pause(taskID)
	if err == nil {
		runtime.EventsEmit(a.ctx, "task:progress", task.ProgressEvent{
			TaskID: taskID, Status: "paused",
		})
	}
	return err
}

// ResumeTask 恢复任务（Wails 前端调用）
func (a *App) ResumeTask(taskID string) error {
	err := a.manager.Resume(taskID)
	if err == nil {
		runtime.EventsEmit(a.ctx, "task:progress", task.ProgressEvent{
			TaskID: taskID, Status: "running",
		})
	}
	return err
}

// CancelTask 取消任务（Wails 前端调用）
func (a *App) CancelTask(taskID string) error {
	err := a.manager.Cancel(taskID)
	if err == nil {
		runtime.EventsEmit(a.ctx, "task:progress", task.ProgressEvent{
			TaskID: taskID, Status: "cancelled",
		})
	}
	return err
}

// ClearCompletedTasks 清除已完成/已取消任务（Wails 前端调用）
func (a *App) ClearCompletedTasks() int {
	clearedIDs := a.manager.ClearCompletedWithIDs()
	if a.dataStore != nil && len(clearedIDs) > 0 {
		if err := a.dataStore.DeleteTaskRecords(clearedIDs); err != nil {
			log.Warnf("从 DataStore 删除已清除任务记录失败: %v", err)
		}
	}
	return len(clearedIDs)
}

// EstimateTiles 估算瓦片数量（Wails 前端调用）
func (a *App) EstimateTiles(bounds []float64, minZoom, maxZoom int) (*task.TileEstimate, error) {
	return task.EstimateTiles(bounds, minZoom, maxZoom)
}

// ── 配置 API ──────────────────────────────────────────

// GetConfig 获取应用配置（Wails 前端调用）
// 优先从 DataStore 读取，DataStore 不可用时返回内置默认配置
func (a *App) GetConfig() (*config.AppConfig, error) {
	if a.dataStore != nil {
		cfg, err := a.dataStore.LoadAppConfig()
		if err != nil {
			log.Warnf("从 DataStore 读取配置失败，使用默认配置: %v", err)
		} else {
			return &cfg, nil
		}
	}
	c := config.DefaultConfig
	return &c, nil
}

// SaveConfig 保存应用配置（Wails 前端调用）
// 配置只写入 DataStore，不再依赖 conf.toml
func (a *App) SaveConfig(cfg config.AppConfig) error {
	if a.dataStore == nil {
		return fmt.Errorf("DataStore 不可用，无法保存配置")
	}
	if err := a.dataStore.SaveAppConfig(cfg); err != nil {
		return fmt.Errorf("保存配置失败: %w", err)
	}
	// 同步更新 viper，供下载任务使用
	viper.Set("task.workers", cfg.Workers)
	viper.Set("output.directory", cfg.OutputDirectory)
	viper.Set("task.timedelay", cfg.TimeDelay)
	return nil
}

// ResetConfig 重置为默认配置（Wails 前端调用）
func (a *App) ResetConfig() error {
	if a.dataStore == nil {
		return fmt.Errorf("DataStore 不可用，无法重置配置")
	}
	if err := a.dataStore.SaveAppConfig(config.DefaultConfig); err != nil {
		return fmt.Errorf("重置配置失败: %w", err)
	}
	viper.Set("task.workers", config.DefaultConfig.Workers)
	viper.Set("output.directory", config.DefaultConfig.OutputDirectory)
	viper.Set("task.timedelay", config.DefaultConfig.TimeDelay)
	return nil
}

// ── 文件系统 API ──────────────────────────────────────

// SelectOutputDirectory 打开目录选择对话框（Wails 前端调用）
func (a *App) SelectOutputDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择输出目录",
	})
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

// dirSize 递归计算目录大小（字节）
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

// ── 用户偏好 API ──────────────────────────────────────

// GetUserPreference 获取用户界面偏好（Wails 前端调用）
func (a *App) GetUserPreference() (storage.UserPreference, error) {
	if a.dataStore == nil {
		return storage.DefaultUserPreference, nil
	}
	return a.dataStore.LoadUserPreference()
}

// SaveUserPreference 保存用户界面偏好（Wails 前端调用）
func (a *App) SaveUserPreference(pref storage.UserPreference) error {
	if a.dataStore == nil {
		return nil
	}
	return a.dataStore.SaveUserPreference(pref)
}
