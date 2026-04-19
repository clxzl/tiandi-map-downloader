# 实现计划：行政区划选择（map-region-selection）

## 概述

按照设计文档，分五个阶段实现两级联动行政区划选择功能：
1. 后端扩展 `UserPreference` 结构体
2. 新建 `region.js` 核心模块（DataV API 客户端 + BoundingBox 计算 + 状态管理）
3. 扩展 `map.js` 增加区划高亮图层
4. 扩展 `params.js` 联动清除区划状态
5. 扩展 `index.html` 新增两级联动下拉 UI，并在 `main.js` 中完成初始化串联

所有属性测试使用 `fast-check`，单元测试使用 `Vitest`，测试文件位于 `frontend/src/__tests__/`。

## 任务

- [x] 1. 后端：扩展 UserPreference 结构体
  - 在 `internal/storage/user_preference.go` 的 `UserPreference` 结构体中新增字段：
    ```go
    SelectedRegionAdcode string `json:"selectedRegionAdcode,omitempty"`
    ```
  - `DefaultUserPreference` 无需修改（零值即为空字符串，符合 omitempty 语义）
  - 验证向后兼容：旧数据库中无此字段时，反序列化后为空字符串，不影响现有功能
  - _需求：6.1、6.2、6.4_

- [x] 2. 前端：安装 fast-check 并配置测试环境
  - 在 `frontend/` 目录下执行 `npm install --save-dev fast-check@3.22.0`，将其写入 `package.json` devDependencies
  - 在 `frontend/` 目录下创建 `frontend/src/__tests__/` 目录（新建占位文件 `.gitkeep` 或直接创建测试文件）
  - 确认 `frontend/package.json` 中 `"test": "vitest --run"` 脚本已存在
  - _需求：测试基础设施_

- [x] 3. 前端：新建 region.js — GeoAtlas 客户端与 BoundingBox 计算
  - 新建 `frontend/src/region.js`，实现以下内部函数：
    - `fetchProvinces()` — 调用 `https://geo.datav.aliyun.com/areas/bound/100000_full.json`，优先读 `sessionStorage['datav_provinces']` 缓存，返回 FeatureCollection
    - `fetchCities(provinceAdcode)` — 调用 `https://geo.datav.aliyun.com/areas/bound/{adcode}_full.json`，优先读 `sessionStorage['datav_cities_{adcode}']` 缓存，返回 FeatureCollection
    - `computeBBoxFromFeature(feature)` — 优先使用 `feature.bbox`，否则递归遍历 geometry 坐标，返回 `[west, south, east, north]`，精度 6 位小数
    - `_extractCoords(geometry)` — 递归提取 Point/MultiPoint/LineString/MultiLineString/Polygon/MultiPolygon/GeometryCollection 的所有坐标点
  - 两个 fetch 函数在 HTTP 错误或网络异常时均应 `throw`（返回被拒绝的 Promise），不返回空列表
  - _需求：1.1、1.2、1.4、2.1、2.2、2.3、2.5_

  - [ ]* 3.1 为 computeBBoxFromFeature 编写属性测试
    - **属性 4：BoundingBox 正确性与精度**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机 GeoJSON Feature（Point/Polygon/MultiPolygon），验证：
      1. 所有坐标点均在 `[west, east]` × `[south, north]` 范围内
      2. `west < east` 且 `south < north`（坐标点不全相同时）
      3. 每个坐标值小数位数 ≤ 6
    - **验证：需求 2.1、2.2、2.3、2.5**

  - [ ]* 3.2 为 fetchProvinces/fetchCities 错误处理编写属性测试
    - **属性 2：无效输入返回错误**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 使用 `vi.stubGlobal('fetch', ...)` mock fetch，生成各种错误响应（4xx/5xx/网络异常/格式错误 JSON），验证 Promise 被拒绝
    - **验证：需求 1.4、2.4**

