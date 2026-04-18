# 实现计划：用户数据持久化存储（user-data-storage）

## 概述

在现有 `internal/storage` 包中扩展 SQLite 持久化层，新增 `datastore.go`、`task_record.go`、`app_config.go`、`user_preference.go` 四个文件，并修改 `app.go` 和 `internal/task/download.go` 完成集成。整体采用"失败静默降级"策略，存储故障不影响核心下载功能。

## 任务

- [x] 1. 实现 DataStore 核心初始化模块
  - 新建 `internal/storage/datastore.go`
  - 定义 `DataStore` 结构体（含 `*sql.DB`、`readOnly bool`、`sync.RWMutex`）
  - 实现 `GetDataStorePath()` 跨平台路径函数（Windows `%APPDATA%`、macOS `~/Library/Application Support`、Linux `~/.local/share`）
  - 实现内部 `initDataStoreAt(path string)` 函数，供生产代码和测试共用
  - 实现 `InitDataStore()` 公开入口，调用 `initDataStoreAt` 并处理目录创建
  - 实现 `Close()` 和 `IsReadOnly()` 方法
  - 启用 WAL 模式：`PRAGMA journal_mode=WAL`
  - _需求：4.1、4.2、5.4_

- [x] 2. 实现 Schema 管理与 Migration 机制
  - 在 `datastore.go` 中定义 `migration` 结构体和 `migrations` 切片
  - 实现版本 1 的 Migration SQL（创建 `schema_version`、`task_records`、`app_config`、`user_preferences` 四张表及索引）
  - 实现 `runMigrations(db *sql.DB)` 函数：读取当前版本、筛选待执行 migration、在独立事务中执行、失败时回滚并设置 `readOnly = true`
  - 在 `initDataStoreAt` 中调用 `runMigrations`
  - _需求：4.3、4.4、4.5_

  - [ ]* 2.1 为 Migration 机制编写单元测试
    - `TestInitDataStore_CreatesFile`：首次初始化创建文件和所有表
    - `TestInitDataStore_WALMode`：验证 `PRAGMA journal_mode` 返回 `"wal"`
    - `TestMigration_Rollback`：注入失败 migration，验证版本号不变且进入只读模式
    - `TestDataStore_ReadOnlyMode`：只读模式下写操作返回错误
    - _需求：4.3、4.4、4.5_

  - [ ]* 2.2 为 Migration 版本单调递增编写属性测试
    - **属性 7：Migration 版本单调递增**
    - 对任意旧版本号 v（0 ≤ v < currentVersion），从版本 v 的 DataStore 执行 Migration 后，`schema_version` 中版本号应等于 currentVersion，且所有目标表均存在
    - **验证：需求 4.4**

- [x] 3. 实现 TaskRecord 持久化模块
  - 新建 `internal/storage/task_record.go`
  - 定义 `TaskRecord` 结构体（含所有字段，时间字段使用 `time.Time`）
  - 实现 `SaveTaskRecord(record TaskRecord) error`（upsert，写入后自动调用 `TrimTaskRecords(500)`）
  - 实现 `LoadAllTaskRecords() ([]TaskRecord, error)`（按 `start_time DESC` 排序）
  - 实现 `DeleteTaskRecords(ids []string) error`（批量删除，使用事务）
  - 实现 `TrimTaskRecords(maxRecords int) error`（删除最旧记录，保持总数 ≤ maxRecords）
  - 所有写操作使用显式事务，失败时回滚
  - 时间字段使用 RFC3339 格式序列化/反序列化
  - _需求：1.1、1.2、1.3、1.4、1.5、5.1、5.2_

  - [ ]* 3.1 为 TaskRecord 编写属性测试（Round-trip 一致性）
    - **属性 1：TaskRecord 写入读取一致性（Round-trip）**
    - 对任意一组 TaskRecord（随机字段值），写入后读取，返回集合应与写入集合在所有字段上完全一致
    - **验证：需求 1.1、1.2、1.3**

  - [ ]* 3.2 为 DeleteTaskRecords 编写属性测试
    - **属性 2：清除后记录不存在**
    - 对任意一组已写入的 TaskRecord ID，调用 `DeleteTaskRecords` 后，DataStore 中不应再存在这些 ID 对应的记录
    - **验证：需求 1.4**

  - [ ]* 3.3 为 TrimTaskRecords 编写属性测试
    - **属性 3：记录数量上限不变量**
    - 对任意数量 N（N > 500）的 TaskRecord 写入，调用 `TrimTaskRecords(500)` 后，记录总数应 ≤ 500，且保留的是按 StartTime 最新的 500 条
    - **验证：需求 1.5**

  - [ ]* 3.4 为并发写入编写属性测试
    - **属性 8：并发写入原子性**
    - 对任意 N 个并发 goroutine 同时写入不同 ID 的 TaskRecord，所有写操作完成后，DataStore 中应包含全部 N 条记录，无重复、无丢失
    - **验证：需求 5.1、5.2**

- [x] 4. 检查点 — 确保所有测试通过
  - 确保所有测试通过，如有问题请向用户反馈。

