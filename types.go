package main

// 此文件保留根包级别的类型别名，方便 Wails 绑定层直接使用 internal 包的类型。
// 业务类型定义已迁移至：
//   internal/task     — DownloadRequest, DownloadTask, Manager, ProgressEvent, TileEstimate
//   internal/config   — AppConfig
//   internal/tilemap  — Tile, Layer, TileMap, Set
//   internal/storage  — 存储工具函数
//   internal/geo      — GeoJSON 工具函数

import (
	"time"

	"tiler/internal/config"
	"tiler/internal/task"
	"tiler/internal/tilemap"
)

// ── 类型别名（供根包直接引用）────────────────────────

// DownloadRequest 下载请求（前端 → 后端）
type DownloadRequest = task.DownloadRequest

// DownloadTask 下载任务状态（后端 → 前端）
type DownloadTask = task.DownloadTask

// TileEstimate 瓦片数量估算结果
type TileEstimate = task.TileEstimate

// TaskProgressEvent 任务进度事件（Wails 事件推送）
type TaskProgressEvent = task.ProgressEvent

// AppConfig 应用配置
type AppConfig = config.AppConfig

// TaskManager 任务管理器
type TaskManager = task.Manager

// Layer 下载图层
type Layer = tilemap.Layer

// TileMap 瓦片地图配置
type TileMap = tilemap.TileMap

// Tile 单个瓦片数据
type Tile = tilemap.Tile

// OutputFileInfo 输出文件信息（仅在根包使用，保留在此）
type OutputFileInfo struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	IsDir   bool      `json:"isDir"`
}
