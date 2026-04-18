package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	nested "github.com/antonfisher/nested-logrus-formatter"
	_ "github.com/mattn/go-sqlite3"
	"github.com/shiena/ansicolor"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"

	"tiler/internal/geo"
	"tiler/internal/task"
	"tiler/internal/tilemap"
)

var (
	hf bool
	cf string
)

func init() {
	flag.BoolVar(&hf, "h", false, "this help")
	flag.StringVar(&cf, "c", "conf.toml", "set config `file`")
	flag.Usage = usage

	log.SetFormatter(&nested.Formatter{
		HideKeys:        true,
		ShowFullLevel:   true,
		TimestampFormat: "2006-01-02 15:04:05.000",
	})
	log.SetOutput(ansicolor.NewAnsiColorWriter(os.Stdout))
	log.SetLevel(log.DebugLevel)
}

func usage() {
	fmt.Fprintf(os.Stderr, `tiler version: tiler/v0.3.0
Usage: tiler [-h] [-c filename]

Options:
`)
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, `
Examples:
  tiler                  # GUI 模式（双击运行）
  tiler -c conf.toml     # 命令行模式下载
`)
}

func main() {
	flag.Parse()
	if hf {
		flag.Usage()
		return
	}

	// 只有用户显式传了 -c 参数才走 CLI 模式
	cfExplicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "c" {
			cfExplicit = true
		}
	})
	if cfExplicit {
		runCLI(cf)
		return
	}

	log.Info("Starting Tiler in GUI mode...")
	startGUI()
}

// initConf 从 TOML 文件初始化 viper 配置（CLI 模式使用）
func initConf(cfgFile string) {
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		log.Warnf("config file not found: %s", cfgFile)
	}
	viper.SetConfigType("toml")
	viper.SetConfigFile(cfgFile)
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		log.Warnf("failed to read config file %s: %v", viper.ConfigFileUsed(), err)
	}
	viper.SetDefault("app.version", "v 0.3.0")
	viper.SetDefault("app.title", "Tiler Map Downloader")
	viper.SetDefault("output.format", "mbtiles")
	viper.SetDefault("output.directory", "output")
	viper.SetDefault("task.workers", 4)
	viper.SetDefault("task.savepipe", 1)
	viper.SetDefault("task.timedelay", 0)
}

// runCLI 命令行模式：读取配置文件并执行下载
func runCLI(cfgFile string) {
	initConf(cfgFile)
	start := time.Now()

	tm := tilemap.TileMap{
		Name:   viper.GetString("tm.name"),
		Min:    viper.GetInt("tm.min"),
		Max:    viper.GetInt("tm.max"),
		Format: viper.GetString("tm.format"),
		Schema: viper.GetString("tm.schema"),
		JSON:   viper.GetString("tm.json"),
		URL:    viper.GetString("tm.url"),
	}

	type cfgLayer struct {
		Min     int
		Max     int
		Geojson string
		URL     string
	}
	var cfgLrs []cfgLayer
	if err := viper.UnmarshalKey("lrs", &cfgLrs); err != nil {
		log.Fatal("lrs 配置解析失败: ", err)
	}

	var layers []tilemap.Layer
	for _, lrs := range cfgLrs {
		for z := lrs.Min; z <= lrs.Max; z++ {
			c := geo.LoadCollection(lrs.Geojson)
			layers = append(layers, tilemap.Layer{
				URL:        lrs.URL,
				Zoom:       z,
				Collection: c,
			})
		}
	}

	t := task.New(layers, tm)
	if t == nil {
		log.Fatal("no layers configured")
	}
	if err := t.Download(); err != nil {
		log.Fatal("download failed: ", err)
	}

	log.Printf("%.3fs finished", time.Since(start).Seconds())
}
