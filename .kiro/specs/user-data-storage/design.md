# 技术设计文档：用户数据持久化存储（user-data-storage）

## 概述

本设计为 Tiler 桌面应用（Wails + Go + 前端 JS）引入本地持久化存储层，使下载任务历史、应用配置和用户界面偏好在会话间得以保留。

**核心决策：** 在现有 `internal/storage` 包中扩展，使用 SQLite（`github.com/mattn/go-sqlite3` 已在 `go.mod` 中）作为本地 DataStore，不引入新的顶层包。

**设计原则：**
- 存储层对上层透明：失败时降级为无持久化模式，不影响下载功能
- 复用已有 SQLite 依赖，不引入额外依赖
- 并发安全：WAL 模式 + 事务保证多任务并发写入的原子性
- 跨平台：DataStore 路径遵循各 OS 标准用户数据目录约定

---

## 架构

### 整体分层

```
┌─────────────────────────────────────────────┐
│              Wails 前端 (JS)                 │
└──────────────────┬──────────────────────────┘
                   │ Wails 绑定调用
┌──────────────────▼──────────────────────────┐
│              app.go (根包)                   │
│  startup() / SaveConfig() / GetPrefs() ...  │
└──────┬───────────┬──────────────┬───────────┘
       │           │              │
┌──────▼──────┐ ┌──▼──────────┐ ┌▼────────────────────────────┐
│internal/task│ │internal/    │ │internal/storage              │
│  Manager    │ │config       │ │  ┌─────────────────────────┐ │
│  (内存状态) │ │  (viper)    │ │  │  DataStore (新增)        │ │
└──────┬──────┘ └─────────────┘ │  │  - InitDataStore()       │ │
       │                        │  │  - SaveTaskRecord()      │ │
       │  状态变更时持久化       │  │  - LoadAllTaskRecords()  │ │
       └────────────────────────►  │  - SaveAppConfig()       │ │
                                │  │  - LoadAppConfig()       │ │
                                │  │  - SaveUserPreference()  │ │
                                │  │  - LoadUserPreference()  │ │
                                │  └──────────┬──────────────┘ │
                                │             │                 │
                                │  ┌──────────▼──────────────┐ │
                                │  │  SQLite DataStore 文件   │ │
                                │  │  (WAL 模式)              │ │
                                │  └─────────────────────────┘ │
                                └─────────────────────────────┘
```

### DataStore 文件路径（跨平台）

| 操作系统 | 路径 |
|---------|------|
| Windows | `%APPDATA%\tiler\tiler.db` |
| macOS   | `~/Library/Application Support/tiler/tiler.db` |
| Linux   | `~/.local/share/tiler/tiler.db` |

路径通过 `os.UserConfigDir()`（Windows/macOS）和 `os.UserHomeDir()`（Linux）获取，无需第三方库。

### 与现有代码的集成点

1. **`app.go` → `startup()`**：调用 `storage.InitDataStore()` 初始化，加载持久化配置和偏好
2. **`app.go` → `SaveConfig()`**：同时写入 viper 和 DataStore
3. **`app.go` → `ResetConfig()`**：同时重置 viper 和 DataStore
4. **`task/download.go` → `Run()`**：任务完成/失败/取消时调用 `storage.SaveTaskRecord()`
5. **`app.go` → `ClearCompletedTasks()`**：同时从内存和 DataStore 删除记录
6. **`app.go` → `CreateDownloadTask()`**：提交任务时保存 UserPreference

---

## 组件与接口

### `internal/storage` 包新增文件结构

```
internal/storage/
├── storage.go          # 现有：MBTiles 存储工具函数（不修改）
├── datastore.go        # 新增：DataStore 初始化、Schema 管理
├── task_record.go      # 新增：TaskRecord CRUD
├── app_config.go       # 新增：AppConfig 持久化
└── user_preference.go  # 新增：UserPreference 持久化
```

### `datastore.go` — 核心接口

```go
// DataStore 封装用户数据 SQLite 连接，线程安全
type DataStore struct {
    db       *sql.DB
    readOnly bool   // Migration 失败时进入只读模式
    mu       sync.RWMutex
}

// InitDataStore 初始化 DataStore：创建文件、建表、执行 Migration
// 返回 DataStore 实例；若初始化失败则返回只读降级实例
func InitDataStore() (*DataStore, error)

// Close 关闭数据库连接
func (ds *DataStore) Close() error

// IsReadOnly 返回是否处于只读降级模式
func (ds *DataStore) IsReadOnly() bool

// GetDataStorePath 返回当前平台的 DataStore 文件路径
func GetDataStorePath() (string, error)
```

### `task_record.go` — TaskRecord 接口

