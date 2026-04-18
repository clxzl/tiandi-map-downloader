// Package tilemap 定义瓦片地图相关的核心数据结构
package tilemap

import (
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/maptile"
)

// 瓦片尺寸与缩放级别常量
const (
	TileSize = 256
	ZoomMin  = 0
	ZoomMax  = 20
)

// 瓦片格式常量
const (
	GZIP string = "gzip"
	ZLIB        = "zlib"
	PNG         = "png"
	JPG         = "jpg"
	PBF         = "pbf"
	WEBP        = "webp"
)

// Tile 单个瓦片数据
type Tile struct {
	T maptile.Tile
	C []byte
}

// FlipY 将 XYZ 的 Y 坐标转换为 TMS 坐标（MBTiles 使用）
func (tile Tile) FlipY() uint32 {
	zpower := math.Pow(2.0, float64(tile.T.Z))
	return uint32(zpower) - 1 - tile.T.Y
}

// Set 线程安全的瓦片集合
type Set struct {
	sync.RWMutex
	M maptile.Set
}

// Layer 单个缩放级别的下载图层
type Layer struct {
	URL        string
	Zoom       int
	Count      int64
	Collection orb.Collection
}

// TileMap 瓦片地图配置
type TileMap struct {
	ID          int
	Name        string
	Description string
	Schema      string // "xyz" 或 "tms"
	Min         int
	Max         int
	Format      string
	JSON        string
	URL         string
	Token       string
}

// GetTileURL 根据瓦片坐标生成请求 URL
func (m TileMap) GetTileURL(t maptile.Tile) string {
	url := strings.Replace(m.URL, "{x}", strconv.Itoa(int(t.X)), -1)
	url = strings.Replace(url, "{y}", strconv.Itoa(int(t.Y)), -1)
	url = strings.Replace(url, "{z}", strconv.Itoa(int(t.Z)), -1)
	return url
}
