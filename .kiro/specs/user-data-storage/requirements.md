# 需求文档

## 简介

本功能为 Tiler 桌面应用（Wails + Go + 前端 JS）引入持久化用户数据存储能力。当前应用所有运行时数据（下载任务历史、应用配置、用户偏好）均保存在内存中，应用重启后全部丢失。本功能通过在本地引入结构化存储层，使任务历史、配置和用户偏好在会话间得以保留，提升用户体验和工作连续性。

## 词汇表

- **Storage**：负责读写持久化数据的存储模块（`internal/storage` 包）
- **TaskRecord**：一条已持久化的下载任务历史记录
- **AppConfig**：应用级配置，包含并发数、输出目录、请求延迟等参数
- **UserPreference**：用户界面偏好，包含上次使用的地图范围、缩放级别、图层类型等
- **DataStore**：Storage 模块管理的本地 SQLite 数据库文件
- **Session**：从应用启动到关闭的一次完整运行周期
- **Migration**：数据库 Schema 版本升级操作

---

## 需求

### 需求 1：任务历史持久化

**用户故事：** 作为用户，我希望下载任务历史在应用重启后仍然可见，以便追踪历史下载记录和输出文件位置。

#### 验收标准

1. WHEN 一个下载任务状态变更为 `completed`、`failed` 或 `cancelled`，THE Storage SHALL 将该任务的 TaskRecord 写入 DataStore。
2. WHEN 应用启动，THE Storage SHALL 从 DataStore 加载所有 TaskRecord 并恢复到任务管理器。
3. THE Storage SHALL 为每条 TaskRecord 保存以下字段：任务 ID、任务名称、图层类型、最终状态、进度百分比、已下载瓦片数、总瓦片数、输出目录路径、开始时间、结束时间、错误信息。
4. WHEN 用户执行"清除已完成任务"操作，THE Storage SHALL 同步从 DataStore 中删除对应的 TaskRecord。
5. THE Storage SHALL 保留最近 500 条 TaskRecord；WHEN TaskRecord 数量超过 500 条，THE Storage SHALL 删除最旧的记录直至数量不超过 500 条。

---

### 需求 2：应用配置持久化

**用户故事：** 作为用户，我希望修改的应用配置（并发数、输出目录、请求延迟）在重启后自动恢复，避免每次重新设置。

#### 验收标准

1. WHEN 用户保存配置，THE Storage SHALL 将 AppConfig 写入 DataStore，覆盖已有记录。
2. WHEN 应用启动，THE Storage SHALL 从 DataStore 读取 AppConfig；IF DataStore 中不存在 AppConfig，THEN THE Storage SHALL 返回内置默认配置。
3. THE AppConfig SHALL 包含以下字段：并发下载线程数（workers，范围 1–32）、输出目录路径（outputDirectory）、请求间隔毫秒数（timeDelay，范围 0–5000）。
4. IF AppConfig 中任意字段值超出合法范围，THEN THE Storage SHALL 将该字段重置为对应默认值并记录警告日志。
5. WHEN 用户执行重置配置操作，THE Storage SHALL 将 DataStore 中的 AppConfig 替换为内置默认配置。

---

### 需求 3：用户界面偏好持久化

**用户故事：** 作为用户，我希望上次使用的地图范围、缩放级别和图层类型在重启后自动恢复，减少重复操作。

#### 验收标准

1. WHEN 用户在地图上选择下载范围并提交任务，THE Storage SHALL 将当前地图边界（west、south、east、north）和缩放级别保存为 UserPreference。
2. WHEN 应用启动，THE Storage SHALL 从 DataStore 读取 UserPreference 并通过 Wails 绑定接口返回给前端。
3. THE UserPreference SHALL 包含以下字段：上次地图边界（bounds: [west, south, east, north]）、上次最小缩放级别（minZoom）、上次最大缩放级别（maxZoom）、上次选择的图层类型（layerType）。
4. IF DataStore 中不存在 UserPreference，THEN THE Storage SHALL 返回默认偏好（bounds: 中国大陆范围 [73, 3, 136, 54]，minZoom: 8，maxZoom: 12，layerType: "img_w"）。
5. WHEN 用户偏好写入失败，THE Storage SHALL 记录错误日志，THE 应用 SHALL 继续正常运行而不向用户显示错误弹窗。

---

### 需求 4：DataStore 初始化与 Schema 管理

**用户故事：** 作为开发者，我希望 DataStore 能够自动初始化并支持版本升级，以便未来安全地扩展数据结构。

#### 验收标准

1. WHEN 应用首次启动且 DataStore 文件不存在，THE Storage SHALL 在用户数据目录下创建 DataStore 文件并初始化所有数据表。
2. THE Storage SHALL 将 DataStore 文件存储在操作系统标准用户数据目录下（Windows: `%APPDATA%\tiler\`，macOS: `~/Library/Application Support/tiler/`，Linux: `~/.local/share/tiler/`）。
3. THE Storage SHALL 维护一个 `schema_version` 表，记录当前 Schema 版本号。
4. WHEN 应用启动时检测到 DataStore 的 Schema 版本低于当前版本，THE Storage SHALL 按版本顺序依次执行 Migration 脚本将 Schema 升级到当前版本。
5. IF Migration 执行失败，THEN THE Storage SHALL 回滚本次 Migration，记录错误日志，并以只读模式启动应用（禁用写入操作，不影响读取和下载功能）。
6. THE Storage SHALL 复用现有 `internal/storage` 包，在其中扩展用户数据存储能力，不引入新的顶层包。

---

### 需求 5：数据完整性与并发安全

**用户故事：** 作为用户，我希望在多任务并发下载时数据不会损坏或丢失，保证存储可靠性。

#### 验收标准

1. WHILE 多个下载任务并发运行，THE Storage SHALL 保证每次写操作的原子性，不产生数据竞争或部分写入。
2. THE Storage SHALL 对所有写操作使用数据库事务；IF 事务提交失败，THEN THE Storage SHALL 回滚该事务并返回错误。
3. WHEN 应用异常退出（崩溃、强制关闭），THE Storage SHALL 保证已提交事务的数据不丢失，未提交事务的数据自动回滚。
4. THE Storage SHALL 在 DataStore 连接上启用 WAL（Write-Ahead Logging）日志模式，以支持并发读写。
5. WHEN 读取 DataStore 失败（文件损坏、权限不足），THE Storage SHALL 记录错误日志并向调用方返回明确的错误信息，THE 应用 SHALL 降级为无持久化模式继续运行。
