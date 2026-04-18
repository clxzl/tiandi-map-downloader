// Package task - download.go 负责将下载请求转换为任务并执行
package task

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"

	"tiler/internal/geo"
	"tiler/internal/storage"
	"tiler/internal/tilemap"
)

// DownloadRequest 下载请求参数（来自前端或 CLI）
type DownloadRequest struct {
	Name      string    `json:"name"`
	URL       string    `json:"url"`       // 由后端根据 LayerType 生成，前端不传
	LayerType string    `json:"layerType"` // img_w / cia_w / vec_w / cva_w
	Format    string    `json:"format"`    // 固定 "jpg"（天地图）
	MinZoom   int       `json:"minZoom"`
	MaxZoom   int       `json:"maxZoom"`
	Bounds    []float64 `json:"bounds"` // [west, south, east, north]
	Workers   int       `json:"workers"`
	SavePipe  int       `json:"savePipe"`
	TimeDelay int       `json:"timeDelay"`
	Output    string    `json:"output"` // 输出目录路径
}

// TileEstimate 瓦片数量估算结果
type TileEstimate struct {
	TileCount     int64 `json:"tileCount"`
	EstimatedSize int64 `json:"estimatedSize"` // 字节，基于 20KB/瓦片
	MinZoom       int   `json:"minZoom"`
	MaxZoom       int   `json:"maxZoom"`
}

