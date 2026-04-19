# 设计文档：行政区划选择（map-region-selection）

## 概述

本功能为 Tiler 地图瓦片下载桌面应用新增"行政区划选择"能力。用户可以通过两级联动下拉（省份 → 城市）选择目标区域，系统自动从 DataV GeoAtlas（阿里云）公开 API 获取该区划的 GeoJSON 数据，计算地理边界框（BoundingBox），并将其作为下载范围，与现有手动矩形框选方式并存、互不干扰。

覆盖范围：**中国大陆省份 + 地级市**（不含区县级）。

### 设计目标

- **联网加载**：直接调用 DataV GeoAtlas 公开 API，无需本地 GeoJSON 文件，数据始终最新
- **零侵入**：不破坏现有手动框选流程，两种方式可自由切换
- **按需加载**：省份列表在应用启动时加载并缓存，城市列表在选择省份后按需加载
- **持久化**：区划选择状态（adcode）随用户偏好一起保存/恢复
- **无后端代理**：DataV GeoAtlas 为公开 API，前端直接调用，后端无需新增 GeoJSON 相关方法

### DataV GeoAtlas API

| 用途 | URL |
|------|-----|
| 全国省份列表（含边界） | `https://geo.datav.aliyun.com/areas/bound/100000_full.json` |
| 某省所有城市（含边界） | `https://geo.datav.aliyun.com/areas/bound/{省adcode}_full.json` |
| 单个区划边界 | `https://geo.datav.aliyun.com/areas/bound/{adcode}.json` |

**行政编码示例：** 100000=全国, 110000=北京, 120000=天津, 310000=上海, 320000=江苏, 330000=浙江

**Feature properties 结构：**
```json
{
  "adcode": "320000",
  "name": "江苏省",
  "center": [118.767413, 32.041544],
  "centroid": [119.368489, 33.013797],
  "childrenNum": 13,
  "level": "province",
  "parent": {"adcode": 100000},
  "subFeatureIndex": 0,
  "acroutes": [100000]
}
```

---

## 架构

### 整体数据流

```mermaid
sequenceDiagram
    participant UI as 前端 UI (region.js)
    participant API as DataV GeoAtlas API
    participant Cache as sessionStorage 缓存
    participant Map as map.js（地图图层）
    participant Params as params.js（下载面板）
    participant BE as 后端 App (app.go / UserPreference)

    Note over UI,Cache: 应用启动
    UI->>Cache: 检查省份缓存
    alt 缓存命中
        Cache-->>UI: 省份 FeatureCollection
    else 缓存未命中
        UI->>API: GET /areas/bound/100000_full.json
        API-->>UI: 省份 FeatureCollection
        UI->>Cache: 写入省份缓存
    end
    UI->>UI: 渲染省份下拉

    Note over UI,BE: 用户选择省份
    UI->>Cache: 检查城市缓存（按 adcode）
    alt 缓存命中
        Cache-->>UI: 城市 FeatureCollection
    else 缓存未命中
        UI->>API: GET /areas/bound/{省adcode}_full.json
        API-->>UI: 城市 FeatureCollection
        UI->>Cache: 写入城市缓存
    end
    UI->>UI: 渲染城市下拉

    Note over UI,BE: 用户选择城市
    UI->>UI: 从 GeoJSON Feature 计算 BoundingBox
    UI->>Params: setBounds(bbox)
    UI->>Map: setRegionOverlay(feature.geometry)
    UI->>BE: SaveUserPreference({selectedRegionAdcode})
```

### 模块职责

| 模块 | 位置 | 职责 |
|------|------|------|
| `GeoAtlas Client` | `frontend/src/region.js`（内部） | 调用 DataV API、管理 sessionStorage 缓存 |
| `Region Selector` | `frontend/src/region.js` | 两级联动下拉 UI、BoundingBox 计算、状态管理 |
| `Map Overlay` | `frontend/src/map.js`（扩展） | 区划边界高亮图层管理 |
| `Params Panel` | `frontend/src/params.js`（扩展） | 集成区划选择到下载面板 |
| `UserPreference` | `internal/storage/user_preference.go`（扩展） | 持久化 `selectedRegionAdcode` 字段 |

