# 技术设计文档：Wails GUI 桌面应用（天地图瓦片下载器）

## 概述

本设计文档描述将现有命令行地图瓦片下载工具（Tiler）升级为 Wails v2 GUI 桌面应用的技术方案。应用专注于天地图四种图层的瓦片下载，提供完整的桌面端用户体验，包括可视化区域选择、多图层下载、任务全生命周期管理和应用配置管理。

### 设计目标

- 保留现有 Go 后端下载引擎（`task.go`、`download.go`、`tile.go`）不做破坏性修改
- 前端采用原生 JS + Vite（与现有 `frontend/` 结构一致，不引入 Vue/React 框架）
- 用 Wails 事件推送替代轮询，降低 UI 延迟
- 新增后端 API 支持估算、暂停/恢复/取消等能力
- 天地图 Token 内置，不暴露给用户

### 技术决策：前端框架选择

现有 `frontend/` 目录使用原生 JS + Vite，`package.json` 中无 Vue/React 依赖，`vite.config.js` 为纯 Vite 配置。综合考虑：

- **保持原生 JS**：避免引入框架带来的迁移成本，与现有代码风格一致
- **模块化组织**：将 `src/main.js` 拆分为多个模块（`map.js`、`tasks.js`、`config.js`、`events.js`）
- **CSS 变量**：使用 CSS 自定义属性实现主题一致性

---

## 架构

### 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Wails Desktop App                        │
│                                                             │
│  ┌──────────────────────┐    ┌──────────────────────────┐  │
│  │   Frontend (JS/HTML) │    │    Go Backend            │  │
│  │                      │◄──►│                          │  │
│  │  ┌────────────────┐  │    │  ┌────────────────────┐  │  │
│  │  │  Map Viewer    │  │    │  │  App (app.go)       │  │  │
│  │  │  (Leaflet.js)  │  │    │  │  - Wails bindings  │  │  │
│  │  └────────────────┘  │    │  └────────────────────┘  │  │
│  │  ┌────────────────┐  │    │  ┌────────────────────┐  │  │
│  │  │  Task Panel    │  │    │  │  TaskManager       │  │  │
│  │  │  (tasks.js)    │  │    │  │  (types.go)        │  │  │
│  │  └────────────────┘  │    │  └────────────────────┘  │  │
│  │  ┌────────────────┐  │    │  ┌────────────────────┐  │  │
│  │  │  Config Panel  │  │    │  │  Download Engine   │  │  │
│  │  │  (config.js)   │  │    │  │  (task.go)         │  │  │
│  │  └────────────────┘  │    │  └────────────────────┘  │  │
│  └──────────────────────┘    └──────────────────────────┘  │
│                                                             │
│  通信方式：                                                  │
│  - 前端→后端：Wails JS Bindings（同步调用）                  │
│  - 后端→前端：runtime.EventsEmit（异步事件推送）             │
└─────────────────────────────────────────────────────────────┘
```

### 事件驱动进度推送

```
Go Backend                          JS Frontend
    │                                    │
    │  task.OnProgress callback          │
    │  ──────────────────────────────►   │
    │  runtime.EventsEmit(ctx,           │
    │    "task:progress", payload)       │
    │                                    │
    │                          EventsOn("task:progress", handler)
    │                                    │
    │                          updateTaskUI(payload)
```

### 布局结构

```
┌─────────────────────────────────────────────────────────────┐
│  标题栏：Tiler - 地图瓦片下载器                              │
├──────────────────────┬──────────────────────────────────────┤
│  左侧参数面板 (38%)  │  右侧地图区域 (62%)                  │
│                      │                                      │
│  ┌────────────────┐  │  ┌──────────────────────────────┐   │
│  │ 任务名称       │  │  │                              │   │
│  │ 图层选择       │  │  │   Leaflet 地图               │   │
│  │ 缩放级别       │  │  │   (天地图影像底图)            │   │
│  │ 并发数         │  │  │                              │   │
│  │ 输出目录       │  │  │   [绘制矩形工具]              │   │
│  │ 估算信息       │  │  │                              │   │
│  │ [开始下载]     │  │  └──────────────────────────────┘   │
│  ├────────────────┤  │                                      │
│  │ 任务列表       │  │                                      │
│  │ [任务条目...]  │  │                                      │
│  └────────────────┘  │                                      │
├──────────────────────┴──────────────────────────────────────┤
│  状态栏：版本 v0.3.0 | 运行中: 0 | 已下载: 0 瓦片           │
└─────────────────────────────────────────────────────────────┘
```

---

## 组件与接口

### 后端组件

#### App 结构体（app.go）

扩展现有 `App` 结构体，新增以下 Wails 绑定方法：

```go
// 现有方法（保留）
func (a *App) CreateDownloadTask(req DownloadRequest) (string, error)
func (a *App) GetTaskStatus(taskID string) (*DownloadTask, error)
func (a *App) GetAllTasks() []*DownloadTask