```go
// TaskRecord 持久化的下载任务历史记录
type TaskRecord struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    LayerType   string    `json:"layerType"`
    Status      string    `json:"status"`
    Progress    float64   `json:"progress"`
    Current     int64     `json:"current"`
    Total       int64     `json:"total"`
    OutputDir   string    `json:"outputDir"`
    StartTime   time.Time `json:"startTime"`
    EndTime     time.Time `json:"endTime"`
    ErrorMsg    string    `json:"errorMsg"`
}

// SaveTaskRecord 写入或更新一条 TaskRecord（upsert）
// 写入后自动触发 TrimTaskRecords 保持上限 500 条
func (ds *DataStore) SaveTaskRecord(record TaskRecord) error

// LoadAllTaskRecords 加载所有 TaskRecord，按 StartTime 降序
func (ds *DataStore) LoadAllTaskRecords() ([]TaskRecord, error)

// DeleteTaskRecords 按 ID 列表批量删除 TaskRecord
func (ds *DataStore) DeleteTaskRecords(ids []string) error

// TrimTaskRecords 删除最旧的记录，保持总数不超过 maxRecords（500）
func (ds *DataStore) TrimTaskRecords(maxRecords int) error
```

### `app_config.go` — AppConfig 接口

```go
// SaveAppConfig 将 AppConfig 写入 DataStore（覆盖）
// 写入前对字段值进行范围校验，越界字段重置为默认值
func (ds *DataStore) SaveAppConfig(cfg config.AppConfig) error

// LoadAppConfig 从 DataStore 读取 AppConfig
// 若不存在则返回 config.DefaultConfig
// 读取后对字段值进行范围校验，越界字段重置为默认值
func (ds *DataStore) LoadAppConfig() (config.AppConfig, error)
```

字段合法范围：

| 字段 | 范围 | 默认值 |
|------|------|--------|
| Workers | 1–32 | 4 |
| TimeDelay | 0–5000 | 50 |
| OutputDirectory | 非空字符串 | "output" |

### `user_preference.go` — UserPreference 接口

```go
// UserPreference 用户界面偏好
type UserPreference struct {
    Bounds    [4]float64 `json:"bounds"`    // [west, south, east, north]
    MinZoom   int        `json:"minZoom"`
    MaxZoom   int        `json:"maxZoom"`
    LayerType string     `json:"layerType"`
}

// DefaultUserPreference 默认用户偏好（中国大陆范围）
var DefaultUserPreference = UserPreference{
    Bounds:    [4]float64{73, 3, 136, 54},
    MinZoom:   8,
    MaxZoom:   12,
    LayerType: "img_w",
}

// SaveUserPreference 将 UserPreference 写入 DataStore（覆盖）
// 写入失败时记录日志并返回错误，不 panic
func (ds *DataStore) SaveUserPreference(pref UserPreference) error

// LoadUserPreference 从 DataStore 读取 UserPreference
// 若不存在则返回 DefaultUserPreference
func (ds *DataStore) LoadUserPreference() (UserPreference, error)
```

### `app.go` 修改点

```go
type App struct {
    ctx       context.Context
    manager   *task.Manager
    dataStore *storage.DataStore  // 新增
}

func NewApp() *App {
    return &App{
        manager: task.NewManager(),
        // dataStore 在 startup() 中初始化
    }
}

// startup 新增：初始化 DataStore，加载持久化数据
func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    ds, err := storage.InitDataStore()
    if err != nil {
        log.Warnf("DataStore init failed, running without persistence: %v", err)
    }
    a.dataStore = ds
    // 加载持久化配置
    // 加载历史任务记录
    // 加载用户偏好
}

// GetUserPreference 新增 Wails 绑定方法
func (a *App) GetUserPreference() (*storage.UserPreference, error)

// SaveUserPreference 新增 Wails 绑定方法
func (a *App) SaveUserPreference(pref storage.UserPreference) error
```

---

## 数据模型

### SQLite Schema（版本 1）

