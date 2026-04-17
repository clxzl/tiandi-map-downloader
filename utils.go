package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	log "github.com/sirupsen/logrus"
)

// saveToMBTile 将瓦片写入 MBTiles 数据库
func saveToMBTile(tile Tile, db *sql.DB) error {
	_, err := db.Exec(
		"insert into tiles (zoom_level, tile_column, tile_row, tile_data) values (?, ?, ?, ?);",
		tile.T.Z, tile.T.X, tile.flipY(), tile.C,
	)
	return err
}

// saveToFiles 将瓦片保存为文件（z/x/y.ext 目录结构）
func saveToFiles(tile Tile, task *Task) error {
	dir := filepath.Join(task.File, fmt.Sprintf("%d", tile.T.Z), fmt.Sprintf("%d", tile.T.X))
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	fileName := filepath.Join(dir, fmt.Sprintf("%d.%s", tile.T.Y, task.TileMap.Format))
	if err := os.WriteFile(fileName, tile.C, os.ModePerm); err != nil {
		return err
	}
	log.Debug("saved tile: ", fileName)
	return nil
}

// optimizeConnection 优化 SQLite 连接参数
func optimizeConnection(db *sql.DB) error {
	if _, err := db.Exec("PRAGMA locking_mode=EXCLUSIVE"); err != nil {
		return err
	}
	if _, err := db.Exec("PRAGMA journal_mode=DELETE"); err != nil {
		return err
	}
	return nil
}

// optimizeDatabase 对 SQLite 数据库执行 ANALYZE 和 VACUUM
func optimizeDatabase(db *sql.DB) error {
	if _, err := db.Exec("ANALYZE;"); err != nil {
		return err
	}
	if _, err := db.Exec("VACUUM;"); err != nil {
		return err
	}
	return nil
}

// loadCollection 从 GeoJSON 文件加载几何集合
func loadCollection(path string) orb.Collection {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("unable to read file %s: %v", path, err)
	}

	fc, err := geojson.UnmarshalFeatureCollection(data)
	if err != nil {
		log.Fatalf("unable to unmarshal feature collection from %s: %v", path, err)
	}

	collection := make(orb.Collection, 0, len(fc.Features))
	for _, f := range fc.Features {
		collection = append(collection, f.Geometry)
	}
	return collection
}