- [x] 5. 实现 AppConfig 持久化模块
  - 新建 `internal/storage/app_config.go`
  - 实现 `SaveAppConfig(cfg config.AppConfig) error`：写入前对字段进行范围校验（Workers: 1–32，TimeDelay: 0–5000，OutputDirectory 非空），越界字段重置为默认值并记录 Warn 日志，使用事务写入
  - 实现 `LoadAppConfig() (config.AppConfig, error)`：读取后同样进行范围校验，若记录不存在则返回 `config.DefaultConfig`
  - _需求：2.1、2.2、2.3、2.4、2.5_

  - [ ]* 5.1 为 AppConfig 编写单元测试
    - `TestLoadAppConfig_DefaultWhenEmpty`：空 DataStore 返回 DefaultConfig
    - `TestResetAppConfig`：重置后读取返回 DefaultConfig
    - _需求：2.2、2.5_

  - [ ]* 5.2 为 AppConfig 编写属性测试（Round-trip 一致性）
    - **属性 4：AppConfig 写入读取一致性（Round-trip）**
    - 对任意合法范围内的 AppConfig（Workers ∈ [1,32]，TimeDelay ∈ [0,5000]，OutputDirectory 非空），写入后读取，返回值应与写入值在所有字段上完全一致
    - **验证：需求 2.1、2.2、2.3**

  - [ ]* 5.3 为 AppConfig 越界修正编写属性测试
    - **属性 5：AppConfig 字段越界自动修正**
    - 对任意包含越界字段的 AppConfig（Workers < 1 或 > 32，TimeDelay < 0 或 > 5000），写入后读取，越界字段应被重置为默认值，合法字段应保持不变
    - **验证：需求 2.4**

- [x] 6. 实现 UserPreference 持久化模块
  - 新建 `internal/storage/user_preference.go`
  - 定义 `UserPreference` 结构体（`Bounds [4]float64`、`MinZoom int`、`MaxZoom int`、`LayerType string`）
  - 定义 `DefaultUserPreference`（bounds: [73,3,136,54]，minZoom: 8，maxZoom: 12，layerType: "img_w"）
  - 实现 `SaveUserPreference(pref UserPreference) error`：将 UserPreference JSON 序列化后写入 `user_preferences` 表（id=1 单行 upsert），写入失败时记录 Error 日志并返回错误，不 panic
  - 实现 `LoadUserPreference() (UserPreference, error)`：读取并反序列化，若记录不存在则返回 `DefaultUserPreference`
  - _需求：3.1、3.2、3.3、3.4、3.5_

  - [ ]* 6.1 为 UserPreference 编写单元测试
    - `TestLoadUserPreference_DefaultWhenEmpty`：空 DataStore 返回 DefaultUserPreference
    - `TestSaveUserPreference_WriteFailure`：写入失败时返回错误不 panic
    - _需求：3.4、3.5_

  - [ ]* 6.2 为 UserPreference 编写属性测试（Round-trip 一致性）
    - **属性 6：UserPreference 写入读取一致性（Round-trip）**
    - 对任意 UserPreference（随机 bounds、minZoom、maxZoom、layerType），写入后读取，返回值应与写入值在所有字段上完全一致
    - **验证：需求 3.1、3.2、3.3**

- [x] 7. 检查点 — 确保所有测试通过
  - 确保所有测试通过，如有问题请向用户反馈。

- [x] 8. 集成 DataStore 到 app.go
  - 在 `App` 结构体中添加 `dataStore *storage.DataStore` 字段
  - 修改 `startup()` 方法：调用 `storage.InitDataStore()`，失败时记录 Warn 日志（`dataStore` 为 nil，降级运行）；加载持久化 AppConfig 并写入 viper；调用 `LoadAllTaskRecords()` 恢复历史任务到 `manager`；调用 `LoadUserPreference()` 缓存偏好
  - 修改 `SaveConfig()` 方法：在原有 viper 写入后，若 `dataStore != nil` 则调用 `dataStore.SaveAppConfig()`，失败时记录 Warn 日志
  - 修改 `ResetConfig()` 方法：在原有逻辑后，若 `dataStore != nil` 则调用 `dataStore.SaveAppConfig(config.DefaultConfig)`
  - 修改 `ClearCompletedTasks()` 方法：在内存清除后，若 `dataStore != nil` 则调用 `dataStore.DeleteTaskRecords(ids)`
  - 新增 `GetUserPreference() (*storage.UserPreference, error)` Wails 绑定方法
  - 新增 `SaveUserPreference(pref storage.UserPreference) error` Wails 绑定方法
  - 修改 `CreateDownloadTask()` 方法：提交任务时若 `dataStore != nil` 则调用 `dataStore.SaveUserPreference()`
  - _需求：1.2、2.1、2.2、2.5、3.1、3.2、4.1_

- [x] 9. 集成 DataStore 到 task/download.go
  - 修改 `Run()` 函数签名，增加 `ds *storage.DataStore` 参数（可为 nil）
  - 在任务状态变更为 `completed`、`failed`、`cancelled` 时，若 `ds != nil` 则调用 `ds.SaveTaskRecord()` 将 `DownloadTask` 转换为 `TaskRecord` 并写入
  - 同步更新 `app.go` 中调用 `task.Run()` 的位置，传入 `a.dataStore`
  - _需求：1.1、1.3_

- [x] 10. 在 main.go 中注册新增 Wails 绑定方法
  - 确认 `GetUserPreference` 和 `SaveUserPreference` 已通过 Wails 绑定暴露给前端
  - 运行 `wails generate module` 更新 `frontend/src/wailsjs/go/main/App.js` 和 `App.d.ts`
  - _需求：3.2_

- [x] 11. 最终检查点 — 确保所有测试通过
  - 运行 `go build ./...` 确认编译无误
  - 运行 `go test ./internal/storage/...` 确认所有测试通过
  - 确保所有测试通过，如有问题请向用户反馈。

## 备注

- 标有 `*` 的子任务为可选项，可跳过以加快 MVP 交付
- 所有测试使用 `t.TempDir()` 隔离，不依赖真实用户数据目录
- 属性测试使用 `pgregory.net/rapid` 库（需在 `go.mod` 中添加依赖）
- 每个属性测试注释格式：`// Feature: user-data-storage, Property N: <属性描述>`
- DataStore 初始化失败时 `dataStore` 为 nil，所有调用方需先判空再操作
- 各任务均可独立编译验证，无悬空代码