```sql
-- Schema 版本管理
CREATE TABLE IF NOT EXISTS schema_version (
    version     INTEGER NOT NULL,
    applied_at  TEXT    NOT NULL  -- RFC3339 时间戳
);

-- 任务历史记录
CREATE TABLE IF NOT EXISTS task_records (
    id          TEXT    PRIMARY KEY,
    name        TEXT    NOT NULL,
    layer_type  TEXT    NOT NULL,
    status      TEXT    NOT NULL,
    progress    REAL    NOT NULL DEFAULT 0,
    current     INTEGER NOT NULL DEFAULT 0,
    total       INTEGER NOT NULL DEFAULT 0,
    output_dir  TEXT    NOT NULL DEFAULT '',
    start_time  TEXT    NOT NULL,  -- RFC3339
    end_time    TEXT    NOT NULL DEFAULT '',
    error_msg   TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_task_records_start_time ON task_records(start_time DESC);

-- 应用配置（单行，key-value）
CREATE TABLE IF NOT EXISTS app_config (
    key     TEXT PRIMARY KEY,
    value   TEXT NOT NULL
);

-- 用户界面偏好（单行 JSON）
CREATE TABLE IF NOT EXISTS user_preferences (
    id      INTEGER PRIMARY KEY CHECK (id = 1),  -- 只允许一行
    data    TEXT    NOT NULL  -- JSON 序列化的 UserPreference
);
```

### Schema Migration 机制

```go
// migration 定义单次 Schema 升级
type migration struct {
    version int
    up      string  // SQL 语句（可包含多条，用 ; 分隔）
}

// migrations 按版本号升序排列
var migrations = []migration{
    {
        version: 1,
        up: `
            CREATE TABLE IF NOT EXISTS schema_version (...);
            CREATE TABLE IF NOT EXISTS task_records (...);
            CREATE TABLE IF NOT EXISTS app_config (...);
            CREATE TABLE IF NOT EXISTS user_preferences (...);
            INSERT INTO schema_version (version, applied_at) VALUES (1, ?);
        `,
    },
    // 未来版本在此追加
}
```

Migration 执行流程：
1. 读取 `schema_version` 表中的当前版本（若表不存在则版本为 0）
2. 筛选所有 `version > currentVersion` 的 migration，按版本号升序执行
3. 每个 migration 在独立事务中执行；失败时回滚并进入只读模式
4. 全部成功后更新 `schema_version`

### 时间存储格式

所有时间字段使用 RFC3339 格式（`time.RFC3339`）存储为 TEXT，读取时解析为 `time.Time`。

---

## 正确性属性

*属性是在系统所有有效执行中都应成立的特征或行为——本质上是对系统应做什么的形式化陈述。属性是人类可读规范与机器可验证正确性保证之间的桥梁。*

### 属性 1：TaskRecord 写入读取一致性（Round-trip）

*对任意* 一组 TaskRecord（包含所有字段的随机值），将其写入 DataStore 后再读取，返回的记录集合应与写入的集合在所有字段上完全一致。

**验证：需求 1.1、1.2、1.3**

### 属性 2：清除后记录不存在

*对任意* 一组已写入 DataStore 的 TaskRecord ID，调用 DeleteTaskRecords 后，DataStore 中不应再存在这些 ID 对应的记录。

**验证：需求 1.4**

### 属性 3：记录数量上限不变量

*对任意* 数量 N（N > 500）的 TaskRecord 写入操作，调用 TrimTaskRecords 后，DataStore 中的记录总数应 ≤ 500，且保留的是按 StartTime 最新的 500 条。

**验证：需求 1.5**

### 属性 4：AppConfig 写入读取一致性（Round-trip）

*对任意* 合法范围内的 AppConfig（Workers ∈ [1,32]，TimeDelay ∈ [0,5000]，OutputDirectory 非空），写入 DataStore 后读取，返回值应与写入值在所有字段上完全一致。

**验证：需求 2.1、2.2、2.3**

### 属性 5：AppConfig 字段越界自动修正

*对任意* 包含越界字段的 AppConfig（Workers < 1 或 > 32，TimeDelay < 0 或 > 5000），写入后读取，越界字段应被重置为对应默认值，合法字段应保持不变。

**验证：需求 2.4**

### 属性 6：UserPreference 写入读取一致性（Round-trip）

*对任意* UserPreference（随机 bounds、minZoom、maxZoom、layerType），写入 DataStore 后读取，返回值应与写入值在所有字段上完全一致。

**验证：需求 3.1、3.2、3.3**

### 属性 7：Migration 版本单调递增

*对任意* 旧版本号 v（0 ≤ v < currentVersion），从版本 v 的 DataStore 执行 Migration 后，schema_version 表中的版本号应等于 currentVersion，且所有目标表均存在。

**验证：需求 4.4**

### 属性 8：并发写入原子性

*对任意* N 个并发 goroutine 同时向 DataStore 写入不同 ID 的 TaskRecord，所有写操作完成后，DataStore 中应包含全部 N 条记录，无重复、无丢失、无部分写入。

**验证：需求 5.1、5.2**

---

## 错误处理

### 降级策略

存储层采用"失败静默降级"策略，确保存储故障不影响核心下载功能：

