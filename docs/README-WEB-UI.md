# 地图瓦片下载器 Web UI 版本

## 🎉 欢迎使用

这是一个功能强大的地图瓦片下载工具，现在提供了友好的Web界面！

## ⚡ 30秒快速开始

### 1. 启动程序

**Windows用户：**
- 双击 `start-web.bat` 文件

**Linux/Mac用户：**
```bash
chmod +x start-web.sh
./start-web.sh
```

### 2. 打开浏览器

程序启动后，在浏览器中访问：
```
http://localhost:8080
```

### 3. 开始下载

1. 点击预设按钮选择地图源（如"天地图影像"）
2. 点击地图右侧的矩形工具 □
3. 在地图上拖动鼠标框选要下载的区域
4. 点击"开始下载"按钮

✅ 完成！下载的文件会保存在 `output` 文件夹中

## 📸 界面预览

Web界面包含：
- **左侧面板**：配置下载参数、查看任务进度
- **右侧地图**：交互式地图，可框选下载区域
- **实时进度**：显示下载任务的实时状态和进度

## 🗺️ 支持的地图源

### 内置预设
- ✅ 谷歌影像
- ✅ 天地图影像
- ✅ 天地图矢量
- ✅ OpenStreetMap

### 自定义地图源
支持任何符合 `{x}/{y}/{z}` 格式的瓦片服务

## 📖 详细文档

### 新手入门
👉 **[QUICKSTART.md](QUICKSTART.md)** - 5分钟快速入门指南

### 进阶使用
- **[WEB-UI-README.md](WEB-UI-README.md)** - Web UI功能详解
- **[USAGE-GUIDE.md](USAGE-GUIDE.md)** - 完整使用指南

## 🎯 主要功能

### Web UI模式（推荐）
```bash
tiler.exe -web              # 默认端口8080
tiler.exe -web -port 9000   # 自定义端口
```

### 命令行模式（批量/自动化）
```bash
tiler.exe -c conf.toml      # 使用配置文件
tiler.exe -c conf_demo.toml # 使用演示配置
```

## ⚙️ 核心特性

- ✅ **多地图源支持**：谷歌、天地图、OSM、高德等
- ✅ **可视化框选**：在地图上直接框选下载区域
- ✅ **多级别下载**：支持0-20级缩放级别
- ✅ **并发下载**：多线程加速下载
- ✅ **多种格式**：支持PNG、JPG、PBF（矢量）
- ✅ **两种存储**：文件夹或MBTiles数据库
- ✅ **实时进度**：显示下载进度和状态
- ✅ **速率控制**：避免被服务器限制

## 📊 使用场景

### 1. 离线地图制作
下载地图瓦片用于离线应用

### 2. GIS数据准备
为GIS项目准备底图数据

### 3. 地图服务搭建
搭建自己的地图瓦片服务

### 4. 数据分析
获取特定区域的地图数据进行分析

## ⚠️ 重要提示

### 缩放级别选择
- **0-5级**：全球/大洲级别（瓦片少）
- **6-10级**：国家/省份级别（适中）
- **11-15级**：城市/区县级别（较多）
- **16-20级**：街道/建筑级别（海量）

⚠️ **警告**：级别越高，瓦片数量呈指数增长！

### 速率限制
- 天地图：建议间隔50-100ms，并发3-5
- 谷歌地图：建议间隔20-50ms，并发4-8
- OSM：建议间隔100-200ms，并发2-3

### 合法使用
- ✅ 个人学习和研究
- ✅ 内部使用和测试
- ❌ 商业用途（需获得授权）
- ❌ 大规模爬取
- ❌ 转售地图数据

## 🔧 常见问题

### Q: 天地图需要Token吗？
A: 是的，访问 https://console.tianditu.gov.cn/ 免费申请

### Q: 下载速度慢怎么办？
A: 增加并发数（workers），减少请求间隔（timeDelay）

### Q: 遇到429错误？
A: 增加请求间隔，减少并发数，等待后重试

### Q: 如何创建自定义区域？
A: 使用 http://geojson.io 在线绘制GeoJSON

### Q: 下载的文件如何使用？
A: 可用QGIS、ArcGIS、Leaflet等软件打开

## 📦 文件说明

```
tiler/
├── tiler.exe              # 主程序（Windows）
├── start-web.bat          # Web UI启动脚本（Windows）
├── start-web.sh           # Web UI启动脚本（Linux/Mac）
├── conf.toml              # 配置文件示例
├── conf_demo.toml         # 演示配置文件
├── web/                   # Web UI文件
│   ├── index.html         # 主页面
│   └── app.js             # 前端逻辑
├── geojson/               # 区域边界文件
│   ├── global.geojson
│   ├── china.geojson
│   ├── jiangsu.geojson
│   └── nanjing.geojson
├── output/                # 下载输出目录
├── QUICKSTART.md          # 快速入门 ⭐
├── WEB-UI-README.md       # Web UI详细说明
├── USAGE-GUIDE.md         # 完整使用指南
└── README.md              # 项目说明
```

## 🚀 下一步

1. ✅ 阅读 [QUICKSTART.md](QUICKSTART.md) 快速上手
2. 🗺️ 尝试下载你感兴趣的区域
3. 📖 查看 [USAGE-GUIDE.md](USAGE-GUIDE.md) 了解高级功能
4. 🎨 探索不同的地图源和参数组合

## 💡 技术支持

- 📖 查看文档：[QUICKSTART.md](QUICKSTART.md)、[USAGE-GUIDE.md](USAGE-GUIDE.md)
- 🐛 报告问题：提交Issue到项目仓库
- 💬 交流讨论：项目讨论区

## 📄 许可证

请遵守地图服务提供商的使用条款，合理合法使用本工具。

---

**祝使用愉快！🎉**

如有问题，请先查看 [QUICKSTART.md](QUICKSTART.md) 和 [USAGE-GUIDE.md](USAGE-GUIDE.md)