- [x] 4. 前端：新建 region.js — Region Selector UI 与状态管理
  - 在 `frontend/src/region.js` 中继续实现以下内部状态和公开 API：
    - 内部状态：`selectedProvince`、`selectedCity`、`isLoadingProvinces`、`isLoadingCities`、`_boundsCallback`、`_mapOverlayFns`
    - `initRegionSelector(boundsCallback, mapOverlayFns)` — 初始化，绑定省份/城市 `<select>` 的 `change` 事件，绑定清除按钮和重试按钮
    - `getSelectedRegion()` — 返回当前选中的 RegionEntry（城市优先，无城市则返回省份）或 `null`
    - `clearRegionSelection()` — 清除选中状态、重置下拉、隐藏清除按钮、调用 `mapOverlayFns.clearRegionOverlay()`
    - `restoreRegionSelection(adcode)` — 加载省份列表，找到匹配 adcode 的 Feature，恢复选中状态并调用 boundsCallback 和 setRegionOverlay；adcode 无效时静默忽略
    - `selectCity(entry)` — 设置 ActiveBounds、调用 boundsCallback、调用 setRegionOverlay、调用 SaveUserPreference
    - `renderProvinceOptions(features)` — 清空并填充 `#provinceSelect` 的 `<option>`
    - `renderCityOptions(features)` — 清空并填充 `#citySelect` 的 `<option>`，启用城市下拉
    - 加载状态管理：加载中显示 `#regionLoading`，禁用对应 `<select>`；完成后恢复
    - 错误处理：失败时显示 `#regionError` + `#regionErrorMsg`，隐藏 `#regionLoading`
  - _需求：1.5、3.1、3.2、3.3、3.4、3.5、4.1、4.2、4.3、6.1、6.2、6.4_

  - [ ]* 4.1 为 RegionEntry 字段完整性编写属性测试
    - **属性 1：RegionEntry 字段完整性**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机有效 GeoJSON FeatureCollection（DataV 格式），验证解析出的每个 RegionEntry 均有非空 `adcode`、`name`、`level`，且 `adcode` 在列表中唯一
    - **验证：需求 1.1**

  - [ ]* 4.2 为 RegionList 层级排序编写属性测试
    - **属性 3：RegionList 层级排序**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机混合省市 FeatureCollection，验证排序后所有 `level === "province"` 条目的索引小于所有 `level === "city"` 条目的索引
    - **验证：需求 1.5**

  - [ ]* 4.3 为省份列表渲染完整性编写属性测试
    - **属性 5：省份列表渲染完整性**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机省份 RegionList，调用 `renderProvinceOptions`，验证 `#provinceSelect` 中 `<option>` 数量（不含占位项）等于列表长度，且每个 option 文本等于对应 `name`
    - **验证：需求 3.2**

  - [ ]* 4.4 为区划选择触发 boundsCallback 编写属性测试
    - **属性 6：区划选择触发 boundsCallback**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机有效城市 RegionEntry，调用 `selectCity(entry)`，验证 boundsCallback 被调用恰好一次，且参数等于 `computeBBoxFromFeature(entry.feature)`
    - **验证：需求 4.1、4.3**

  - [ ]* 4.5 为区划选择持久化编写属性测试
    - **属性 10：区划选择持久化**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机有效城市 RegionEntry，调用 `selectCity(entry)`，验证 `SaveUserPreference` 被调用，且参数中 `selectedRegionAdcode === entry.adcode`
    - **验证：需求 6.1**

- [x] 5. 检查点 — 核心模块单元验证
  - 确保所有测试通过，ask the user if questions arise.

- [x] 6. 前端：扩展 map.js — 区划高亮图层
  - 在 `frontend/src/map.js` 中新增模块级变量 `let regionLayer = null`
  - 新增并导出 `setRegionOverlay(geojsonGeometry)` 函数：
    - 先调用 `clearRegionOverlay()` 清除旧图层
    - 使用 `L.geoJSON(geojsonGeometry, { style: { color: '#2196F3', weight: 2, fillColor: '#2196F3', fillOpacity: 0.1 } })` 创建图层并添加到 `mapInstance`
    - 调用 `mapInstance.fitBounds(regionLayer.getBounds())`
  - 新增并导出 `clearRegionOverlay()` 函数：
    - 若 `regionLayer` 存在，调用 `mapInstance.removeLayer(regionLayer)` 并置 `null`
  - _需求：5.1、5.2、5.3、5.4、5.5_

  - [ ]* 6.1 为连续区划选择只保留最后一个高亮图层编写属性测试
    - **属性 9：连续区划选择只保留最后一个高亮图层**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - Mock `mapInstance`，生成两次随机区划选择，验证第二次选择后地图上只有一个区划图层
    - **验证：需求 5.3**

- [x] 7. 前端：扩展 params.js — 手动框选联动清除区划状态
  - 在 `frontend/src/params.js` 中：
    - 新增 `import { clearRegionSelection } from './region.js'`
    - 在 `setBounds(bounds)` 函数中，当 `bounds !== null` 时调用 `clearRegionSelection()`
    - 在 `_scheduleSavePref()` 的 pref 对象中新增 `selectedRegionAdcode: ''`（手动框选时清除持久化 adcode）
  - _需求：4.4、6.5_

  - [ ]* 7.1 为手动框选清除区划状态编写属性测试
    - **属性 7：手动框选清除区划状态**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成任意已选中的区划状态，触发 `setBounds(bounds)`（bounds != null），验证 `getSelectedRegion()` 返回 `null`，且 `clearRegionOverlay` 被调用
    - **验证：需求 4.4、5.4**

  - [ ]* 7.2 为手动框选清除区划持久化 adcode 编写属性测试
    - **属性 13：手动框选清除区划持久化 adcode**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成任意手动框选操作（`setBounds(bounds)`，bounds != null），验证 `SaveUserPreference` 被调用，且参数中 `selectedRegionAdcode` 为空字符串
    - **验证：需求 6.5**