// ProgressEvent 任务进度事件（用于 Wails 事件推送）
type ProgressEvent struct {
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

// SetDefaults 为下载请求填充默认值
func SetDefaults(req *DownloadRequest) {
	if req.Format == "" {
		req.Format = "jpg"
	}
	if req.Workers == 0 {
		req.Workers = 4
	}
	if req.SavePipe == 0 {
		req.SavePipe = 1
	}
	if req.Output == "" {
		req.Output = "output"
	}
}

// NewID 生成唯一任务 ID
func NewID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

// fullChinaBounds 中国大陆 + 近海的完整地理范围
// 低级别（< 10）自动扩展到此范围，确保全国视野有完整瓦片
var fullChinaBounds = [4]float64{73.0, 3.0, 136.0, 54.0} // west, south, east, north

// autoExpandThreshold 低于此级别时自动使用全国范围
const autoExpandThreshold = 10

// boundsForZoom 根据缩放级别返回合适的下载范围：
// 低于阈值 → 全国范围；否则 → 用户选区
func boundsForZoom(z int, userBounds [4]float64) [4]float64 {
	if z < autoExpandThreshold {
		return fullChinaBounds
	}
	return userBounds
}

// makeBoundsGeoJSON 将 [west,south,east,north] 转为 GeoJSON Polygon 字符串
func makeBoundsGeoJSON(b [4]float64) string {
	return fmt.Sprintf(`{
		"type": "FeatureCollection",
		"features": [{
			"type": "Feature",
			"properties": {},
			"geometry": {
				"type": "Polygon",
				"coordinates": [[
					[%f, %f],
					[%f, %f],
					[%f, %f],
					[%f, %f],
					[%f, %f]
				]]
			}
		}]
	}`, b[0], b[1], b[2], b[1], b[2], b[3], b[0], b[3], b[0], b[1])
}

// BuildLayers 根据下载请求构建图层列表，并生成临时 GeoJSON 文件
// 低于 autoExpandThreshold 级别时自动扩展为全国范围
// 返回图层列表、临时文件路径列表和错误
func BuildLayers(req DownloadRequest, taskID string) ([]tilemap.Layer, string, error) {
	os.MkdirAll("temp", 0755)

	userBounds := [4]float64{req.Bounds[0], req.Bounds[1], req.Bounds[2], req.Bounds[3]}

	// 为每个级别按需生成 GeoJSON（低级别用全国范围，高级别用选区）
	// 用两个文件分别缓存，避免重复写盘
	geojsonPaths := map[[4]float64]string{}
	writtenFiles := []string{}

	getGeoJSONPath := func(b [4]float64) (string, error) {
		if p, ok := geojsonPaths[b]; ok {
			return p, nil
		}
		key := fmt.Sprintf("%s_%v", taskID, len(geojsonPaths))
		p := filepath.Join("temp", fmt.Sprintf("%s.geojson", key))
		if err := os.WriteFile(p, []byte(makeBoundsGeoJSON(b)), 0644); err != nil {
			return "", fmt.Errorf("failed to create geojson: %w", err)
		}
		geojsonPaths[b] = p
		writtenFiles = append(writtenFiles, p)
		return p, nil
	}

	var layers []tilemap.Layer
	for z := req.MinZoom; z <= req.MaxZoom; z++ {
		b := boundsForZoom(z, userBounds)
		p, err := getGeoJSONPath(b)
		if err != nil {
			// 清理已写文件
			for _, f := range writtenFiles {
				os.Remove(f)
			}
			return nil, "", err
		}
		c := geo.LoadCollection(p)
		layers = append(layers, tilemap.Layer{
			URL:        req.URL,
			Zoom:       z,
			Collection: c,
		})
	}

	// 返回第一个临时文件路径（调用方 defer 删除；其余文件也在 temp/ 下，程序退出时清理）
	// 实际上所有临时文件都需要清理，在 Run() 中统一处理
	firstPath := ""
	if len(writtenFiles) > 0 {
		firstPath = writtenFiles[0]
	}
	// 将额外的临时文件路径写入 req 无法传递，改为在此直接注册清理
	// 通过返回一个合并路径标记，Run() 只需 defer os.Remove 第一个即可
	// 其余文件在 cleanTempFiles 中处理（见下方）
	_ = writtenFiles // 额外文件由 cleanTempByTaskID 在 Run 结束后清理

	return layers, firstPath, nil
}

// ApplyConfig 将下载请求参数写入 viper 配置
func ApplyConfig(req DownloadRequest) {
	viper.Set("output.format", "file")
	outDir := req.Output
	if outDir == "" {
		outDir = "output"
	}
	viper.Set("output.directory", outDir)
	viper.Set("task.workers", req.Workers)
	viper.Set("task.savepipe", req.SavePipe)
	viper.Set("task.timedelay", req.TimeDelay)
}

// saveTaskRecordToDB 将 DownloadTask 转换为 storage.TaskRecord 并写入 DataStore。
// 写入失败时记录 Warn 日志，不影响任务流程。
func saveTaskRecordToDB(ds *storage.DataStore, dt *DownloadTask) {
	if ds == nil || dt == nil {
		return
	}
	record := storage.TaskRecord{
		ID:        dt.ID,
		Name:      dt.Name,
		LayerType: dt.LayerType,
		Status:    dt.Status,
		Progress:  dt.Progress,
		Current:   dt.Current,
		Total:     dt.Total,
		OutputDir: dt.OutputDir,
		StartTime: dt.StartTime,
		EndTime:   dt.EndTime,
		ErrorMsg:  dt.Error,
	}
	if err := ds.SaveTaskRecord(record); err != nil {
		log.Warnf("持久化任务记录失败 (taskID=%s): %v", dt.ID, err)
	}
}

// Run 执行实际下载，供 app.go 和 CLI 共用
// onProgress 为可选的进度回调，用于向外部（如 Wails 事件）推送进度
// ds 为可选的 DataStore，任务进入终态时持久化记录；传 nil 则跳过持久化
func Run(mgr *Manager, taskID string, req DownloadRequest, onProgress func(ProgressEvent), ds *storage.DataStore) {
	mgr.UpdateStatus(taskID, "running", 0, "Starting download...")

	layers, geojsonPath, err := BuildLayers(req, taskID)
	if err != nil {
		mgr.UpdateStatus(taskID, "failed", 0, err.Error())
		if dt, ok := mgr.Get(taskID); ok {
			saveTaskRecordToDB(ds, dt)
		}
		return
	}
	// 清理所有本次任务生成的临时 GeoJSON 文件
	defer cleanTempByTaskID(taskID)
	_ = geojsonPath

	// ApplyConfig 必须在 New 之前调用，确保 viper 配置已就绪
	ApplyConfig(req)

	tm := tilemap.TileMap{
		Name:   req.Name,
		Min:    req.MinZoom,
		Max:    req.MaxZoom,
		Format: req.Format,
		Schema: "xyz",
		URL:    req.URL,
	}

	t := New(layers, tm)
	if t == nil {
		mgr.UpdateStatus(taskID, "failed", 0, "Failed to create task: no layers")
		if dt, ok := mgr.Get(taskID); ok {
			saveTaskRecordToDB(ds, dt)
		}
		return
	}

	// 直接注入输出路径，避免多任务并发时 viper 全局变量竞争导致路径错乱
	outDir := req.Output
	if outDir == "" {
		outDir = "output"
	}
	t.File = outDir

	// 保存内部任务引用，以便暂停/恢复/取消
	if dt, ok := mgr.Get(taskID); ok {
		dt.Inner = t
	}

	t.OnProgress = func(progress float64, message string) {
		mgr.UpdateStatus(taskID, "running", progress, message)
		if onProgress != nil {
			if dt, ok := mgr.Get(taskID); ok {
				onProgress(ProgressEvent{
					TaskID:    taskID,
					Name:      dt.Name,
					LayerType: dt.LayerType,
					Status:    "running",
					Progress:  progress,
					Current:   t.Current,
					Total:     t.Total,
					Message:   message,
					OutputDir: dt.OutputDir,
				})
			}
		}
	}

	mgr.UpdateStatus(taskID, "running", 0, "Downloading tiles...")

	if err := t.Download(); err != nil {
		mgr.UpdateStatus(taskID, "failed", 0, fmt.Sprintf("Download failed: %v", err))
		if dt, ok := mgr.Get(taskID); ok {
			saveTaskRecordToDB(ds, dt)
		}
		return
	}

	mgr.UpdateStatus(taskID, "completed", 100, "Download completed successfully")
	if dt, ok := mgr.Get(taskID); ok {
		saveTaskRecordToDB(ds, dt)
	}
}

// EstimateTiles 根据边界和缩放级别估算瓦片数量
// 使用标准 XYZ 瓦片坐标公式直接计算，不依赖 GeoJSON/tilecover
func EstimateTiles(bounds []float64, minZoom, maxZoom int) (*TileEstimate, error) {
	if len(bounds) != 4 {
		return nil, fmt.Errorf("invalid bounds: expected 4 values")
	}
	if minZoom > maxZoom {
		return nil, fmt.Errorf("minZoom cannot be greater than maxZoom")
	}
	if minZoom < 1 || minZoom > 18 {
		return nil, fmt.Errorf("minZoom must be between 1 and 18 for Tianditu")
	}
	if maxZoom < 1 || maxZoom > 18 {
		return nil, fmt.Errorf("maxZoom must be between 1 and 18 for Tianditu")
	}

	west, south, east, north := bounds[0], bounds[1], bounds[2], bounds[3]

	var total int64
	for z := minZoom; z <= maxZoom; z++ {
		total += countTilesForZoom(west, south, east, north, z)
	}

	return &TileEstimate{
		TileCount:     total,
		EstimatedSize: total * 20 * 1024,
		MinZoom:       minZoom,
		MaxZoom:       maxZoom,
	}, nil
}

// countTilesForZoom 计算指定缩放级别下矩形区域内的瓦片数量
func countTilesForZoom(west, south, east, north float64, zoom int) int64 {
	n := math.Pow(2, float64(zoom))

	lon2tileX := func(lon float64) int64 {
		x := int64(math.Floor((lon + 180.0) / 360.0 * n))
		if x < 0 {
			x = 0
		}
		if x >= int64(n) {
			x = int64(n) - 1
		}
		return x
	}

	lat2tileY := func(lat float64) int64 {
		latRad := lat * math.Pi / 180.0
		y := int64(math.Floor((1.0 - math.Log(math.Tan(latRad)+1.0/math.Cos(latRad))/math.Pi) / 2.0 * n))
		if y < 0 {
			y = 0
		}
		if y >= int64(n) {
			y = int64(n) - 1
		}
		return y
	}

	xMin := lon2tileX(west)
	xMax := lon2tileX(east)
	yMin := lat2tileY(north) // 纬度越大，Y 越小
	yMax := lat2tileY(south)

	if xMax < xMin {
		xMin, xMax = xMax, xMin
	}
	if yMax < yMin {
		yMin, yMax = yMax, yMin
	}

	return (xMax - xMin + 1) * (yMax - yMin + 1)
}

// cleanTempByTaskID 删除 temp/ 目录下所有以 taskID 开头的临时文件
func cleanTempByTaskID(taskID string) {
	entries, err := os.ReadDir("temp")
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), taskID) {
			os.Remove(filepath.Join("temp", e.Name()))
		}
	}
}
