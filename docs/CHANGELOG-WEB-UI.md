# Web UI 更新日志

## 🎉 新增功能

### 1. Web UI界面

添加了完整的Web用户界面，提供可视化的地图瓦片下载体验。

#### 核心功能
- ✅ 交互式地图界面（基于Leaflet.js）
- ✅ 可视化区域框选（Leaflet.Draw）
- ✅ 实时任务进度显示
- ✅ 多任务并行管理
- ✅ 预设地图源快速选择
- ✅ 灵活的参数配置

#### 技术实现
- **后端**：Go HTTP服务器（server.go）
- **前端**：原生JavaScript + Leaflet.js
- **API**：RESTful接口设计
- **实时更新**：轮询机制获取任务状态

### 2. 新增文件

#### 核心代码
- `server.go` - HTTP服务器和API接口
- `web/index.html` - Web UI主页面
- `web/app.js` - 前端交互逻辑

#### 启动脚本
- `start-web.bat` - Windows启动脚本
- `start-web.sh` - Linux/Mac启动脚本

#### 文档
- `QUICKSTART.md` - 5分钟快速入门指南
- `WEB-UI-README.md` - Web UI详细说明
- `USAGE-GUIDE.md` - 完整使用指南
- `README-WEB-UI.md` - Web UI版本说明
- `CHANGELOG-WEB-UI.md` - 本文件

#### 配置
- `conf_demo.toml` - 演示配置文件

### 3. 代码改进

#### main.go
- 添加 `-web` 参数支持Web UI模式
- 添加 `-port` 参数自定义端口
- 改进帮助信息和使用说明

#### task.go
- 添加 `OnProgress` 回调函数支持
- 改进 `Download()` 方法返回错误信息
- 添加进度追踪功能

#### README.md
- 更新项目说明，突出Web UI功能
- 添加文档导航链接
- 改进结构和可读性

## 📋 功能详情

### Web UI界面

#### 左侧面板
1. **配置区域**
   - 任务名称输入
   - 瓦片URL模板（支持预设）
   - 缩放级别设置（min/max）
   - 瓦片格式选择（PNG/JPG/PBF）
   - 输出格式选择（文件夹/MBTiles）
   - 并发数和请求间隔配置

2. **区域信息**
   - 显示选中区域的经纬度范围
   - 实时更新边界坐标

3. **任务列表**
   - 显示所有下载任务
   - 实时更新任务状态和进度
   - 状态标识：等待中/下载中/已完成/失败

#### 右侧地图
1. **交互功能**
   - 地图缩放和平移
   - 矩形框选工具
   - 编辑和删除已绘制区域

2. **使用说明**
   - 浮动提示框
   - 操作步骤指引

### API接口

#### POST /api/download
创建下载任务

**请求体：**
```json
{
  "name": "任务名称",
  "url": "瓦片URL模板",
  "format": "png",
  "minZoom": 0,
  "maxZoom": 10,
  "bounds": [west, south, east, north],
  "workers": 4,
  "savePipe": 1,
  "timeDelay": 50,
  "output": "file"
}
```

**响应：**
```json
{
  "taskId": "task_1234567890",
  "status": "pending"
}
```

#### GET /api/task/status?id={taskId}
查询任务状态

**响应：**
```json
{
  "id": "task_1234567890",
  "status": "running",
  "progress": 45.5,
  "message": "Downloading zoom 8: 1234/5678",
  "startTime": "2024-01-01T12:00:00Z",
  "endTime": "0001-01-01T00:00:00Z"
}
```

#### GET /api/task/list
获取所有任务

**响应：**
```json
[
  {
    "id": "task_1234567890",
    "status": "completed",
    "progress": 100,
    "message": "Download completed successfully",
    "startTime": "2024-01-01T12:00:00Z",
    "endTime": "2024-01-01T12:30:00Z"
  }
]
```

### 预设地图源

内置以下地图源快速选择：

1. **谷歌影像**
   ```
   http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}
   ```

2. **天地图影像**
   ```
   https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=TOKEN
   ```

3. **天地图矢量**
   ```
   https://t0.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=TOKEN
   ```