> **后端无需新增 GeoJSON 相关方法**。`GetRegionList`、`GetRegionBounds`、`GetRegionGeoJSON` 等方法均由前端直接调用 DataV API 实现，后端仅扩展 `UserPreference` 持久化字段。

---

## 组件与接口

### 前端：GeoAtlas Client（region.js 内部模块）

负责与 DataV GeoAtlas API 通信，管理缓存：

```javascript
// 内部常量
const DATAV_BASE = 'https://geo.datav.aliyun.com/areas/bound'
const CHINA_ADCODE = '100000'

// 获取省份列表（含 GeoJSON Feature），优先读缓存
async function fetchProvinces()  // → FeatureCollection

// 获取指定省份的城市列表（含 GeoJSON Feature），优先读缓存
async function fetchCities(provinceAdcode)  // → FeatureCollection

// sessionStorage 缓存键
// 省份：'datav_provinces'
// 城市：'datav_cities_{adcode}'
```

**缓存策略：**
- 省份列表：缓存到 `sessionStorage['datav_provinces']`，应用生命周期内有效
- 城市列表：按省份 adcode 缓存到 `sessionStorage['datav_cities_{adcode}']`，按需加载

### 前端：BoundingBox 计算

BoundingBox 直接从 GeoJSON Feature 的 `geometry` 坐标中计算，或优先使用 Feature 的 `bbox` 字段（如果存在）：

```javascript
/**
 * 从 GeoJSON Feature 计算 BoundingBox
 * @param {object} feature - GeoJSON Feature
 * @returns {[number, number, number, number]} [west, south, east, north]
 */
function computeBBoxFromFeature(feature) {
  // 优先使用 Feature.bbox 字段
  if (feature.bbox && feature.bbox.length === 4) {
    return feature.bbox.map(v => parseFloat(v.toFixed(6)))
  }
  // 否则遍历 geometry 坐标计算
  let west = Infinity, south = Infinity, east = -Infinity, north = -Infinity
  // 递归遍历所有坐标点...
  return [
    parseFloat(west.toFixed(6)),
    parseFloat(south.toFixed(6)),
    parseFloat(east.toFixed(6)),
    parseFloat(north.toFixed(6)),
  ]
}
```

### 前端：Region Selector（新文件）

新建 `frontend/src/region.js`，负责区划选择的全部 UI 逻辑：

```javascript
// 公开 API
export function initRegionSelector(boundsCallback)   // 初始化，注入 bounds 回调
export function getSelectedRegion()                   // 返回当前选中的 RegionEntry | null
export function clearRegionSelection()                // 清除选中状态（手动框选时调用）
export function restoreRegionSelection(adcode)        // 启动时恢复持久化的选中状态
```

**RegionEntry 数据结构（前端内部）：**
```javascript
// RegionEntry
{
  adcode: "320000",   // 行政编码（唯一标识符）
  name: "江苏省",     // 显示名称
  level: "province",  // "province" | "city"
  feature: {...}      // 原始 GeoJSON Feature（含 geometry，用于地图高亮）
}
```

**内部状态：**
- `selectedProvince: RegionEntry | null` — 当前选中的省份
- `selectedCity: RegionEntry | null` — 当前选中的城市（最终生效的区划）
- `isLoadingProvinces: boolean` — 省份加载状态
- `isLoadingCities: boolean` — 城市加载状态

### 前端：Map Overlay 扩展

在 `map.js` 中新增区划边界图层管理：

```javascript
// 新增导出函数
export function setRegionOverlay(geojsonGeometry)  // 绘制区划边界高亮，自动 fitBounds
export function clearRegionOverlay()                // 清除区划高亮图层
```

