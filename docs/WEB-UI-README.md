# Web UI 使用说明

## 功能特性

本项目新增了Web UI界面，提供更友好的用户交互体验：

- 🗺️ **交互式地图**：基于Leaflet.js的地图界面
- 📐 **可视化框选**：通过拖拽矩形框选择下载区域
- ⚙️ **灵活配置**：支持自定义URL、缩放级别、并发数等参数
- 📊 **实时进度**：实时显示下载任务进度和状态
- 🎯 **预设模板**：内置谷歌、天地图、OSM等常用地图源

## 快速开始

### 1. 启动Web服务器

```bash
# 使用默认端口8080
./tiler -web

# 指定端口
./tiler -web -port 9000
```

### 2. 打开浏览器

访问 `http://localhost:8080` (或你指定的端口)

### 3. 使用步骤

1. **选择地图源**：
   - 可以直接使用预设的地图源（谷歌影像、天地图等）
   - 或者输入自定义的瓦片URL模板，使用 `{x}` `{y}` `{z}` 作为坐标占位符

2. **框选区域**：
   - 点击地图右侧工具栏的矩形图标 □
   - 在地图上拖动绘制矩形框
   - 可以编辑或删除已绘制的区域

3. **配置参数**：
   - 设置任务名称
   - 选择缩放级别范围（min-max）
   - 选择瓦片格式（PNG/JPG/PBF）
   - 选择输出格式（文件夹/MBTiles）
   - 调整并发数和请求间隔

4. **开始下载**：
   - 点击"开始下载"按钮
   - 在下方任务列表中查看实时进度

## 配置说明

### 瓦片URL模板

URL模板中使用以下占位符：
- `{x}` - 瓦片X坐标
- `{y}` - 瓦片Y坐标
- `{z}` - 缩放级别

示例：
```
# 谷歌影像
http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}

# 天地图影像
https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN

# OpenStreetMap
https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png
```

### 缩放级别

- **0-5级**：全球/大洲级别
- **6-10级**：国家/省份级别
- **11-15级**：城市/区县级别
- **16-20级**：街道/建筑级别

⚠️ **注意**：级别越高，瓦片数量呈指数增长，请合理设置范围

### 并发与速度控制

- **并发数（workers）**：同时下载的线程数，建议3-8
- **请求间隔（timeDelay）**：每次请求之间的延迟（毫秒），避免被服务器限制
  - 天地图建议设置50-100ms
  - 其他服务器可根据实际情况调整

### 输出格式

- **文件夹（file）**：按 `z/x/y.format` 结构保存到文件夹
- **MBTiles**：保存为单个SQLite数据库文件，便于分发和使用

## API接口

Web UI提供以下REST API：

### 创建下载任务
```
POST /api/download
Content-Type: application/json

{
  "name": "任务名称",
  "url": "瓦片URL模板",
  "format": "png",
  "minZoom": 0,
  "maxZoom": 10,
  "bounds": [west, south, east, north],
  "workers": 4,
  "timeDelay": 50,
  "output": "file"
}

响应：
{
  "taskId": "task_1234567890",
  "status": "pending"
}
```

### 查询任务状态
```
GET /api/task/status?id=task_1234567890

响应：
{
  "id": "task_1234567890",
  "status": "running",
  "progress": 45.5,
  "message": "Downloading zoom 8: 1234/5678",
  "startTime": "2024-01-01T12:00:00Z"
}
```

### 获取所有任务
```
GET /api/task/list

响应：
[
  {
    "id": "task_1234567890",
    "status": "completed",
    "progress": 100,
    ...
  }
]
```

## 命令行模式

Web UI不影响原有的命令行功能，仍可使用配置文件方式：

```bash
# 使用配置文件下载
./tiler -c conf.toml
```

## 技术栈

- **后端**：Go + net/http
- **前端**：原生JavaScript + Leaflet.js + Leaflet.Draw
- **地图库**：Leaflet 1.9.4
- **绘图插件**：Leaflet.Draw 1.0.4

## 注意事项

1. **合法使用**：请遵守地图服务提供商的使用条款
2. **速率限制**：合理设置请求间隔，避免被封禁
3. **存储空间**：高级别瓦片会占用大量磁盘空间
4. **网络稳定**：确保网络连接稳定，避免下载中断

## 常见问题

**Q: 下载速度很慢？**
A: 可以适当增加并发数，但注意不要设置过高导致被限制

**Q: 天地图返回429错误？**
A: 增加请求间隔时间（timeDelay），建议设置为100ms以上

**Q: 如何获取天地图Token？**
A: 访问 https://console.tianditu.gov.cn/ 注册并申请开发者密钥

**Q: 下载的文件保存在哪里？**
A: 默认保存在 `output` 目录下

## 贡献

欢迎提交Issue和Pull Request！