4. **OpenStreetMap**
   ```
   https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png
   ```

## 🔧 技术细节

### 后端架构

#### TaskManager
- 管理所有下载任务
- 线程安全的任务存储
- 支持任务状态更新和查询

#### executeDownload
- 异步执行下载任务
- 自动生成临时GeoJSON文件
- 支持进度回调
- 错误处理和日志记录

#### HTTP服务器
- 静态文件服务（Web UI）
- RESTful API接口
- CORS支持
- 错误处理

### 前端架构

#### 地图初始化
- Leaflet地图实例
- OpenStreetMap底图
- 绘制控件配置

#### 事件处理
- 绘制完成事件
- 编辑和删除事件
- 边界更新和显示

#### 任务管理
- 任务创建和提交
- 状态轮询机制
- 实时进度更新
- 任务列表渲染

### 数据流

```
用户操作 → 前端界面 → HTTP请求 → 后端API
                                    ↓
                              创建下载任务
                                    ↓
                              异步执行下载
                                    ↓
                              更新任务状态
                                    ↓
前端轮询 ← HTTP响应 ← 后端API ← 任务状态
    ↓
更新界面显示
```

## 📊 性能优化

### 后端优化
1. **异步任务执行**：下载任务在后台异步执行，不阻塞API响应
2. **并发控制**：支持自定义并发数，平衡速度和资源
3. **临时文件管理**：自动清理临时GeoJSON文件

### 前端优化
1. **轮询间隔**：2秒轮询一次，平衡实时性和性能
2. **智能轮询**：任务完成后自动停止轮询
3. **DOM更新优化**：只更新变化的任务项

## 🎨 UI/UX设计

### 设计原则
1. **简洁直观**：清晰的布局和操作流程
2. **实时反馈**：即时显示操作结果和进度
3. **容错设计**：友好的错误提示和帮助信息
4. **响应式**：适配不同屏幕尺寸

### 视觉设计
1. **配色方案**：紫色渐变主题，现代感强
2. **状态标识**：不同颜色表示不同任务状态
3. **进度条**：直观显示下载进度
4. **卡片布局**：清晰的信息层次

## 🔒 安全考虑

### 输入验证
- URL格式验证
- 参数范围检查
- 边界坐标验证

### CORS配置
- 允许跨域访问（开发环境）
- 可根据需要配置白名单

### 错误处理
- 完善的错误捕获和提示
- 日志记录便于调试

## 📈 未来改进方向

### 功能增强
- [ ] 任务暂停/恢复功能
- [ ] 任务取消功能
- [ ] 下载历史记录
- [ ] 批量任务管理
- [ ] 自定义地图源管理
- [ ] 下载速度统计
- [ ] 磁盘空间预估

### 性能优化
- [ ] WebSocket实时通信
- [ ] 断点续传支持
- [ ] 智能重试机制
- [ ] 缓存优化

### UI改进
- [ ] 深色模式
- [ ] 多语言支持
- [ ] 移动端适配
- [ ] 更多地图底图选择
- [ ] 高级绘制工具（多边形、圆形）

### 部署优化
- [ ] Docker容器化
- [ ] 配置文件热加载
- [ ] 系统托盘集成
- [ ] 开机自启动

## 🙏 致谢

- **Leaflet.js** - 优秀的开源地图库
- **Leaflet.Draw** - 强大的绘图插件
- **Go标准库** - 简洁高效的HTTP服务器

## 📝 使用建议

### 新手用户
1. 先阅读 [QUICKSTART.md](QUICKSTART.md)
2. 使用Web UI进行第一次下载
3. 尝试不同的地图源和参数

### 进阶用户
1. 阅读 [USAGE-GUIDE.md](USAGE-GUIDE.md)
2. 使用命令行模式进行批量下载
3. 自定义配置文件和GeoJSON边界

### 开发者
1. 查看源代码了解实现细节
2. 通过API接口集成到自己的系统
3. 根据需要扩展功能

---

**版本：** v0.2.0 (Web UI版本)  
**更新日期：** 2024-01-01  
**兼容性：** 完全兼容原有命令行功能
