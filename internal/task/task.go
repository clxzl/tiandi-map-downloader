// Package task 实现瓦片下载任务的执行引擎
package task

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/maptile"
	"github.com/paulmach/orb/maptile/tilecover"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"github.com/teris-io/shortid"
	pb "gopkg.in/cheggaaa/pb.v1"

	"tiler/internal/storage"
	"tiler/internal/tilemap"
)

// MBTileVersion MBTiles 规范版本号
const MBTileVersion = "1.2"

// Task 下载任务执行引擎
type Task struct {
	ID           string
	Name         string
	Description  string
	File         string
	Min          int
	Max          int
	Layers       []tilemap.Layer
	TileMap      tilemap.TileMap
	Total        int64
	Current      int64
	Bar          *pb.ProgressBar
	db           *sql.DB
	workerCount  int
	savePipeSize int
	timeDelay    int
	bufSize      int
	tileWG       sync.WaitGroup
	abort        chan struct{}
	pause        chan struct{}
	play         chan struct{}
	workers      chan maptile.Tile
	savingpipe   chan tilemap.Tile
	tileSet      tilemap.Set
	outformat    string
	// OnProgress 进度回调，由外部（如 TaskManager）注入
	OnProgress func(progress float64, message string)
}

// New 创建下载任务
func New(layers []tilemap.Layer, m tilemap.TileMap) *Task {
	if len(layers) == 0 {
		return nil
	}
	id, _ := shortid.Generate()

	t := &Task{
		ID:      id,
		Name:    m.Name,
		Layers:  layers,
		Min:     m.Min,
		Max:     m.Max,
		TileMap: m,
	}

	for i := range layers {
		if layers[i].URL == "" {
			layers[i].URL = m.URL
		}
		layers[i].Count = tilecover.CollectionCount(layers[i].Collection, maptile.Zoom(layers[i].Zoom))
		log.Printf("zoom: %d, tiles: %d\n", layers[i].Zoom, layers[i].Count)
		t.Total += layers[i].Count
	}

	t.abort = make(chan struct{})
	t.pause = make(chan struct{})
	t.play = make(chan struct{})

	t.workerCount = viper.GetInt("task.workers")
	if t.workerCount <= 0 {
		t.workerCount = 4
	}
	t.savePipeSize = viper.GetInt("task.savepipe")
	if t.savePipeSize <= 0 {
		t.savePipeSize = 1
	}
	t.timeDelay = viper.GetInt("task.timedelay")
	t.workers = make(chan maptile.Tile, t.workerCount)
	t.savingpipe = make(chan tilemap.Tile, t.savePipeSize)
	t.bufSize = viper.GetInt("task.mergebuf")
	if t.bufSize <= 0 {
		t.bufSize = 1000
	}
	t.tileSet = tilemap.Set{M: make(maptile.Set)}
	t.outformat = viper.GetString("output.format")

	return t
}

// Abort 发送中止信号
func (t *Task) Abort() {
	select {
	case t.abort <- struct{}{}:
	default:
	}
}

// Pause 发送暂停信号
func (t *Task) Pause() {
	select {
	case t.pause <- struct{}{}:
	default:
	}
}

// Play 发送恢复信号
func (t *Task) Play() {
	select {
	case t.play <- struct{}{}:
	default:
	}
}

// Bound 计算所有图层的地理范围
func (t *Task) Bound() orb.Bound {
	bound := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{-1, -1}}
	for _, layer := range t.Layers {
		for _, g := range layer.Collection {
			bound = bound.Union(g.Bound())
		}
	}
	return bound
}

// Center 计算最后一个图层的中心点
func (t *Task) Center() orb.Point {
	layer := t.Layers[len(t.Layers)-1]
	bound := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{-1, -1}}
	for _, g := range layer.Collection {
		bound = bound.Union(g.Bound())
	}
	return bound.Center()
}

// MetaItems 生成 MBTiles metadata 表内容
func (t *Task) MetaItems() map[string]string {
	b := t.Bound()
	c := t.Center()
	return map[string]string{
		"id":          t.ID,
		"name":        t.Name,
		"description": t.Description,
		"attribution": `<a href="http://www.atlasdata.cn/" target="_blank">&copy; MapCloud</a>`,
		"basename":    t.TileMap.Name,
		"format":      t.TileMap.Format,
		"type":        t.TileMap.Schema,
		"pixel_scale": strconv.Itoa(tilemap.TileSize),
		"version":     MBTileVersion,
		"bounds":      fmt.Sprintf(`%f,%f,%f,%f`, b.Left(), b.Bottom(), b.Right(), b.Top()),
		"center":      fmt.Sprintf(`%f,%f,%d`, c.X(), c.Y(), (t.Min+t.Max)/2),
		"minzoom":     strconv.Itoa(t.Min),
		"maxzoom":     strconv.Itoa(t.Max),
		"json":        t.TileMap.JSON,
	}
}

// setupMBTileTables 初始化 MBTiles SQLite 数据库
func (t *Task) setupMBTileTables() error {
	if t.File == "" {
		outdir := viper.GetString("output.directory")
		os.MkdirAll(outdir, os.ModePerm)
		t.File = filepath.Join(outdir, fmt.Sprintf("%s-z%d-%d.mbtiles", t.Name, t.Min, t.Max))
	}
	os.Remove(t.File)

	db, err := sql.Open("sqlite3", t.File)
	if err != nil {
		return err
	}
	if err = storage.OptimizeConnection(db); err != nil {
		return err
	}

	stmts := []string{
		"create table if not exists tiles (zoom_level integer, tile_column integer, tile_row integer, tile_data blob);",
		"create table if not exists metadata (name text, value text);",
		"create unique index name on metadata (name);",
		"create unique index tile_index on tiles(zoom_level, tile_column, tile_row);",
	}
	for _, stmt := range stmts {
		if _, err = db.Exec(stmt); err != nil {
			return err
		}
	}

	for name, value := range t.MetaItems() {
		if _, err = db.Exec("insert into metadata (name, value) values (?, ?)", name, value); err != nil {
			return err
		}
	}

	t.db = db
	return nil
}

