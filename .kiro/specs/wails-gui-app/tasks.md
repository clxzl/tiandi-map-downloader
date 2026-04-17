# 实现计划：Wails GUI 桌面应用（天地图瓦片下载器）

## 概述

将现有 Tiler 命令行工具升级为 Wails v2 GUI 桌面应用。后端复用现有下载引擎（`task.go`、`download.go`、`tile.go`），重点扩展数据模型、API 层和事件推送；前端从现有 `frontend/` 基础上模块化重构，使用原生 JS + Vite，不引入 Vue/React 框架。

## 任务

- [x] 1. 扩展后端数据模型（types.go）
  - [x] 1.1 扩展 `DownloadRequest`，新增 `LayerType`、`Name` 字段，`URL` 改为由后端生成
    - 在 `types.go` 中为 `DownloadRequest` 添加 `LayerType string` 字段
    - 保留 `URL` 字段（向后兼容），后续由 `app.go` 根据 `LayerType` 填充
    - _需求：2.4、4.3_

  - [x] 1.2 扩展 `DownloadTask`，新增 `Name`、`LayerType`、`Current`、`Total`、`Speed`、`OutputDir`、`Error` 字段
    - 在 `types.go` 中补充缺失字段，状态值扩展为 `pending/running/paused/completed/failed/cancelled`
    - _需求：5.2、5.3、5.4、5.5_

  - [x] 1.3 新增 `TileEstimate`、`AppConfig`、`OutputFileInfo`、`TaskProgressEvent` 结构体
    - `TileEstimate`：`TileCount int64`、`EstimatedSize int64`、`MinZoom int`、`MaxZoom int`
    - `AppConfig`：`Workers int`、`OutputDirectory string`、`TimeDelay int`，含 `DefaultConfig` 变量
    - `OutputFileInfo`：`Name`、`Path`、`Size`、`ModTime`、`IsDir`
    - `TaskProgressEvent`：用于 Wails 事件推送的 payload 结构体
    - _需求：8.1、9.2、10.3_

  - [x] 1.4 扩展 `TaskManager`，新增任务控制方法
    - 实现 `PauseTask(id string) error`、`ResumeTask(id string) error`、`CancelTask(id string) error`
    - 实现 `ClearCompleted() int`、`FilterByStatus(status string) []*DownloadTask`
    - 通过操作 `task.pause`、`task.play`、`task.abort` channel 实现控制（复用 `task.go` 现有 channel）
    - _需求：6.2、6.4、6.7、7.2、7.5_

  - [ ]* 1.5 为 `TaskManager` 并发安全和状态转换编写单元测试
    - 测试 `PauseTask`/`ResumeTask`/`CancelTask` 的状态转换正确性
    - 测试并发调用 `AddTask`/`UpdateTask`/`GetAllTasks` 无数据竞争
    - _需求：6.2、6.4、6.7_

- [x] 2. 天地图 URL 构建与任务创建（app.go）
  - [x] 2.1 在 `app.go` 中定义天地图常量和 URL 模板映射
    - 定义 `TiandituToken` 常量和 `TiandituURLTemplates map[string]string`（img_w/cia_w/vec_w/cva_w）
    - 实现 `buildTiandituURL(template string, t maptile.Tile) string`，用 `(t.X+t.Y)%8` 替换 `{s}`
    - _需求：2.1、2.6_

  - [x] 2.2 重构 `CreateDownloadTask`，支持按 `LayerType` 生成 URL，并触发 Wails 事件推送
    - 校验 `LayerType` 合法性（必须为四种之一），根据 `LayerType` 从模板映射中填充 `req.URL`
    - 校验 `bounds` 长度为 4、`minZoom <= maxZoom`，否则返回 error
    - 在 `runDownload` goroutine 中通过 `task.OnProgress` 回调调用 `runtime.EventsEmit(a.ctx, "task:progress", TaskProgressEvent{...})`
    - 更新 `DownloadTask` 的 `Name`、`LayerType`、`OutputDir` 字段
    - _需求：2.4、4.1、4.2、4.3、5.1_

  - [ ]* 2.3 为 `CreateDownloadTask` 参数校验编写单元测试
    - 测试 `LayerType` 非法时返回 error
    - 测试 `bounds` 长度不为 4 时返回 error
    - 测试 `minZoom > maxZoom` 时返回 error
    - _需求：3.3、4.2_