**实现方式：**
```javascript
let regionLayer = null

export function setRegionOverlay(geojsonGeometry) {
  clearRegionOverlay()
  regionLayer = L.geoJSON(geojsonGeometry, {
    style: {
      color: '#2196F3',
      weight: 2,
      fillColor: '#2196F3',
      fillOpacity: 0.1,
    }
  }).addTo(mapInstance)
  mapInstance.fitBounds(regionLayer.getBounds())
}

export function clearRegionOverlay() {
  if (regionLayer) {
    mapInstance.removeLayer(regionLayer)
    regionLayer = null
  }
}
```

**样式规范：**
- 区划边界：蓝色（`#2196F3`），线宽 2px，填充透明度 0.1
- 手动框选矩形：红色（`#ff4444`），线宽 3px，填充透明度 0.15（保持现有样式）

### 前端：Params Panel 扩展

在 `params.js` 的 `setBounds` 函数中增加区划状态联动：

```javascript
// 手动框选触发时，清除区划选择状态
export function setBounds(bounds) {
  // 现有逻辑...
  if (bounds !== null) {
    clearRegionSelection()  // 新增：清除区划高亮和选中状态
  }
}
```

---

## 数据模型

### RegionEntry（前端 JavaScript）

```javascript
{
  adcode: string,   // 行政编码，如 "320000"（唯一标识符）
  name: string,     // 显示名称，如 "江苏省"
  level: string,    // "province" | "city"
  feature: object   // 原始 GeoJSON Feature（含 geometry）
}
```

### UserPreference 扩展

在现有 `UserPreference` 结构体中新增字段：

```go
type UserPreference struct {
    // 现有字段...
    Bounds    [4]float64 `json:"bounds"`
    MinZoom   int        `json:"minZoom"`
    MaxZoom   int        `json:"maxZoom"`
    Layers    []string   `json:"layers"`
    TaskName  string     `json:"taskName"`
    Workers   int        `json:"workers"`
    OutputDir string     `json:"outputDir"`

    // 新增字段
    SelectedRegionAdcode string `json:"selectedRegionAdcode,omitempty"` // 上次选中的区划 adcode，空字符串表示无选中
}
```

> **向后兼容**：`omitempty` 标签确保旧版本数据库中无此字段时，反序列化后为零值（空字符串），不影响现有功能。

### HTML 结构（下载面板扩展）

在 `index.html` 的"下载区域"表单组中新增两级联动下拉：

```html
<div class="form-group">
    <label>下载区域</label>

    <!-- 新增：两级联动区划选择 -->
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

    <!-- 现有：手动框选提示 -->
    <div class="bounds-box" id="boundsBox">
        <span id="boundsHint">请在地图上绘制矩形框选区域，或选择行政区划</span>
        <div class="bounds-coords" id="boundsCoords" style="display:none"></div>
    </div>
    <div class="error-msg" id="boundsError">请先在地图上框选下载区域或选择行政区划</div>
</div>
```

---

## 正确性属性

*属性（Property）是在系统所有有效执行中都应成立的特征或行为——本质上是对系统应做什么的形式化陈述。属性是人类可读规范与机器可验证正确性保证之间的桥梁。*

### 属性 1：RegionEntry 字段完整性

*对任意* 从有效 GeoJSON FeatureCollection（DataV API 格式）解析出的 RegionList，其中每个 RegionEntry 都应包含非空的 `adcode`、`name`、`level` 字段，且 `adcode` 在列表中唯一。

**验证：需求 1.1**

---

### 属性 2：无效输入返回错误

*对任意* 格式错误的 JSON 响应、HTTP 错误状态码（4xx/5xx）或网络超时，`fetchProvinces` 和 `fetchCities` 应返回被拒绝的 Promise（抛出错误），而非返回空列表或 null。

**验证：需求 1.4、2.4**

---

### 属性 3：RegionList 层级排序

*对任意* 包含省级和市级条目的 RegionList，所有省级（`level === "province"`）条目的索引应小于所有市级（`level === "city"`）条目的索引。

**验证：需求 1.5**

---

### 属性 4：BoundingBox 正确性与精度

