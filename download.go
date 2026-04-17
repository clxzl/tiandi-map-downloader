package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// buildLayersFromRequest 根据下载请求构建图层列表，并生成临时 GeoJSON 文件
// 返回图层列表、临时文件路径和错误
func buildLayersFromRequest(req DownloadRequest, taskID string) ([]Layer, string, error) {
	// 创建临时 GeoJSON 文件（矩形边界）
	os.MkdirAll("temp", 0755)
	geojsonPath := filepath.Join("temp", fmt.Sprintf("%s.geojson", taskID))

	geojson := fmt.Sprintf(`{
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
	}`,
		req.Bounds[0], req.Bounds[1],
		req.Bounds[2], req.Bounds[1],
		req.Bounds[2], req.Bounds[3],
		req.Bounds[0], req.Bounds[3],
		req.Bounds[0], req.Bounds[1],
	)

	if err := os.WriteFile(geojsonPath, []byte(geojson), 0644); err != nil {
		return nil, "", fmt.Errorf("failed to create geojson: %w", err)
	}

	var layers []Layer
	for z := req.MinZoom; z <= req.MaxZoom; z++ {
		c := loadCollection(geojsonPath)
		layers = append(layers, Layer{
			URL:        req.URL,
			Zoom:       z,
			Collection: c,
		})
	}

	return layers, geojsonPath, nil
}

// applyRequestConfig 将下载请求参数写入 viper 配置
func applyRequestConfig(req DownloadRequest) {
	viper.Set("output.format", "file") // GUI 模式固定为文件夹输出
	outDir := req.Output
	if outDir == "" {
		outDir = "output"
	}
	viper.Set("output.directory", outDir)
	viper.Set("task.workers", req.Workers)
	viper.Set("task.savepipe", req.SavePipe)
	viper.Set("task.timedelay", req.TimeDelay)
}

// setRequestDefaults 为下载请求填充默认值
func setRequestDefaults(req *DownloadRequest) {
	if req.Format == "" {
		req.Format = "jpg" // 天地图默认 jpg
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

// newTaskID 生成唯一任务 ID
func newTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

// runDownload 执行实际下载，供 app.go 和 server.go 共用
// onProgress 为可选的进度回调，用于向外部（如 Wails 事件）推送进度
func runDownload(tm *TaskManager, taskID string, req DownloadRequest, onProgress func(TaskProgressEvent)) {
	tm.UpdateTask(taskID, "running", 0, "Starting download...")

	layers, geojsonPath, err := buildLayersFromRequest(req, taskID)
	if err != nil {
		tm.UpdateTask(taskID, "failed", 0, err.Error())
		return
	}
	defer os.Remove(geojsonPath)

	applyRequestConfig(req)

	tileMap := TileMap{
		Name:   req.Name,
		Min:    req.MinZoom,
		Max:    req.MaxZoom,
		Format: req.Format,
		Schema: "xyz",
		URL:    req.URL,
	}

	task := NewTask(layers, tileMap)
	if task == nil {
		tm.UpdateTask(taskID, "failed", 0, "Failed to create task: no layers")
		return
	}

	// 保存内部任务引用
	if dt, ok := tm.GetTask(taskID); ok {
		dt.task = task
	}

	task.OnProgress = func(progress float64, message string) {
		tm.UpdateTask(taskID, "running", progress, message)
		if onProgress != nil {
			if dt, ok := tm.GetTask(taskID); ok {
				onProgress(TaskProgressEvent{
					TaskID:    taskID,
					Name:      dt.Name,
					LayerType: dt.LayerType,
					Status:    "running",
					Progress:  progress,
					Current:   dt.task.Current,
					Total:     dt.task.Total,
					Message:   message,
					OutputDir: dt.OutputDir,
				})
			}
		}
	}

	tm.UpdateTask(taskID, "running", 0, "Downloading tiles...")

	if err := task.Download(); err != nil {
		tm.UpdateTask(taskID, "failed", 0, fmt.Sprintf("Download failed: %v", err))
		return
	}

	tm.UpdateTask(taskID, "completed", 100, "Download completed successfully")
}

// estimateTilesInternal 根据边界和缩放级别估算瓦片数量
// 使用标准 XYZ 瓦片坐标公式直接计算，不依赖 GeoJSON/tilecover
func estimateTilesInternal(bounds []float64, minZoom, maxZoom int) (*TileEstimate, error) {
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

	west  := bounds[0]
	south := bounds[1]
	east  := bounds[2]
	north := bounds[3]

	var total int64
	for z := minZoom; z <= maxZoom; z++ {
		count := countTilesForZoom(west, south, east, north, z)
		total += count
	}

	return &TileEstimate{
		TileCount:     total,
		EstimatedSize: total * 20 * 1024,
		MinZoom:       minZoom,
		MaxZoom:       maxZoom,
	}, nil
}

// countTilesForZoom 计算指定缩放级别下矩形区域内的瓦片数量
// 使用标准 Web Mercator XYZ 瓦片坐标公式
func countTilesForZoom(west, south, east, north float64, zoom int) int64 {
	n := math.Pow(2, float64(zoom))

	// 经度 → 瓦片 X 坐标
	lon2tileX := func(lon float64) int64 {
		x := int64(math.Floor((lon + 180.0) / 360.0 * n))
		if x < 0 { x = 0 }
		if x >= int64(n) { x = int64(n) - 1 }
		return x
	}

	// 纬度 → 瓦片 Y 坐标（Web Mercator）
	lat2tileY := func(lat float64) int64 {
		latRad := lat * math.Pi / 180.0
		y := int64(math.Floor((1.0 - math.Log(math.Tan(latRad)+1.0/math.Cos(latRad))/math.Pi) / 2.0 * n))
		if y < 0 { y = 0 }
		if y >= int64(n) { y = int64(n) - 1 }
		return y
	}

	xMin := lon2tileX(west)
	xMax := lon2tileX(east)
	yMin := lat2tileY(north) // 注意：纬度越大，Y 越小
	yMax := lat2tileY(south)

	if xMax < xMin { xMin, xMax = xMax, xMin }
	if yMax < yMin { yMin, yMax = yMax, yMin }

	return (xMax - xMin + 1) * (yMax - yMin + 1)
}