- [x] 3. 新增任务控制 API（app.go）
  - [x] 3.1 实现 `PauseTask`、`ResumeTask`、`CancelTask` Wails 绑定方法
    - 委托给 `TaskManager` 对应方法，更新任务状态并通过 `runtime.EventsEmit` 推送状态变更事件
    - `CancelTask` 完成后保留已下载文件（不删除）
    - _需求：6.2、6.4、6.7、6.8_

  - [x] 3.2 实现 `ClearCompletedTasks` Wails 绑定方法
    - 调用 `TaskManager.ClearCompleted()`，仅移除 `completed` 和 `cancelled` 状态的任务
    - 若存在运行中任务则跳过，返回实际清除数量
    - _需求：7.5、7.6_

  - [ ]* 3.3 为任务控制 API 编写单元测试
    - 测试暂停非存在任务返回 error
    - 测试 `ClearCompletedTasks` 不影响运行中任务
    - _需求：6.2、7.5_

- [x] 4. 瓦片估算 API（app.go + download.go）
  - [x] 4.1 实现 `estimateTilesInternal(bounds []float64, minZoom, maxZoom int) (*TileEstimate, error)` 内部函数
    - 复用 `tilecover.CollectionCount` 算法（与 `task.go` 中 `NewTask` 使用相同逻辑）
    - 计算 `EstimatedSize = TileCount * 20 * 1024`
    - _需求：10.1、10.3、10.4_

  - [x] 4.2 实现 `EstimateTiles(bounds []float64, minZoom, maxZoom int) (*TileEstimate, error)` Wails 绑定方法
    - 调用 `estimateTilesInternal`，校验参数合法性
    - _需求：10.1、10.2_

  - [ ]* 4.3 为 `EstimateTiles` 编写属性测试（Property 11 & 12）
    - **属性 11：存储空间估算一致性**
      - 对任意瓦片数量 N，验证 `TileEstimate.estimatedSize == N * 20 * 1024`
      - **验证：需求 10.3**
    - **属性 12：估算算法与下载算法一致性**
      - 对任意有效边界和缩放级别，`EstimateTiles` 返回值与 `tilecover` 实际计算误差 ≤ 5%
      - **验证：需求 10.4**
    - 使用 `pgregory.net/rapid` 库，每个属性最少 100 次迭代

- [x] 5. 配置管理（新增 config.go）
  - [x] 5.1 创建 `config.go`，实现配置读写逻辑
    - 定义 `DefaultConfig`（workers=4, outputDirectory="output", timeDelay=50）
    - 实现 `loadConfig() (*AppConfig, error)`：从 `conf.toml` 读取，失败时返回 `DefaultConfig`
    - 实现 `saveConfig(config AppConfig) error`：写入 `conf.toml`（仅覆盖 `task.workers`、`output.directory`、`task.timedelay` 三个键）
    - _需求：8.2、8.3、8.4_

  - [x] 5.2 在 `app.go` 中实现 `GetConfig`、`SaveConfig`、`ResetConfig` Wails 绑定方法
    - `GetConfig`：调用 `loadConfig()`，失败时返回 `DefaultConfig` 并在响应中标记使用默认值
    - `SaveConfig`：调用 `saveConfig()`，失败时返回 error
    - `ResetConfig`：将 `DefaultConfig` 写入 `conf.toml`
    - _需求：8.1、8.2、8.3、8.4、8.5_

  - [ ]* 5.3 为配置管理编写属性测试（Property 10）
    - **属性 10：配置读写 Round-Trip**
      - 对任意有效 `AppConfig`（workers ∈ [1,20]，outputDirectory 非空），`SaveConfig` 后 `GetConfig` 返回值相等
      - **验证：需求 8.2、8.3**
    - 使用 `pgregory.net/rapid` 库，最少 100 次迭代

- [x] 6. 文件系统 API（app.go）
  - [x] 6.1 实现 `SelectOutputDirectory` Wails 绑定方法
    - 调用 `runtime.OpenDirectoryDialog`，用户取消时返回空字符串（不报错）
    - _需求：3.6_

  - [x] 6.2 实现 `OpenDirectory(path string) error` Wails 绑定方法
    - 调用系统文件管理器打开目录（Windows: `explorer`，macOS: `open`，Linux: `xdg-open`）
    - _需求：7.4、9.3_

  - [x] 6.3 实现 `GetOutputFiles() ([]*OutputFileInfo, error)` Wails 绑定方法
    - 扫描当前配置的 `outputDirectory`，返回一级子目录列表（名称、大小、修改时间）
    - _需求：9.1、9.2_