// savePipe 从管道中读取瓦片并写入 MBTiles
func (t *Task) savePipe() {
	for tile := range t.savingpipe {
		if err := storage.SaveToMBTile(tile, t.db); err != nil {
			if strings.HasPrefix(err.Error(), "UNIQUE constraint failed") {
				log.Warnf("save %v tile to mbtiles db error ~ %s", tile.T, err)
			} else {
				log.Errorf("save %v tile to mbtiles db error ~ %s", tile.T, err)
			}
		}
	}
}

// saveTile 将瓦片保存到文件系统
func (t *Task) saveTile(tile tilemap.Tile) error {
	if err := storage.SaveToFiles(tile, t.File, t.TileMap.Format); err != nil {
		log.Errorf("create %v tile file error ~ %s", tile.T, err)
	}
	return nil
}

// tileFetcher 下载单个瓦片（在 goroutine 中运行）
func (t *Task) tileFetcher(mt maptile.Tile, url string) {
	start := time.Now()
	defer t.tileWG.Done()
	defer func() { <-t.workers }()

	// 替换 URL 模板变量
	tileURL := url
	// {s} 天地图子域名负载均衡，范围 0-7
	s := strconv.Itoa(int((mt.X + mt.Y) % 8))
	tileURL = strings.Replace(tileURL, "{s}", s, -1)
	tileURL = strings.Replace(tileURL, "{x}", strconv.Itoa(int(mt.X)), -1)
	tileURL = strings.Replace(tileURL, "{y}", strconv.Itoa(int(mt.Y)), -1)
	maxY := int(math.Pow(2, float64(mt.Z))) - 1
	tileURL = strings.Replace(tileURL, "{-y}", strconv.Itoa(maxY-int(mt.Y)), -1)
	tileURL = strings.Replace(tileURL, "{z}", strconv.Itoa(int(mt.Z)), -1)

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest("GET", tileURL, nil)
	if err != nil {
		log.Errorf("create request for %s failed: %v", tileURL, err)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://map.tianditu.gov.cn")

	resp, err := client.Do(req)
	if err != nil {
		log.Errorf("fetch %s failed: %v", tileURL, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Errorf("fetch %v tile error, status code: %d", tileURL, resp.StatusCode)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Errorf("read %v tile error ~ %s", mt, err)
		return
	}
	if len(body) == 0 {
		log.Warnf("nil tile %v", mt)
		return
	}

	td := tilemap.Tile{T: mt, C: body}

	// PBF 格式需要 gzip 压缩
	if t.TileMap.Format == tilemap.PBF {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err = zw.Write(body); err != nil {
			log.Fatal(err)
		}
		if err = zw.Close(); err != nil {
			log.Fatal(err)
		}
		td.C = buf.Bytes()
	}

	if t.outformat == "mbtiles" {
		t.savingpipe <- td
	} else {
		t.saveTile(td)
	}

	cost := time.Since(start).Milliseconds()
	log.Infof("tile(z:%d, x:%d, y:%d), %dms, %.2f kb, %s", mt.Z, mt.X, mt.Y, cost, float32(len(body))/1024.0, tileURL)
}

// downloadLayer 下载单个缩放级别的所有瓦片
func (t *Task) downloadLayer(layer tilemap.Layer) {
	bar := pb.New64(layer.Count).Prefix(fmt.Sprintf("Zoom %d : ", layer.Zoom)).Postfix("\n")
	bar.Start()

	tilelist := make(chan maptile.Tile, t.bufSize)
	go tilecover.CollectionChannel(layer.Collection, maptile.Zoom(layer.Zoom), tilelist)

	for tile := range tilelist {
		select {
		case t.workers <- tile:
			time.Sleep(time.Duration(t.timeDelay) * time.Millisecond)
			bar.Increment()
			t.Bar.Increment()
			t.Current++
			if t.OnProgress != nil {
				progress := float64(t.Current) / float64(t.Total) * 100
				t.OnProgress(progress, fmt.Sprintf("Downloading zoom %d: %d/%d", layer.Zoom, t.Current, t.Total))
			}
			t.tileWG.Add(1)
			go t.tileFetcher(tile, layer.URL)
		case <-t.abort:
			log.Infof("Task %s got canceled.", t.ID)
			close(tilelist)
		case <-t.pause:
			log.Infof("Task %s suspended.", t.ID)
			select {
			case <-t.play:
				log.Infof("Task %s go on.", t.ID)
			case <-t.abort:
				log.Infof("Task %s got canceled.", t.ID)
				close(tilelist)
			}
		}
	}
	t.tileWG.Wait()
	bar.FinishPrint(fmt.Sprintf("Task %s Zoom %d finished", t.ID, layer.Zoom))
}

// Download 启动下载任务（阻塞直到完成）
func (t *Task) Download() error {
	t.Bar = pb.New64(t.Total).Prefix("Task : ").Postfix("\n")
	t.Bar.Start()

	if t.outformat == "mbtiles" {
		if err := t.setupMBTileTables(); err != nil {
			return err
		}
	} else {
		if t.File == "" {
			outdir := viper.GetString("output.directory")
			t.File = outdir
		}
		os.MkdirAll(t.File, os.ModePerm)
	}

	go t.savePipe()
	for _, layer := range t.Layers {
		t.downloadLayer(layer)
	}
	t.Bar.FinishPrint(fmt.Sprintf("Task %s finished", t.ID))
	return nil
}
