package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/shiena/ansicolor"
	log "github.com/sirupsen/logrus"

	nested "github.com/antonfisher/nested-logrus-formatter"
	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/viper"
)

var (
	hf   bool
	cf   string
	web  bool
	port int
)

func init() {
	flag.BoolVar(&hf, "h", false, "this help")
	flag.StringVar(&cf, "c", "conf.toml", "set config `file`")
	flag.BoolVar(&web, "web", false, "start web UI server")
	flag.IntVar(&port, "port", 8080, "web server port")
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
Usage: tiler [-h] [-c filename] [-web] [-port 8080]

Options:
`)
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, `
Examples:
  tiler -c conf.toml          # 命令行模式下载
  tiler -web                  # 启动 Web UI（默认端口 8080）
  tiler -web -port 9000       # 启动 Web UI（指定端口）
`)
}

// initConf 从 TOML 文件初始化配置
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

func main() {
	flag.Parse()
	if hf {
		flag.Usage()
		return
	}

	// Web UI 模式
	if web {
		log.Info("Starting Tiler in Web UI mode...")
		StartServer(port)
		return
	}

	// 命令行模式：只有用户显式传了 -c 参数才走 CLI
	// flag.Visit 只遍历被显式设置的 flag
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

	// GUI 模式（默认，双击运行）
	log.Info("Starting Tiler in GUI mode...")
	startGUI()
}

// runCLI 命令行模式：读取配置文件并执行下载
func runCLI(cfgFile string) {
	initConf(cfgFile)
	start := time.Now()

	tm := TileMap{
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

	var layers []Layer
	for _, lrs := range cfgLrs {
		for z := lrs.Min; z <= lrs.Max; z++ {
			c := loadCollection(lrs.Geojson)
			layers = append(layers, Layer{
				URL:        lrs.URL,
				Zoom:       z,
				Collection: c,
			})
		}
	}

	task := NewTask(layers, tm)
	if task == nil {
		log.Fatal("no layers configured")
	}
	if err := task.Download(); err != nil {
		log.Fatal("download failed: ", err)
	}

	log.Printf("%.3fs finished", time.Since(start).Seconds())
}