- [ ] 7. 检查点：后端 API 完整性验证
  - 确保所有 Wails 绑定方法编译通过（`wails build` 或 `go build`）
  - 确保所有单元测试和属性测试通过
  - 确保 `wailsjs/go/main/App.js` 自动生成文件包含所有新增方法

- [x] 8. 前端基础设施重构
  - [x] 8.1 重构 `frontend/index.html`，实现双栏布局和完整 DOM 结构
    - 左侧参数面板（38%宽）：任务名称、图层选择、缩放级别、并发数、输出目录、估算信息、开始下载按钮、任务列表
    - 右侧地图区域（62%宽）：Leaflet 地图容器
    - 底部状态栏：版本号、运行中任务数、总下载瓦片数
    - 引入 Leaflet CSS/JS（本地 npm 包，不用 CDN）
    - _需求：11.1、11.2、11.4、11.5_

  - [x] 8.2 创建 `frontend/src/utils.js`，实现格式化工具函数
    - `formatSpeed(tilesPerSec)` → `"12 瓦片/秒"`
    - `formatSize(bytes)` → `"1.2 MB"`
    - `formatDuration(ms)` → `"2分30秒"`
    - `formatProgress(current, total)` → `"1234/5678"`
    - `STATUS_LABELS` 映射：`{pending:"等待中", running:"下载中", paused:"已暂停", completed:"已完成", failed:"已失败", cancelled:"已取消"}`
    - _需求：5.3、5.4、5.5、5.6_

  - [ ]* 8.3 为 `utils.js` 格式化函数编写 Vitest 单元测试
    - 测试 `formatSize` 边界值（0、1023、1024、1048576）
    - 测试 `formatDuration` 各时间段
    - 测试 `STATUS_LABELS` 覆盖所有合法状态值（对应属性 6）
    - _需求：5.3_

  - [x] 8.4 创建 `frontend/src/events.js`，封装 Wails 事件监听
    - 实现 `onTaskProgress(handler)` 订阅 `task:progress` 事件
    - 实现 `onTaskStatusChange(handler)` 订阅 `task:status` 事件
    - 在 `main.js` 中统一注册，避免重复订阅
    - _需求：5.1_

  - [x] 8.5 重构 `frontend/src/main.js` 为模块化入口
    - 移除现有轮询逻辑，改为事件驱动
    - 导入并初始化 `map.js`、`params.js`、`tasks.js`、`config.js`、`files.js`、`events.js`
    - 实现应用全局状态对象 `AppState`
    - 实现窗口关闭前检查运行中任务的确认对话框（需求 11.8）
    - _需求：11.6、11.8_

  - [x] 8.6 在 `frontend/package.json` 中添加 Vitest 开发依赖
    - 添加 `"vitest": "^1.0.0"` 到 `devDependencies`
    - 添加 `"test": "vitest --run"` 到 `scripts`
    - _需求：（测试基础设施）_

- [x] 9. 前端地图组件（frontend/src/map.js）
  - [x] 9.1 创建 `frontend/src/map.js`，实现天地图底图初始化
    - 使用天地图影像图层（img_w）作为固定预览底图（含内置 Token）
    - 地图默认视图：南京（32.06, 118.78），缩放级别 10
    - 3 秒内完成初始化（Leaflet 同步加载）
    - _需求：1.1、1.2_

  - [x] 9.2 实现矩形区域绘制功能
    - 集成 `leaflet-draw` 矩形工具，禁用其他绘制工具
    - 绘制完成后更新 `AppState.currentBounds`，精度保留 6 位小数
    - 支持编辑已绘制矩形（实时更新坐标）
    - 删除矩形时清空 `AppState.currentBounds` 并禁用下载按钮
    - _需求：1.3、1.4、1.5、1.6、1.7_

  - [x] 9.3 实现地图上的估算结果叠加显示
    - 在选区矩形上方显示 Leaflet Tooltip，内容为预估瓦片数
    - 缩放级别或选区变化时自动更新 Tooltip
    - _需求：1.8_

  - [ ]* 9.4 为坐标精度编写属性测试（Property 1）
    - **属性 1：坐标精度保持**
      - 对任意有效矩形边界，经区域选择流程后参数面板显示精度 ≥ 6 位小数
      - **验证：需求 1.3**
    - 使用 Vitest + fast-check 库（前端属性测试）

