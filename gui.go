package main

import (
	"embed"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// tileProxyHandler 代理天地图瓦片请求，绕过 WebView2 的外部请求限制
// 前端请求：/proxy/tile?T=img_w&x=1&y=2&z=3
// 后端转发：https://t{s}.tianditu.gov.cn/DataServer?T=img_w&x=1&y=2&l=3&tk=TOKEN
func tileProxyHandler() http.Handler {
	client := &http.Client{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/proxy/tile") {
			http.NotFound(w, r)
			return
		}

		q := r.URL.Query()
		layerType := q.Get("T")
		x := q.Get("x")
		y := q.Get("y")
		z := q.Get("z")

		// 验证图层类型
		validLayers := map[string]bool{"img_w": true, "cia_w": true, "vec_w": true, "cva_w": true}
		if !validLayers[layerType] {
			http.Error(w, "invalid layer type", http.StatusBadRequest)
			return
		}

		// 用 x+y 取模选子域名
		var s int
		if xi, yi := 0, 0; true {
			fmt.Sscanf(x, "%d", &xi)
			fmt.Sscanf(y, "%d", &yi)
			s = (xi + yi) % 8
		}

		targetURL := fmt.Sprintf(
			"https://t%d.tianditu.gov.cn/DataServer?T=%s&x=%s&y=%s&l=%s&tk=%s",
			s, layerType, x, y, z, TiandituToken,
		)

		req, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Referer", "https://map.tianditu.gov.cn")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// 透传响应头
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	})
}

func startGUI() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "Tiler - 天地图瓦片下载器",
		Width:     1400,
		Height:    900,
		MinWidth:  1200,
		MinHeight: 800,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: tileProxyHandler(),
		},
		BackgroundColour: &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