*对任意* 包含 N 个坐标点的 GeoJSON Feature，`computeBBoxFromFeature` 返回的 `[west, south, east, north]` 应满足：
1. 对所有坐标点 `(lng, lat)`，均有 `west ≤ lng ≤ east` 且 `south ≤ lat ≤ north`
2. `west < east` 且 `south < north`（当坐标点不全相同时）
3. 每个坐标值的小数位数不超过 6 位

**验证：需求 2.1、2.2、2.3、2.5**

---

### 属性 5：省份列表渲染完整性

*对任意* 省份 RegionList，`renderProvinceOptions` 渲染后 `<select id="provinceSelect">` 中的 `<option>` 数量（不含占位项）应等于 RegionList 的长度，且每个 `<option>` 的文本内容等于对应 RegionEntry 的 `name`。

**验证：需求 3.2**

---

### 属性 6：区划选择触发 boundsCallback

*对任意* 有效的城市 RegionEntry，调用 `selectCity(entry)` 后，`boundsCallback` 应被调用恰好一次，且参数等于 `computeBBoxFromFeature(entry.feature)` 的返回值。

**验证：需求 4.1、4.3**

---

### 属性 7：手动框选清除区划状态

*对任意* 已选中的区划状态（省份或城市已选），当手动框选触发 `setBounds(bounds)`（`bounds != null`）时，`getSelectedRegion()` 应返回 `null`，且地图上的区划高亮图层应被清除。

**验证：需求 4.4、5.4**

---

### 属性 8：清除手动框选恢复区划 BoundingBox

*对任意* 已选中的城市 RegionEntry，当手动框选被清除（`setBounds(null)`）时，`getActiveBounds()` 应恢复为 `computeBBoxFromFeature(entry.feature)` 的返回值，且城市名称显示保持不变。

**验证：需求 4.5**

---

### 属性 9：连续区划选择只保留最后一个高亮图层

*对任意* 两次连续的区划选择操作，第二次选择完成后，地图上应只存在一个区划高亮图层（对应第二次选择的区划），第一次的高亮图层应已被清除。

**验证：需求 5.3**

---

### 属性 10：区划选择持久化

*对任意* 有效的城市 RegionEntry，调用 `selectCity(entry)` 后，`SaveUserPreference` 应被调用，且参数中 `selectedRegionAdcode` 等于 `entry.adcode`。

**验证：需求 6.1**

---

### 属性 11：持久化恢复正确性

*对任意* 有效的城市 adcode（存在于当前 RegionList 中），调用 `restoreRegionSelection(adcode)` 后，`getActiveBounds()` 应等于对应 Feature 的 `computeBBoxFromFeature` 返回值。

**验证：需求 6.2**

---

### 属性 12：无效持久化 adcode 静默忽略

*对任意* 不在当前 RegionList 中的 adcode，调用 `restoreRegionSelection(adcode)` 不应抛出异常，且 `getSelectedRegion()` 应返回 `null`，`getActiveBounds()` 应返回 `null`。

**验证：需求 6.4**

---

### 属性 13：手动框选清除区划持久化 adcode

*对任意* 手动框选操作（`setBounds(bounds)`，`bounds != null`），`SaveUserPreference` 应被调用，且参数中 `selectedRegionAdcode` 为空字符串。

**验证：需求 6.5**

---

## 错误处理

### 前端错误处理

| 场景 | 处理方式 |
|------|----------|
| `fetchProvinces` 失败（网络/API 错误） | 在 `#regionError` 区域显示错误提示 + 重试按钮，省份下拉禁用，不影响手动框选 |
| `fetchCities` 失败 | 在 `#regionError` 区域显示错误提示 + 重试按钮，城市下拉禁用，保持省份选中状态 |
| `computeBBoxFromFeature` 返回无效结果 | 显示 `showError()` 对话框，保持当前 ActiveBounds 不变 |
| `setRegionOverlay` 失败（Leaflet 错误） | 静默忽略（不绘制高亮），BoundingBox 仍正常设置 |
| 持久化恢复失败（adcode 无效或 API 不可用） | 静默忽略，清空区划选择状态，不影响应用启动 |
| `SaveUserPreference` 失败 | 静默忽略（`console.warn`），不影响当前操作 |