// 新增方法
func (a *App) EstimateTiles(bounds []float64, minZoom, maxZoom int) (*TileEstimate, error)
func (a *App) PauseTask(taskID string) error
func (a *App) ResumeTask(taskID string) error
func (a *App) CancelTask(taskID string) error
func (a *App) SelectOutputDirectory() (string, error)
func (a *App) OpenDirectory(path string) error
func (a *App) GetConfig() (*AppConfig, error)
func (a *App) SaveConfig(config AppConfig) error
func (a *App) ResetConfig() error
func (a *App) GetOutputFiles() ([]*OutputFileInfo, error)
func (a *App) ClearCompletedTasks() error
```

#### TaskManager（types.go 扩展）

扩展 `TaskManager` 支持任务控制：

```go
func (tm *TaskManager) PauseTask(id string) error
func (tm *TaskManager) ResumeTask(id string) error
func (tm *TaskManager) CancelTask(id string) error
func (tm *TaskManager) ClearCompleted() int
func (tm *TaskManager) FilterByStatus(status string) []*DownloadTask
```

#### 事件推送（app.go）

```go
// 进度事件 payload
type TaskProgressEvent struct {
    TaskID    string  `json:"taskId"`
    Status    string  `json:"status"`
    Progress  float64 `json:"progress"`
    Current   int64   `json:"current"`
    Total     int64   `json:"total"`
    Speed     float64 `json:"speed"`    // 瓦片/秒
    Message   string  `json:"message"`
    OutputDir string  `json:"outputDir,omitempty"`
    Error     string  `json:"error,omitempty"`
}

// 在 task.OnProgress 回调中调用
runtime.EventsEmit(a.ctx, "task:progress", TaskProgressEvent{...})
```

### 前端组件

#### 模块结构

```
frontend/src/
├── main.js          # 入口，初始化各模块
├── map.js           # 地图初始化、区域绘制、底图配置
├── tasks.js         # 任务列表渲染、任务控制按钮
├── params.js        # 参数面板、图层选择、估算显示
├── config.js        # 配置面板逻辑
├── events.js        # Wails 事件监听（task:progress）
├── files.js         # 输出文件面板
└── utils.js         # 格式化工具函数
```

#### 天地图图层配置（params.js）

```javascript
const TIANDITU_TOKEN = '75f0434f240669f4a2df6359275146d2';

