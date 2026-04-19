# 需求文档

## 简介

本功能为地图瓦片下载桌面应用（Tiler）新增"行政区划选择"能力。用户目前需要在地图上手动拖拽矩形框选下载区域，操作繁琐且难以精确覆盖省/市边界。新功能允许用户直接从预置的行政区划列表中选择目标区域（省级或市级），系统自动计算该区划的地理边界框（Bounding Box），并将其作为下载范围，与现有手动框选方式并存。

已有 GeoJSON 数据文件：
- `geojson/china.geojson` — 全国轮廓
- `geojson/global.geojson` — 全球轮廓
- `geojson/jiangsu.geojson` — 江苏省（含省级边界）
- `geojson/nanjing.geojson` — 南京市（含区级边界）

---

## 词汇表

- **Region_Selector**：前端行政区划选择组件，负责展示区划列表并响应用户选择。
- **GeoJSON_Service**：后端服务，负责读取 GeoJSON 文件并计算区划的边界框。
- **BoundingBox**：地理边界框，格式为 `[west, south, east, north]`（十进制度），与现有 `bounds` 字段格式一致。
- **RegionEntry**：单条区划记录，包含区划名称、层级（省/市/区县）和对应 GeoJSON 文件路径或 Feature 索引。
- **RegionList**：可供选择的区划列表，由后端从 GeoJSON 文件中读取并返回给前端。
- **ActiveBounds**：当前生效的下载区域，可由手动框选或行政区划选择两种方式设置。
- **Map_Overlay**：地图上叠加显示的区划边界高亮图层。

---

## 需求

### 需求 1：获取可用行政区划列表

**用户故事：** 作为用户，我希望能看到可供选择的行政区划列表，以便快速找到目标省市。

#### 验收标准

1. THE GeoJSON_Service SHALL 从应用内置的 GeoJSON 文件中读取所有可用区划，并返回包含区划名称、层级和唯一标识符的 RegionList。
2. WHEN 前端请求区划列表时，THE GeoJSON_Service SHALL 在 500ms 内返回 RegionList。
3. THE RegionList SHALL 至少包含以下层级的区划：省级（如江苏省）和市级（如南京市）。
4. IF GeoJSON 文件读取失败，THEN THE GeoJSON_Service SHALL 返回描述性错误信息，而非空列表。
5. THE RegionList SHALL 按层级分组排列，省级在前，市级在后。

---

### 需求 2：通过行政区划名称计算边界框

**用户故事：** 作为用户，我希望选择一个行政区划后，系统自动计算其地理边界框，以便无需手动框选即可确定下载范围。

#### 验收标准

1. WHEN 用户选择一个 RegionEntry，THE GeoJSON_Service SHALL 计算该区划所有 Feature 几何体的联合 BoundingBox，并以 `[west, south, east, north]` 格式返回。
2. THE GeoJSON_Service SHALL 确保返回的 BoundingBox 中 `west < east` 且 `south < north`。
3. IF 所选区划的 GeoJSON 包含多个 Feature（如南京市含多个区），THEN THE GeoJSON_Service SHALL 计算所有 Feature 的最小外接矩形作为 BoundingBox。
4. IF 所选区划标识符不存在，THEN THE GeoJSON_Service SHALL 返回描述性错误信息。
5. THE GeoJSON_Service SHALL 将 BoundingBox 的坐标精度保留至小数点后 6 位。

---

### 需求 3：在下载面板中展示区划选择控件

**用户故事：** 作为用户，我希望在下载参数面板中看到区划选择入口，以便在手动框选和区划选择之间自由切换。

#### 验收标准

1. THE Region_Selector SHALL 在下载面板的"下载区域"部分提供一个区划选择下拉菜单或按钮，与现有手动框选提示并列显示。
2. WHEN 用户打开区划选择控件，THE Region_Selector SHALL 展示按层级分组的 RegionList，每个条目显示区划名称和层级标签。
3. THE Region_Selector SHALL 支持通过文本输入过滤区划列表，过滤结果实时更新。
4. WHILE 区划列表加载中，THE Region_Selector SHALL 显示加载状态提示，防止用户重复触发请求。
5. IF 区划列表加载失败，THEN THE Region_Selector SHALL 显示错误提示并提供重试入口。

---

### 需求 4：将选中区划的边界框应用为下载区域

**用户故事：** 作为用户，我希望选择行政区划后，下载区域自动更新为该区划的边界框，以便直接开始下载任务。

#### 验收标准

1. WHEN 用户从 Region_Selector 中选择一个 RegionEntry，THE Region_Selector SHALL 调用 GeoJSON_Service 获取对应 BoundingBox，并将其设置为 ActiveBounds。
2. WHEN ActiveBounds 通过区划选择更新后，THE Region_Selector SHALL 在"下载区域"信息框中显示所选区划名称及对应的坐标范围（西/东/南/北）。
3. WHEN ActiveBounds 通过区划选择更新后，THE Region_Selector SHALL 触发与手动框选相同的 `boundsCallback`，确保下载按钮状态、瓦片估算等逻辑正常响应。
4. WHEN 用户在选择区划后再次手动框选，THE Map_Overlay SHALL 清除区划高亮，ActiveBounds 更新为手动框选的范围。
5. WHEN 用户清除手动框选区域，THE Region_Selector SHALL 保持当前选中的区划名称显示，ActiveBounds 恢复为该区划的 BoundingBox。

---

### 需求 5：在地图上高亮显示选中区划边界

**用户故事：** 作为用户，我希望选择行政区划后，地图上能高亮显示该区划的实际边界轮廓，以便直观确认下载范围。

#### 验收标准

1. WHEN 用户选择一个 RegionEntry，THE Map_Overlay SHALL 在地图上以高亮样式（区别于手动框选矩形的颜色）绘制该区划的 GeoJSON 几何边界。
2. WHEN 区划边界绘制完成，THE Map_Overlay SHALL 自动将地图视野调整（fitBounds）至该区划的 BoundingBox。
3. WHEN 用户选择新的 RegionEntry，THE Map_Overlay SHALL 清除上一个区划的高亮图层，再绘制新区划的边界。
4. WHEN 用户手动框选新区域，THE Map_Overlay SHALL 清除当前区划高亮图层。
5. THE Map_Overlay SHALL 使用与手动框选矩形不同的颜色（如蓝色）和半透明填充样式，以区分两种选区来源。

---

### 需求 6：区划选择状态的持久化

**用户故事：** 作为用户，我希望应用重启后能恢复上次选择的行政区划，以便继续上次的下载任务。

#### 验收标准

1. WHEN 用户通过 Region_Selector 选择一个 RegionEntry，THE Region_Selector SHALL 将所选区划的唯一标识符保存至用户偏好（UserPreference）。
2. WHEN 应用启动并恢复用户偏好时，IF 偏好中存在已保存的区划标识符，THEN THE Region_Selector SHALL 自动加载对应区划的 BoundingBox 并设置为 ActiveBounds。
3. WHEN 应用启动恢复区划选择时，THE Map_Overlay SHALL 在地图上重新绘制该区划的边界高亮。
4. IF 已保存的区划标识符在当前 RegionList 中不存在，THEN THE Region_Selector SHALL 忽略该偏好值并清空区划选择状态，不影响应用正常启动。
5. WHEN 用户手动框选区域后，THE Region_Selector SHALL 清除已保存的区划标识符偏好，避免下次启动时错误恢复。