### 加载状态管理

- 省份加载中：显示 `#regionLoading`，省份 `<select>` 禁用
- 城市加载中：显示 `#regionLoading`，城市 `<select>` 禁用
- 加载完成：隐藏 `#regionLoading`，恢复 `<select>` 可用状态
- 防重复请求：加载中时忽略重复触发

---

## 测试策略

### 单元测试（JavaScript）

使用 Vitest 测试框架，测试文件位于 `frontend/src/__tests__/region.test.js`。

**示例测试：**
- 验证 `computeBBoxFromFeature` 对单个 Point Feature 返回正确的 BoundingBox
- 验证 `computeBBoxFromFeature` 优先使用 Feature.bbox 字段
- 验证省份下拉渲染后包含正确数量的 `<option>`
- 验证加载失败时显示错误提示和重试按钮
- 验证应用启动时恢复有效 adcode 后 ActiveBounds 正确设置

**边界条件测试：**
- 单个坐标点的 Feature（west == east，south == north）
- Feature.geometry 为 null 或空坐标数组
- 空 FeatureCollection（无 Feature）

### 属性测试（JavaScript）

使用 [`fast-check`](https://github.com/dubzzz/fast-check) 库，测试文件位于 `frontend/src/__tests__/region.property.test.js`，每个属性测试最少运行 100 次迭代。

每个属性测试通过注释标注对应的设计属性：

```javascript
// Feature: map-region-selection, Property 4: BoundingBox 正确性与精度
test('computeBBoxFromFeature contains all coordinates', () => {
  fc.assert(fc.property(
    arbitraryFeatureCollection(),
    (featureCollection) => {
      const bbox = computeBBoxFromFeature(featureCollection.features[0])
      // 验证所有坐标点都在 bbox 内...
    }
  ), { numRuns: 100 })
})
```

**需要属性测试的属性：**
- 属性 1：RegionEntry 字段完整性（生成随机 FeatureCollection，验证解析结果）
- 属性 2：无效输入返回错误（生成各种错误响应，验证 Promise 被拒绝）
- 属性 3：RegionList 层级排序（生成随机混合省市列表，验证排序后省级在前）
- 属性 4：BoundingBox 正确性与精度（生成随机 Feature，验证 BoundingBox 包含所有坐标、满足不等式、精度 ≤ 6 位）
- 属性 5：省份列表渲染完整性（生成随机省份列表，验证渲染后 option 数量和文本）
- 属性 6：区划选择触发 boundsCallback（生成随机 RegionEntry，验证回调调用）
- 属性 7：手动框选清除区划状态（生成任意区划选择状态，触发手动框选，验证状态清除）
- 属性 8：清除手动框选恢复区划 BoundingBox（生成任意区划选择状态，清除手动框选，验证恢复）
- 属性 9：连续区划选择只保留最后一个高亮图层（生成两次随机区划选择，验证图层唯一性）
- 属性 10：区划选择持久化（生成随机 RegionEntry，验证 SaveUserPreference 调用）
- 属性 11：持久化恢复正确性（生成随机有效 adcode，验证恢复后 ActiveBounds）
- 属性 12：无效持久化 adcode 静默忽略（生成随机无效 adcode，验证状态为 null）
- 属性 13：手动框选清除区划持久化 adcode（生成任意手动框选操作，验证持久化中 adcode 被清除）

### 集成测试

- 验证 `fetchProvinces()` 实际调用 DataV API 返回 ≥ 31 个省份（需网络）
- 验证 `fetchCities("320000")` 返回江苏省的城市列表（需网络）
- 验证 `UserPreference` 的 `selectedRegionAdcode` 字段可正确序列化/反序列化（向后兼容旧数据）
- 验证端到端流程：选择省份 → 选择城市 → 保存偏好 → 重启恢复 → 地图高亮

### 冒烟测试

- 验证 `fetchProvinces()` 在 500ms 内返回（需求 1.2，含缓存命中场景）
- 验证应用启动时省份列表可正常加载（DataV API 可访问）