const TIANDITU_LAYERS = [
  {
    id: 'img_w',
    name: '影像图',
    urlTemplate: `https://t{s}.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=${TIANDITU_TOKEN}`,
    checked: true
  },
  {
    id: 'cia_w',
    name: '影像标注图',
    urlTemplate: `https://t{s}.tianditu.gov.cn/DataServer?T=cia_w&x={x}&y={y}&l={z}&tk=${TIANDITU_TOKEN}`,
    checked: false
  },
  {
    id: 'vec_w',
    name: '矢量图',
    urlTemplate: `https://t{s}.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=${TIANDITU_TOKEN}`,
    checked: false
  },
  {
    id: 'cva_w',
    name: '矢量标注图',
    urlTemplate: `https://t{s}.tianditu.gov.cn/DataServer?T=cva_w&x={x}&y={y}&l={z}&tk=${TIANDITU_TOKEN}`,
    checked: false
  }
];
```

#### 任务 ID 生成规则

```javascript
// 每个选中图层创建独立任务，ID 格式：{taskName}_{layerType}_{timestamp}
function generateTaskId(taskName, layerType) {
  const timestamp = Date.now();
  const safeName = taskName.replace(/[^a-zA-Z0-9\u4e00-\u9fa5]/g, '_');
  return `${safeName}_${layerType}_${timestamp}`;
}
```

#### Wails 绑定调用（main.js）

```javascript
import {
  CreateDownloadTask, GetTaskStatus, GetAllTasks,
  EstimateTiles, PauseTask, ResumeTask, CancelTask,
  SelectOutputDirectory, OpenDirectory,
  GetConfig, SaveConfig, ResetConfig,
  GetOutputFiles, ClearCompletedTasks
} from './wailsjs/go/main/App.js';
import { EventsOn } from './wailsjs/runtime/runtime.js';
```

---

## 数据模型

### 后端数据模型

#### DownloadRequest（扩展）

```go
// types.go - 扩展现有 DownloadRequest
type DownloadRequest struct {
    Name      string    `json:"name"`
    URL       string    `json:"url"`       // 由后端根据 LayerType 生成，前端不传
    LayerType string    `json:"layerType"` // img_w / cia_w / vec_w / cva_w
    Format    string    `json:"format"`    // 固定 "png"（天地图）
    MinZoom   int       `json:"minZoom"`
    MaxZoom   int       `json:"maxZoom"`
    Bounds    []float64 `json:"bounds"`    // [west, south, east, north]
    Workers   int       `json:"workers"`
    SavePipe  int       `json:"savePipe"`
    TimeDelay int       `json:"timeDelay"`
    Output    string    `json:"output"`    // 输出目录路径
}
```

#### DownloadTask（扩展）

```go
// types.go - 扩展现有 DownloadTask
type DownloadTask struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    LayerType string    `json:"layerType"`
    Status    string    `json:"status"`    // pending/running/paused/completed/failed/cancelled
    Progress  float64   `json:"progress"`
    Current   int64     `json:"current"`
    Total     int64     `json:"total"`
    Speed     float64   `json:"speed"`     // 瓦片/秒
    Message   string    `json:"message"`
    OutputDir string    `json:"outputDir"`
    Error     string    `json:"error"`
    StartTime time.Time `json:"startTime"`
    EndTime   time.Time `json:"endTime"`
    task      *Task     // 内部任务对象（不序列化）
}
```

#### TileEstimate（新增）

```go
// types.go - 新增
type TileEstimate struct {
    TileCount     int64   `json:"tileCount"`
    EstimatedSize int64   `json:"estimatedSize"` // 字节，基于 20KB/瓦片
    MinZoom       int     `json:"minZoom"`
    MaxZoom       int     `json:"maxZoom"`
}
```

#### AppConfig（新增）

```go
// types.go - 新增
type AppConfig struct {
    Workers         int    `json:"workers"`
    OutputDirectory string `json:"outputDirectory"`
    TimeDelay       int    `json:"timeDelay"`
}

// 内置默认值
var DefaultConfig = AppConfig{
    Workers:         4,
    OutputDirectory: "output",
    TimeDelay:       50,
}
```

#### OutputFileInfo（新增）

```go
// types.go - 新增
type OutputFileInfo struct {
    Name     string    `json:"name"`
    Path     string    `json:"path"`
    Size     int64     `json:"size"`     // 字节
    ModTime  time.Time `json:"modTime"`
    IsDir    bool      `json:"isDir"`
}
```

### 前端状态模型

```javascript
// 应用全局状态（非响应式，直接操作 DOM）
const AppState = {
  currentBounds: null,        // [west, south, east, north]
  selectedLayers: new Set(),  // 选中的图层 ID
  tasks: new Map(),           // taskId -> TaskInfo
  config: null,               // AppConfig
  outputFiles: [],            // OutputFileInfo[]
  isDownloading: false,
  totalDownloaded: 0,         // 状态栏累计瓦片数
};
```

### 天地图 URL 构建规则

后端根据 `LayerType` 构建实际请求 URL，使用随机子域名（t0-t7）：

```go
// app.go
const TiandituToken = "75f0434f240669f4a2df6359275146d2"

var TiandituURLTemplates = map[string]string{
    "img_w": "https://t{s}.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
    "cia_w": "https://t{s}.tianditu.gov.cn/DataServer?T=cia_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
    "vec_w": "https://t{s}.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
    "cva_w": "https://t{s}.tianditu.gov.cn/DataServer?T=cva_w&x={x}&y={y}&l={z}&tk=" + TiandituToken,
}

