// Package storage 负责瓦片的持久化存储（MBTiles 和文件系统两种方式）
package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	log "github.com/sirupsen/logrus"

	"tiler/internal/tilemap"
)

// SaveToMBTile 将瓦片写入 MBTiles 数据库
func SaveToMBTile(tile tilemap.Tile, db *sql.DB) error {
	_, err := db.Exec(
		"insert into tiles (zoom_level, tile_column, tile_row, tile_data) values (?, ?, ?, ?);",
		tile.T.Z, tile.T.X, tile.FlipY(), tile.C,
	)
	return err
}

// SaveToFiles 将瓦片保存为文件（z/x/y.ext 目录结构）
func SaveToFiles(tile tilemap.Tile, baseDir string, format string) error {
	dir := filepath.Join(baseDir, fmt.Sprintf("%d", tile.T.Z), fmt.Sprintf("%d", tile.T.X))
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	fileName := filepath.Join(dir, fmt.Sprintf("%d.%s", tile.T.Y, format))
	if err := os.WriteFile(fileName, tile.C, os.ModePerm); err != nil {
		return err
	}
	log.Debug("saved tile: ", fileName)
	return nil
}

// OptimizeConnection 优化 SQLite 连接参数（独占锁 + DELETE 日志模式）
func OptimizeConnection(db *sql.DB) error {
	if _, err := db.Exec("PRAGMA locking_mode=EXCLUSIVE"); err != nil {
		return err
	}
	if _, err := db.Exec("PRAGMA journal_mode=DELETE"); err != nil {
		return err
	}
	return nil
}

// OptimizeDatabase 对 SQLite 数据库执行 ANALYZE 和 VACUUM
func OptimizeDatabase(db *sql.DB) error {
	if _, err := db.Exec("ANALYZE;"); err != nil {
		return err
	}
	if _, err := db.Exec("VACUUM;"); err != nil {
		return err
	}
	return nil
}