- [x] 10. 前端参数面板（frontend/src/params.js）
  - [x] 10.1 创建 `frontend/src/params.js`，实现图层多选控件
    - 渲染四个图层复选框（影像图默认勾选）
    - 每个图层旁显示对应 URL 模板（只读）
    - 未勾选任何图层时禁用下载按钮并显示提示
    - _需求：2.1、2.2、2.3、2.5_

  - [x] 10.2 实现缩放级别输入和实时估算
    - 最小/最大缩放级别输入框（范围 0–20）
    - `minZoom > maxZoom` 时显示错误提示并高亮字段
    - 缩放级别或选区变化时，防抖 200ms 后调用 `EstimateTiles` 并更新估算显示
    - 显示格式：`预估 N 张瓦片 / 约 X MB`
    - _需求：3.2、3.3、3.5、10.1、10.2、10.3_

  - [x] 10.3 实现并发数、输出目录、任务名称控件
    - 并发数输入框（范围 1–20），默认值从 `GetConfig` 读取
    - 输出目录：显示当前路径 + "浏览"按钮（调用 `SelectOutputDirectory`）
    - 任务名称输入框，默认值"地图下载任务"
    - _需求：3.1、3.4、3.6、3.7_

  - [x] 10.4 实现"开始下载"按钮逻辑
    - 点击时校验所有必填参数（区域、图层、任务名称），缺失时高亮对应字段
    - 校验通过后，为每个选中图层调用 `CreateDownloadTask`，生成独立任务 ID
    - 下载中禁用按钮，所有任务完成后恢复
    - _需求：4.1、4.2、4.3、4.4、4.6_

  - [ ]* 10.5 为参数验证逻辑编写 Vitest 单元测试（Property 3 & 4）
    - **属性 3：缩放级别验证**
      - 对任意 `minZoom > maxZoom` 的整数对，验证请求被拒绝且不创建任务
      - **验证：需求 3.3**
    - **属性 4：参数缺失时字段高亮**
      - 对任意缺失必填参数的请求，验证对应字段被高亮且不创建任务
      - **验证：需求 4.2**

- [x] 11. 前端任务列表（frontend/src/tasks.js）
  - [x] 11.1 创建 `frontend/src/tasks.js`，实现任务列表渲染
    - 订阅 `task:progress` 事件，实时更新对应任务条目
    - 每个任务条目显示：任务名称、图层类型、状态标签、进度条（0–100%）、已下载/总数、速度
    - 任务按创建时间降序排列（最新优先）
    - _需求：5.2、5.3、5.4、5.5、7.3_

  - [x] 11.2 实现任务控制按钮（暂停/恢复/取消）
    - 运行中显示"暂停"按钮，已暂停显示"恢复"按钮
    - 运行中或已暂停显示"取消"按钮，点击后弹出确认对话框
    - 按钮可见性与任务状态严格对应（对应属性 7）
    - _需求：6.1、6.2、6.3、6.4、6.5、6.6_

  - [x] 11.3 实现任务完成/失败状态显示
    - 已完成：显示总耗时和输出目录路径（可点击打开）
    - 已失败：显示具体错误信息
    - _需求：5.6、5.7、7.4_

  - [x] 11.4 实现任务列表筛选和清除功能
    - 状态筛选标签页：全部、运行中、已完成、已失败
    - "清除已完成"按钮调用 `ClearCompletedTasks`
    - _需求：7.2、7.5_

  - [ ]* 11.5 为任务列表逻辑编写 Vitest 单元测试（Property 5、6、7、8、9）
    - **属性 5：进度值范围约束**
      - 对任意进度更新事件，验证显示值 `0 ≤ progress ≤ 100` 且为整数
      - **验证：需求 5.2**
    - **属性 6：状态文字映射完备性**
      - 对任意合法状态值，验证 `STATUS_LABELS[status]` 非空且为中文
      - **验证：需求 5.3**
    - **属性 7：取消按钮可见性与状态一致**
      - 对任意任务状态，验证取消按钮可见性当且仅当状态为 running 或 paused
      - **验证：需求 6.5**
    - **属性 8：任务列表筛选正确性**
      - 对任意状态过滤器，验证筛选结果中所有任务状态均符合过滤条件
      - **验证：需求 7.2**
    - **属性 9：任务列表时间排序**
      - 对任意包含 2+ 任务的列表，验证按最新优先排序后相邻任务满足时间降序
      - **验证：需求 7.3**