// 在 tileFetcher 中替换 {s} 为随机 0-7
func buildTiandituURL(template string, t maptile.Tile) string {
    s := strconv.Itoa(int(t.X+t.Y) % 8)
    url := strings.Replace(template, "{s}", s, -1)
    // ... 替换 {x} {y} {z}
    return url
}
```

---

## 正确性属性

*属性（Property）是在系统所有有效执行中都应成立的特征或行为——本质上是对系统应做什么的形式化陈述。属性是人类可读规范与机器可验证正确性保证之间的桥梁。*

### 属性 1：坐标精度保持

*对任意* 有效的矩形边界坐标（西、南、东、北），经过区域选择流程后，参数面板显示的坐标精度不低于小数点后 6 位。

**验证：需求 1.3**

### 属性 2：多图层任务数量一致性

*对任意* 非空的图层子集（1–4 个图层），调用 `CreateDownloadTask` 后，任务管理器中新增的任务数量等于选中图层的数量。

**验证：需求 2.4**

### 属性 3：缩放级别验证

*对任意* 满足 `minZoom > maxZoom` 的整数对，任务创建请求应被拒绝，任务管理器中不新增任务，且界面显示错误提示。

**验证：需求 3.3**

### 属性 4：参数缺失时字段高亮

*对任意* 缺失必填参数的下载请求（缺少区域、缺少图层、或缺少任务名称），对应的参数字段应被高亮显示，且不创建任务。

**验证：需求 4.2**

### 属性 5：进度值范围约束

*对任意* 任务进度更新事件，前端显示的进度百分比值应满足 `0 ≤ progress ≤ 100`，且为整数（精度 1%）。

**验证：需求 5.2**

### 属性 6：状态文字映射完备性

*对任意* 合法的任务状态值（pending/running/paused/completed/failed/cancelled），任务条目中显示的状态文字应为对应的中文标签，且不为空字符串。

**验证：需求 5.3**

### 属性 7：取消按钮可见性与状态一致

*对任意* 任务状态，取消按钮的可见性应当且仅当任务状态为"下载中"或"已暂停"时为真。

**验证：需求 6.5**

### 属性 8：任务列表筛选正确性

*对任意* 状态过滤器值，筛选后任务列表中所有任务的状态均等于过滤器指定的状态（"全部"过滤器除外，此时不过滤）。

**验证：需求 7.2**

### 属性 9：任务列表时间排序

*对任意* 包含两个或更多任务的任务列表，按"最新优先"排序后，相邻任务满足 `tasks[i].startTime >= tasks[i+1].startTime`。

**验证：需求 7.3**

### 属性 10：配置读写 Round-Trip

*对任意* 有效的 `AppConfig` 值（workers ∈ [1,20]，outputDirectory 为非空字符串），调用 `SaveConfig` 后再调用 `GetConfig`，返回的配置值与保存的值相等。

**验证：需求 8.2、8.3**

### 属性 11：存储空间估算一致性

*对任意* 瓦片数量估算值 N，`TileEstimate.estimatedSize` 应等于 `N * 20 * 1024`（字节）。

**验证：需求 10.3**

### 属性 12：估算算法与下载算法一致性

*对任意* 有效的边界坐标和缩放级别范围，`EstimateTiles` 返回的瓦片数量与使用相同 `tilecover` 算法实际计算的瓦片数量之间的误差不超过 5%。

**验证：需求 10.4**

---

## 错误处理

### 后端错误处理策略

| 错误场景 | 处理方式 | 前端响应 |
|---------|---------|---------|
| 无效边界坐标（bounds 长度 ≠ 4） | 返回 error，不创建任务 | 高亮边界字段，显示错误提示 |
| minZoom > maxZoom | 返回 error，不创建任务 | 高亮缩放级别字段，显示错误提示 |
| 未知 LayerType | 返回 error | 显示错误对话框 |
| 瓦片下载 HTTP 错误（非 200） | 记录日志，跳过该瓦片，继续下载 | 任务消息显示跳过数量 |
| 输出目录创建失败 | 任务状态设为 failed | 任务条目显示错误信息 |
| conf.toml 读取失败 | 使用内置默认值 | 界面提示"使用默认配置" |
| conf.toml 写入失败 | 返回 error | 显示"配置保存失败"提示 |
| 任务不存在（PauseTask/ResumeTask/CancelTask） | 返回 error | 显示"任务不存在"提示 |
| 系统文件对话框取消 | 返回空字符串，不报错 | 保持当前输出目录不变 |

### 前端错误处理策略

```javascript
// 统一错误处理函数
function handleError(error, context) {
  console.error(`[${context}]`, error);
  showErrorDialog({
    title: '操作失败',
    message: typeof error === 'string' ? error : error.message || '未知错误',
    suggestion: getErrorSuggestion(context)
  });
}

