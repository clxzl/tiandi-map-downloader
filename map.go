package main

import (
	"strconv"
	"strings"

	"github.com/paulmach/orb/maptile"
)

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

// getTileURL 根据瓦片坐标生成请求 URL
func (m TileMap) getTileURL(t maptile.Tile) string {
	url := strings.Replace(m.URL, "{x}", strconv.Itoa(int(t.X)), -1)
	url = strings.Replace(url, "{y}", strconv.Itoa(int(t.Y)), -1)
	url = strings.Replace(url, "{z}", strconv.Itoa(int(t.Z)), -1)
	return url
}
