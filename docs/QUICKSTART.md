# 快速入门 - 5分钟上手

## 🚀 最快开始方式：Web UI

### 1. 启动（3种方式任选其一）

**方式A：双击启动（Windows）**
```
双击 start-web.bat
```

**方式B：命令行启动**
```bash
# Windows
tiler.exe -web

# Linux/Mac
./tiler -web
```

**方式C：指定端口启动**
```bash
tiler.exe -web -port 9000
```

### 2. 打开浏览器

访问 `http://localhost:8080`

### 3. 三步下载

1. **选择地图** → 点击预设按钮（如"天地图影像"）
2. **框选区域** → 点击地图右侧矩形工具，在地图上拖动框选
3. **开始下载** → 点击"开始下载"按钮

✅ 完成！下载的文件在 `output` 目录

---

## 📋 命令行方式（适合批量/自动化）

### 1. 使用演示配置

```bash
# 下载南京市8-12级瓦片（演示用）
tiler.exe -c conf_demo.toml
```

### 2. 自定义配置

复制 `conf_demo.toml` 为 `my_config.toml`，修改：

```toml
[tm]
    name = "my-task"
    min = 10
    max = 14
    url = "你的瓦片URL"

[[lrs]]
    min = 10
    max = 14
    geojson = "./geojson/your-area.geojson"
```

运行：
```bash
tiler.exe -c my_config.toml
```

---

## 🗺️ 常用地图源

### 天地图（推荐，国内速度快）

**需要Token**：访问 https://console.tianditu.gov.cn/ 申请

```
影像：
https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN

矢量：
https://t0.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN
```

### 谷歌地图（无需Token）

```
影像：
http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}

街道：
http://mt0.google.com/vt/lyrs=m&x={x}&y={y}&z={z}
```

### OpenStreetMap（无需Token）

```
https://tile.openstreetmap.org/{z}/{x}/{y}.png
```

---

## ⚙️ 重要参数说明

### 缩放级别（min/max）

| 级别 | 适用场景 | 1°×1°瓦片数 |
|------|---------|------------|
| 0-5  | 全球/大洲 | ~1 |
| 6-10 | 国家/省份 | ~100 |
| 11-15 | 城市/区县 | ~100,000 |
| 16-20 | 街道/建筑 | ~100,000,000 |

⚠️ **建议**：
- 小区域（城市）：可下载到 15-18 级
- 大区域（省份）：建议只下载到 10-12 级

### 并发数（workers）

- **2-3**：保守，适合有速率限制的服务
- **4-6**：推荐，平衡速度和稳定性
- **7-10**：激进，需要良好的网络和服务器支持

### 请求间隔（timeDelay）

- **0-20ms**：快速，可能被限制
- **50-100ms**：推荐，适合大多数服务
- **100-200ms**：保守，适合严格限制的服务

---

## 📁 输出文件位置

### 文件夹格式
```
output/
  └── 任务名称-z最小级别-最大级别.任务ID/
      ├── 8/
      │   └── 123/
      │       └── 456.jpg
      ├── 9/
      └── ...
```

### MBTiles格式
```
output/
  └── 任务名称-z最小级别-最大级别.任务ID.mbtiles
```

---

## ❓ 常见问题

### Q1: 下载速度慢？
- 增加并发数（workers）
- 减少请求间隔（timeDelay）

### Q2: 天地图429错误？
- 增加请求间隔：`timedelay = 100`
- 减少并发数：`workers = 3`

### Q3: 如何获取天地图Token？
访问 https://console.tianditu.gov.cn/ 注册并申请

### Q4: 如何创建自己的区域边界？
使用 http://geojson.io 在线绘制，导出GeoJSON文件

### Q5: 下载的文件能用什么软件打开？
- 文件夹格式：QGIS、ArcGIS、Leaflet等
- MBTiles格式：QGIS、Mapbox Studio、TileMill等

---

## 📚 更多文档

- [WEB-UI-README.md](WEB-UI-README.md) - Web UI详细说明
- [USAGE-GUIDE.md](USAGE-GUIDE.md) - 完整使用指南
- [README.md](README.md) - 项目说明

---

## 🎯 下一步

1. ✅ 完成第一次下载
2. 📖 阅读 [USAGE-GUIDE.md](USAGE-GUIDE.md) 了解高级功能
3. 🎨 尝试不同的地图源和参数组合
4. 🗺️ 使用 http://geojson.io 创建自定义区域

祝使用愉快！🎉