| 场景 | 处理方式 |
|------|---------|
| DataStore 初始化失败 | 记录 Warn 日志，`dataStore` 为 nil，所有存储调用跳过 |
| Migration 失败 | 回滚事务，记录 Error 日志，进入只读模式（`readOnly = true`） |
| 写入操作失败（只读模式） | 立即返回错误，记录 Warn 日志，不 panic |
| 读取操作失败 | 返回默认值 + 错误，记录 Error 日志 |
| DataStore 文件损坏 | 返回错误，调用方降级为无持久化模式 |

### 调用方防御模式

`app.go` 中所有存储调用均需检查 `dataStore` 是否为 nil：

```go
func (a *App) SaveConfig(cfg config.AppConfig) error {
    // 1. 写入 viper（原有逻辑，始终执行）
    if err := config.Save(cfg); err != nil {
        return err
    }
    // 2. 写入 DataStore（可选，失败不影响返回）
    if a.dataStore != nil {
        if err := a.dataStore.SaveAppConfig(cfg); err != nil {
            log.Warnf("persist config failed: %v", err)
        }
    }
    return nil
}
```

### 并发安全

- `DataStore` 结构体内置 `sync.RWMutex`：读操作使用 `RLock`，写操作使用 `Lock`
- SQLite 连接启用 WAL 模式（`PRAGMA journal_mode=WAL`），支持并发读写
- 所有写操作包裹在显式事务中，失败时自动回滚

---

## 测试策略

### 单元测试（示例测试）

针对具体场景和边界条件：

- `TestInitDataStore_CreatesFile`：首次初始化创建文件和所有表
- `TestInitDataStore_WALMode`：验证 `PRAGMA journal_mode` 返回 `"wal"`
- `TestGetDataStorePath_Platform`：验证各平台路径格式正确
- `TestLoadAppConfig_DefaultWhenEmpty`：空 DataStore 返回 DefaultConfig
- `TestLoadUserPreference_DefaultWhenEmpty`：空 DataStore 返回 DefaultUserPreference
- `TestResetAppConfig`：重置后读取返回 DefaultConfig
- `TestSaveUserPreference_WriteFailure`：写入失败时返回错误不 panic
- `TestMigration_Rollback`：注入失败 migration，验证版本号不变
- `TestDataStore_ReadOnlyMode`：只读模式下写操作返回错误

### 属性测试（Property-Based Testing）

使用 [`pgregory.net/rapid`](https://github.com/pgregory/rapid) 作为 PBT 库（纯 Go，无 CGO 依赖，与 `go-sqlite3` 兼容）。每个属性测试运行最少 100 次迭代。

> **注意：** 若项目已有偏好的 PBT 库，可替换为 `github.com/leanovate/gopter` 或 `github.com/flyingmutant/rapid`。

```go
// 属性 1：TaskRecord Round-trip
// Feature: user-data-storage, Property 1: TaskRecord 写入读取一致性
func TestProperty_TaskRecord_RoundTrip(t *testing.T) {
    rapid.Check(t, func(t *rapid.T) {
        records := generateRandomTaskRecords(t)
        ds := newTestDataStore(t)
        for _, r := range records {
            require.NoError(t, ds.SaveTaskRecord(r))
        }
        loaded, err := ds.LoadAllTaskRecords()
        require.NoError(t, err)
        assertTaskRecordsEqual(t, records, loaded)
    })
}

// 属性 3：记录数量上限
// Feature: user-data-storage, Property 3: 记录数量上限不变量
func TestProperty_TaskRecord_TrimLimit(t *testing.T) {
    rapid.Check(t, func(t *rapid.T) {
        n := rapid.IntRange(501, 1000).Draw(t, "n")
        ds := newTestDataStore(t)
        for i := 0; i < n; i++ {
            ds.SaveTaskRecord(generateTaskRecord(t, i))
        }
        require.NoError(t, ds.TrimTaskRecords(500))
        loaded, _ := ds.LoadAllTaskRecords()
        require.LessOrEqual(t, len(loaded), 500)
    })
}
```

每个属性测试对应设计文档中的一个属性，注释格式：
```
// Feature: user-data-storage, Property N: <属性描述>
```

### 集成测试

- `TestDataStore_CrashRecovery`：写入后模拟进程中断，重新打开验证已提交数据存在（验证需求 5.3）

### 测试辅助工具

```go
// newTestDataStore 创建使用临时目录的测试用 DataStore
func newTestDataStore(t *testing.T) *DataStore {
    t.Helper()
    dir := t.TempDir()
    ds, err := initDataStoreAt(filepath.Join(dir, "test.db"))
    require.NoError(t, err)
    t.Cleanup(func() { ds.Close() })
    return ds
}
```

所有测试使用 `t.TempDir()` 隔离，不依赖真实用户数据目录。