- [x] 8. 前端：扩展 params.js — 清除手动框选恢复区划 BoundingBox
  - 在 `frontend/src/params.js` 中：
    - 新增 `import { getSelectedRegion } from './region.js'`（与任务 7 合并导入）
    - 在 `setBounds(bounds)` 函数中，当 `bounds === null` 时：
      - 调用 `getSelectedRegion()` 获取当前选中区划
      - 若存在选中区划，从其 feature 重新计算 BoundingBox 并设置为 `currentBounds`，更新坐标显示，启用下载按钮
  - _需求：4.5_

  - [ ]* 8.1 为清除手动框选恢复区划 BoundingBox 编写属性测试
    - **属性 8：清除手动框选恢复区划 BoundingBox**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成任意已选中的城市 RegionEntry，清除手动框选（`setBounds(null)`），验证 `currentBounds` 恢复为 `computeBBoxFromFeature(entry.feature)` 的返回值，且城市名称显示保持不变
    - **验证：需求 4.5**

- [x] 9. 前端：扩展 index.html — 新增两级联动下拉 UI
  - 在 `frontend/index.html` 的"下载区域"表单组（`<div class="form-group">` 包含 `<label>下载区域</label>` 的那个）中，在 `<div class="bounds-box">` 之前插入以下 HTML：
    ```html
    <!-- 两级联动区划选择 -->
    <div class="region-selector" id="regionSelector">
        <div class="region-row">
            <select id="provinceSelect" class="region-select">
                <option value="">-- 选择省份 --</option>
            </select>
            <select id="citySelect" class="region-select" disabled>
                <option value="">-- 选择城市 --</option>
            </select>
            <button class="btn-icon btn-clear-region" id="btnClearRegion"
                    style="display:none" title="清除区划选择">✕</button>
        </div>
        <div class="region-loading" id="regionLoading" style="display:none">加载中...</div>
        <div class="region-error" id="regionError" style="display:none">
            <span id="regionErrorMsg">加载失败</span>
            <button class="btn-retry" id="btnRetryRegion">重试</button>
        </div>
    </div>
    ```
  - 将 `#boundsHint` 的文本更新为"请在地图上绘制矩形框选区域，或选择行政区划"
  - 将 `#boundsError` 的文本更新为"请先在地图上框选下载区域或选择行政区划"
  - _需求：3.1、3.2、3.4、3.5_

- [x] 10. 前端：在 CSS 中添加区划选择器样式
  - 在 `frontend/src/styles/components.css` 中新增以下样式规则：
    - `.region-selector` — 布局容器，`margin-bottom: 8px`
    - `.region-row` — flex 布局，`gap: 6px`，`align-items: center`
    - `.region-select` — 与现有 `select` 样式一致，`flex: 1`，`min-width: 0`
    - `.region-loading` — 小字提示，`font-size: 12px`，`color: var(--grey)`
    - `.region-error` — 错误提示行，flex 布局，`color: var(--danger)`，`font-size: 12px`
    - `.btn-retry` — 小型重试按钮，`padding: 2px 8px`，`font-size: 12px`
    - `.btn-clear-region` — 清除按钮，`padding: 2px 6px`，`cursor: pointer`
  - _需求：3.1、3.4、3.5_

- [x] 11. 前端：在 main.js 中串联 region.js 初始化与偏好恢复
  - 在 `frontend/src/main.js` 中：
    - 新增 `import { initRegionSelector, restoreRegionSelection } from './region.js'`
    - 新增 `import { setRegionOverlay, clearRegionOverlay } from './map.js'`
    - 在 `initMap(...)` 调用之后，调用 `initRegionSelector(setBounds, { setRegionOverlay, clearRegionOverlay })`
    - 在 `restorePreference()` 调用之后，从 `GetUserPreference()` 获取 `pref.selectedRegionAdcode`，若非空则调用 `restoreRegionSelection(pref.selectedRegionAdcode)`
  - _需求：6.2、6.3、6.4_

  - [ ]* 11.1 为持久化恢复正确性编写属性测试
    - **属性 11：持久化恢复正确性**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机有效城市 adcode（存在于 mock RegionList 中），调用 `restoreRegionSelection(adcode)`，验证 boundsCallback 被调用且参数等于对应 Feature 的 `computeBBoxFromFeature` 返回值
    - **验证：需求 6.2**

  - [ ]* 11.2 为无效持久化 adcode 静默忽略编写属性测试
    - **属性 12：无效持久化 adcode 静默忽略**
    - 测试文件：`frontend/src/__tests__/region.property.test.js`
    - 生成随机不在 RegionList 中的 adcode，调用 `restoreRegionSelection(adcode)`，验证不抛出异常，`getSelectedRegion()` 返回 `null`
    - **验证：需求 6.4**

- [x] 12. 最终检查点 — 完整功能验证
  - 确保所有测试通过，ask the user if questions arise.

## 备注

- 标有 `*` 的子任务为可选属性测试，可跳过以加快 MVP 交付
- 每个任务均引用了具体的需求条款，确保可追溯性
- 属性测试需要 `fast-check` 库（任务 2 安装）
- 后端改动仅限 `internal/storage/user_preference.go`，无需新增 Go 方法
- DataV GeoAtlas API 为公开接口，前端直接调用，无需后端代理
- `region.js` 通过依赖注入（`mapOverlayFns` 参数）与 `map.js` 解耦，便于单元测试