// 未捕获错误兜底
window.addEventListener('unhandledrejection', (event) => {
  handleError(event.reason, 'unhandled');
});
```

### 任务状态机

```
                    ┌─────────┐
                    │ pending │
                    └────┬────┘
                         │ 开始执行
                         ▼
                    ┌─────────┐
              ┌────►│ running │◄────┐
              │     └────┬────┘     │
              │          │          │ 恢复
           恢复          │暂停      │
              │          ▼          │
              │     ┌─────────┐     │
              └─────│ paused  │─────┘
                    └────┬────┘
                         │ 取消
              ┌──────────┼──────────┐
              │          │          │
              ▼          ▼          ▼
         ┌─────────┐ ┌──────────┐ ┌───────────┐
         │completed│ │ failed   │ │ cancelled │
         └─────────┘ └──────────┘ └───────────┘
```

---

## 测试策略

### 双轨测试方法

本功能采用单元测试 + 属性测试的双轨方法：

- **单元测试**：验证具体示例、边界条件和错误场景
- **属性测试**：验证跨输入空间的通用属性（见"正确性属性"章节）

### 属性测试配置

- **Go 属性测试库**：[`pgregory.net/rapid`](https://github.com/flyingmutant/rapid)（纯 Go，无外部依赖）
- 每个属性测试最少运行 **100 次迭代**
- 每个属性测试用注释标注对应的设计属性编号

```go
// 示例：属性 12 - 估算算法一致性
// Feature: wails-gui-app, Property 12: EstimateTiles accuracy within 5%
func TestEstimateTilesAccuracy(t *testing.T) {
    rapid.Check(t, func(t *rapid.T) {
        // 生成随机有效边界
        west  := rapid.Float64Range(-180, 179).Draw(t, "west").(float64)
        east  := rapid.Float64Range(west+0.001, 180).Draw(t, "east").(float64)
        south := rapid.Float64Range(-90, 89).Draw(t, "south").(float64)
        north := rapid.Float64Range(south+0.001, 90).Draw(t, "north").(float64)
        minZ  := rapid.IntRange(0, 10).Draw(t, "minZoom").(int)
        maxZ  := rapid.IntRange(minZ, minZ+3).Draw(t, "maxZoom").(int)

        bounds := []float64{west, south, east, north}
        estimate, err := estimateTilesInternal(bounds, minZ, maxZ)
        require.NoError(t, err)

        actual := countTilesActual(bounds, minZ, maxZ)
        if actual > 0 {
            diff := math.Abs(float64(estimate.TileCount-actual)) / float64(actual)
            require.LessOrEqual(t, diff, 0.05)
        }
    })
}
```

### 单元测试覆盖范围

| 模块 | 测试重点 |
|------|---------|
| `app.go` | CreateDownloadTask 参数校验、EstimateTiles 边界值 |
| `types.go` | TaskManager 并发安全、状态转换 |
| `download.go` | buildLayersFromRequest、applyRequestConfig |
| `config.go`（新增） | SaveConfig/GetConfig round-trip、默认值回退 |
| 前端 `utils.js` | 格式化函数（速度、大小、时间） |
| 前端 `params.js` | 图层选择验证、缩放级别验证 |

### 集成测试覆盖范围

| 场景 | 验证内容 |
|------|---------|
| 完整下载流程 | 创建任务 → 进度推送 → 完成 → 文件存在 |
| 暂停/恢复流程 | 暂停后进度停止 → 恢复后继续 |
| 取消流程 | 取消后文件保留 |
| 多任务并发 | 多个任务同时运行不互相干扰 |
| 配置持久化 | 修改配置 → 重启 → 配置生效 |

### 前端测试

前端使用 Vitest（与 Vite 生态一致）进行单元测试：

```bash
# 单次运行（CI 环境）
npx vitest --run
```

测试重点：
- `utils.js` 中的格式化函数（纯函数，适合属性测试）
- 参数验证逻辑（`validateParams`）
- 任务状态映射（`STATUS_LABELS`）