- [x] 12. 前端配置面板（frontend/src/config.js）
  - [x] 12.1 创建 `frontend/src/config.js`，实现配置面板 UI 和逻辑
    - 启动时调用 `GetConfig` 加载配置，`conf.toml` 不存在时显示"使用默认配置"提示
    - 提供并发数（1–20）和默认输出目录输入控件
    - "保存配置"按钮调用 `SaveConfig`，失败时显示错误提示
    - "恢复默认"按钮调用 `ResetConfig`
    - 未保存关闭时弹出确认对话框
    - _需求：8.1、8.2、8.3、8.4、8.5、8.6_

- [x] 13. 前端输出文件面板（frontend/src/files.js）
  - [x] 13.1 创建 `frontend/src/files.js`，实现输出文件列表
    - 调用 `GetOutputFiles` 获取文件列表，显示名称、大小、修改时间
    - 点击条目调用 `OpenDirectory` 打开系统文件管理器
    - 提供"刷新"按钮手动重新扫描
    - 任务完成事件触发自动刷新（订阅 `task:progress` 中 status=completed 的事件）
    - _需求：9.1、9.2、9.3、9.4、9.5_

- [x] 14. 前端状态栏（main.js 集成）
  - [x] 14.1 实现底部状态栏实时更新
    - 显示应用版本号（从 `GetConfig` 或硬编码 `v0.3.0`）
    - 运行中任务数：订阅 `task:progress` 事件，统计 status=running 的任务数
    - 总下载瓦片数：累计所有任务的 `current` 值
    - _需求：11.4_

  - [x] 14.2 实现全局错误处理和加载指示器
    - `window.addEventListener('unhandledrejection', ...)` 兜底错误处理，显示用户友好对话框
    - 后端调用超过 300ms 时显示加载指示器
    - _需求：11.3、11.6_

  - [x] 14.3 实现首次启动引导提示
    - 检查 `localStorage` 中是否存在 `guided` 标记
    - 首次启动显示简短使用引导（可关闭），关闭后写入标记
    - _需求：11.7_

- [ ] 15. 前端多图层任务创建验证（Property 2）
  - [ ]* 15.1 为多图层任务数量一致性编写 Vitest 属性测试（Property 2）
    - **属性 2：多图层任务数量一致性**
      - 对任意非空图层子集（1–4 个），验证调用 `CreateDownloadTask` 后新增任务数等于选中图层数
      - **验证：需求 2.4**
    - 使用 mock `CreateDownloadTask`，测试前端调用逻辑

- [x] 16. 集成与收尾
  - [x] 16.1 在 `gui.go` 中确认 Wails 窗口配置（最小尺寸 1200×800 已设置）
    - 确认 `OnBeforeClose` 回调已注册（或在前端通过 `runtime.WindowSetOnTop` 处理关闭确认）
    - _需求：11.2、11.8_

  - [x] 16.2 在 `app.go` 的 `startup` 方法中初始化配置并预加载任务列表
    - 调用 `loadConfig()` 并将配置应用到 viper
    - _需求：8.3_

  - [x] 16.3 清理临时文件和遗留代码
    - 移除 `server.go` 中与 Web UI 相关的路由（如不再需要）
    - 确认 `frontend/src/main.js` 中不再有轮询逻辑
    - _需求：（代码整洁）_

- [ ] 17. 最终检查点：确保所有测试通过
  - 运行 `go test ./...` 确保所有 Go 单元测试和属性测试通过
  - 运行 `cd frontend && npm run test` 确保所有前端 Vitest 测试通过
  - 运行 `wails build` 确保完整构建成功
  - 如有问题，向用户反馈并等待确认

## 注意事项

- 标注 `*` 的子任务为可选测试任务，可跳过以加快 MVP 进度
- 每个任务均引用具体需求条款，确保可追溯性
- 后端复用现有 `task.go`、`download.go`、`tile.go`，不做破坏性修改
- 前端不引入 Vue/React，保持原生 JS + Vite 风格
- 属性测试使用 Go 端 `pgregory.net/rapid`，前端使用 `vitest` + `@fast-check/vitest`
- 天地图 Token 内置于代码中，不暴露给用户配置
