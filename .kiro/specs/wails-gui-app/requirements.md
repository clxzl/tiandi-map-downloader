# 需求文档

## 简介

本功能将现有的地图瓦片下载工具（Tiler）升级为功能完整的 Wails GUI 桌面应用。项目已具备 Go 后端下载引擎、Wails 框架骨架和基础前端页面，本次需求覆盖完整的桌面端用户体验，包括：地图可视化与区域选择、天地图图层选择、下载任务全生命周期管理、应用配置管理、输出文件管理，以及任务控制（暂停/恢复/取消）等能力。

当前版本支持天地图四种图层（影像图、影像标注图、矢量图、矢量标注图），天地图 Token 使用内置默认值，无需用户配置。目标是让用户无需命令行即可完成从区域选择到瓦片下载的全流程操作，并提供与原生桌面应用相当的交互体验。

---

## 词汇表

- **Application**：Wails 桌面应用整体，包含前端 UI 和 Go 后端。
- **Map_Viewer**：前端交互式地图组件（基于 Leaflet.js）。
- **Region_Selector**：地图上的矩形/多边形区域绘制工具。
- **Download_Task**：一次完整的瓦片下载作业，包含参数、状态和进度信息。
- **Task_Manager**：后端任务管理器，负责任务的创建、调度、状态跟踪和取消。
- **Tile_Fetcher**：负责从远程地图服务拉取单张瓦片的并发工作单元。
- **Tianditu_Layer**：天地图图层类型，包括影像图（img_w）、影像标注图（cia_w）、矢量图（vec_w）、矢量标注图（cva_w）四种，每种图层对应独立的瓦片服务 URL。
- **Output_Directory**：瓦片文件的本地保存目录（固定为文件夹格式输出）。
- **Config_Manager**：负责读写应用配置（conf.toml）的模块。
- **Progress_Reporter**：将下载进度从后端推送到前端的机制。
- **Tile_Estimate**：在下载开始前根据区域和缩放级别估算瓦片总数的功能。
- **Zoom_Level**：地图缩放级别，整数，范围 0–20。

---

## 需求

### 需求 1：交互式地图与区域选择

**用户故事：** 作为用户，我希望在桌面应用内通过可视化地图框选下载区域，以便直观地确定需要下载的地理范围，而无需手动输入坐标。

#### 验收标准

1. THE Map_Viewer SHALL 在应用启动后 3 秒内完成初始化并显示可交互地图。
2. THE Map_Viewer SHALL 使用天地图影像图层（img_w）作为固定预览底图，不提供底图切换功能。
3. WHEN 用户在地图上完成矩形绘制，THE Region_Selector SHALL 将选区的西、南、东、北四个边界坐标（精度不低于小数点后 6 位）更新到参数面板。
4. WHEN 用户修改已绘制的矩形，THE Region_Selector SHALL 实时更新边界坐标显示。
5. WHEN 用户删除已绘制的矩形，THE Application SHALL 禁用"开始下载"按钮并清空边界坐标显示。
6. THE Map_Viewer SHALL 支持鼠标滚轮缩放和拖拽平移操作。
7. THE Map_Viewer SHALL 支持同时显示底图图层和用户绘制的选区图层。
8. THE Map_Viewer SHALL 在地图上叠加显示已选区域的瓦片数量估算结果。

---

### 需求 2：天地图图层选择

**用户故事：** 作为用户，我希望在下载参数中选择要下载的天地图图层，以便按需获取影像、标注或矢量数据。

#### 验收标准

1. THE Application SHALL 在下载参数面板中提供图层多选控件，列出以下四个 Tianditu_Layer 选项：
   - 影像图（img_w）
   - 影像标注图（cia_w）
   - 矢量图（vec_w）
   - 矢量标注图（cva_w）
2. THE Application SHALL 允许用户同时勾选一个或多个图层。
3. IF 用户未勾选任何图层，THEN THE Application SHALL 禁用"开始下载"按钮并显示提示"请至少选择一个图层"。
4. WHEN 用户勾选多个图层，THE Task_Manager SHALL 为每个选中的图层创建独立的下载子任务，并在任务列表中分别展示。
5. THE Application SHALL 在每个图层选项旁显示对应的瓦片服务 URL 模板，供用户参考。
6. THE Application SHALL 使用内置默认 Token（tk 参数）访问天地图服务，不向用户暴露 Token 配置。

---

### 需求 3：下载参数配置

**用户故事：** 作为用户，我希望在下载前配置任务名称、缩放级别范围、并发数和输出目录，以便精确控制下载行为和输出结果。

#### 验收标准

1. THE Application SHALL 提供任务名称输入框，默认值为"地图下载任务"。
2. THE Application SHALL 提供最小缩放级别和最大缩放级别输入框，取值范围均为 0–20 的整数。
3. IF 用户输入的最小缩放级别大于最大缩放级别，THEN THE Application SHALL 显示错误提示并阻止任务创建。
4. THE Application SHALL 提供并发数输入框，取值范围为 1–20 的整数，默认值从应用配置中读取。
5. WHEN 用户修改缩放级别或选区，THE Application SHALL 在参数面板实时显示预估瓦片总数。
6. THE Application SHALL 提供输出目录选择控件，允许用户通过系统文件对话框选择本地目录。
7. IF 用户未选择输出目录，THEN THE Application SHALL 使用应用配置中的默认输出目录并在界面上显示该路径。

---

### 需求 4：下载任务创建与执行

**用户故事：** 作为用户，我希望点击一个按钮即可创建并启动下载任务，以便简化操作流程。

#### 验收标准

1. WHEN 用户点击"开始下载"按钮，THE Application SHALL 校验所有必填参数（区域、缩放级别、至少一个图层）均已填写。
2. IF 任意必填参数缺失，THEN THE Application SHALL 高亮显示缺失的参数字段并显示具体错误信息，不创建任务。
3. WHEN 所有参数校验通过，THE Task_Manager SHALL 在 500 毫秒内创建下载任务并返回任务 ID。
4. WHEN 任务创建成功，THE Application SHALL 在任务列表中立即显示新任务条目，状态为"等待中"。
5. THE Task_Manager SHALL 在独立的 goroutine 中异步执行下载，不阻塞 UI 线程。
6. WHEN 下载开始，THE Application SHALL 将"开始下载"按钮状态更新为"下载中"并禁用该按钮，直到任务完成或失败。
7. THE Application SHALL 支持同时运行多个下载任务。

---

### 需求 5：下载进度实时显示

**用户故事：** 作为用户，我希望实时看到每个下载任务的进度和状态，以便了解下载情况并及时发现问题。

#### 验收标准

1. WHILE 任务处于"下载中"状态，THE Progress_Reporter SHALL 每 500 毫秒向前端推送一次进度更新。
2. THE Application SHALL 在任务条目中显示进度条，进度值范围为 0%–100%，精度为 1%。
3. THE Application SHALL 在任务条目中显示当前状态文字：等待中、下载中、已完成、已失败、已取消、已暂停。
4. THE Application SHALL 在任务条目中显示已下载瓦片数和总瓦片数（格式：已下载/总数）。
5. THE Application SHALL 在任务条目中显示当前下载速度（单位：瓦片/秒）。
6. WHEN 任务状态变为"已完成"，THE Application SHALL 在任务条目中显示总耗时和输出文件路径。
7. WHEN 任务状态变为"已失败"，THE Application SHALL 在任务条目中显示具体错误信息。
8. THE Application SHALL 在应用标题栏或状态栏显示所有运行中任务的汇总进度。

---

### 需求 6：任务控制（暂停、恢复、取消）

**用户故事：** 作为用户，我希望能够暂停、恢复或取消正在进行的下载任务，以便在网络不稳定或需要释放资源时灵活管理任务。

#### 验收标准

1. WHILE 任务处于"下载中"状态，THE Application SHALL 在任务条目中显示"暂停"按钮。
2. WHEN 用户点击"暂停"按钮，THE Task_Manager SHALL 在 1 秒内暂停该任务的瓦片拉取，并将任务状态更新为"已暂停"。
3. WHILE 任务处于"已暂停"状态，THE Application SHALL 在任务条目中显示"恢复"按钮。
4. WHEN 用户点击"恢复"按钮，THE Task_Manager SHALL 恢复该任务的瓦片拉取，并将任务状态更新为"下载中"。
5. WHILE 任务处于"下载中"或"已暂停"状态，THE Application SHALL 在任务条目中显示"取消"按钮。
6. WHEN 用户点击"取消"按钮，THE Application SHALL 弹出确认对话框，要求用户确认取消操作。
7. WHEN 用户确认取消，THE Task_Manager SHALL 在 2 秒内终止该任务，释放相关资源，并将任务状态更新为"已取消"。
8. WHEN 任务被取消，THE Application SHALL 保留已下载的瓦片文件，不自动删除。

---

### 需求 7：任务历史与管理

**用户故事：** 作为用户，我希望查看所有历史下载任务的记录，以便追溯下载历史和管理输出文件。

#### 验收标准

1. THE Application SHALL 在任务列表中显示当前会话内所有任务（包括已完成、已失败、已取消）。
2. THE Application SHALL 支持按任务状态筛选任务列表（全部、运行中、已完成、已失败）。
3. THE Application SHALL 支持按创建时间对任务列表进行排序（最新优先）。
4. WHEN 用户点击已完成任务的输出路径，THE Application SHALL 调用系统文件管理器打开对应目录。
5. THE Application SHALL 提供"清除已完成任务"按钮，点击后从列表中移除所有状态为"已完成"或"已取消"的任务条目。
6. IF 用户尝试清除仍在运行的任务，THEN THE Application SHALL 显示提示信息，不执行清除操作。

---

### 需求 8：应用配置管理

**用户故事：** 作为用户，我希望在应用内配置默认下载参数，以便根据使用习惯调整应用行为。

#### 验收标准

1. THE Application SHALL 提供配置面板，允许用户修改以下配置项：默认并发数（1–20）、默认输出目录。
2. WHEN 用户保存配置，THE Config_Manager SHALL 将配置持久化写入 conf.toml 文件。
3. WHEN 应用重启，THE Config_Manager SHALL 从 conf.toml 文件读取配置并应用到界面默认值。
4. IF conf.toml 文件不存在或读取失败，THEN THE Config_Manager SHALL 使用内置默认值并在界面上提示用户。
5. THE Application SHALL 提供"恢复默认配置"按钮，点击后将所有配置项重置为内置默认值。
6. WHEN 用户修改配置后未保存即关闭配置面板，THE Application SHALL 弹出提示询问是否保存更改。

---

### 需求 9：输出文件管理

**用户故事：** 作为用户，我希望在应用内查看和管理已下载的输出文件，以便快速定位和使用下载结果。

#### 验收标准

1. THE Application SHALL 在输出文件面板中列出输出目录下所有的瓦片文件夹。
2. THE Application SHALL 显示每个输出文件夹的名称、大小和最后修改时间。
3. WHEN 用户点击输出文件条目，THE Application SHALL 调用系统文件管理器打开对应目录。
4. THE Application SHALL 提供刷新按钮，点击后重新扫描输出目录并更新文件列表。
5. WHEN 下载任务完成，THE Application SHALL 自动刷新输出文件列表。

---

### 需求 10：瓦片数量估算

**用户故事：** 作为用户，我希望在开始下载前看到预估的瓦片数量，以便评估下载时间和存储需求。

#### 验收标准

1. WHEN 用户完成区域选择并设置缩放级别范围，THE Tile_Estimate SHALL 计算并显示预估瓦片总数。
2. WHEN 用户修改缩放级别范围或重新框选区域，THE Tile_Estimate SHALL 在 200 毫秒内更新预估结果。
3. THE Application SHALL 在预估结果旁显示预估存储空间（基于平均瓦片大小 20KB 估算）。
4. THE Tile_Estimate SHALL 使用与实际下载相同的瓦片覆盖算法（tilecover）计算预估值，确保预估值与实际下载数量的误差不超过 5%。

---

### 需求 11：用户体验与界面

**用户故事：** 作为用户，我希望应用界面清晰、响应流畅，并提供必要的操作反馈，以便高效完成下载任务。

#### 验收标准

1. THE Application SHALL 采用左侧参数面板 + 右侧地图的双栏布局，地图区域宽度不低于窗口宽度的 60%。
2. THE Application SHALL 支持窗口最小尺寸为 1200×800 像素，并在窗口缩放时保持布局比例。
3. WHEN 任何后端操作耗时超过 300 毫秒，THE Application SHALL 显示加载指示器。
4. THE Application SHALL 在界面底部状态栏持续显示：应用版本号、当前运行任务数、总下载瓦片数。
5. THE Application SHALL 支持中文界面，所有标签、提示和错误信息均使用中文。
6. WHEN 应用发生未捕获的错误，THE Application SHALL 显示用户友好的错误对话框，包含错误描述和建议操作，不直接崩溃退出。
7. THE Application SHALL 在首次启动时显示简短的使用引导提示（可关闭）。
8. WHEN 用户尝试关闭应用窗口且存在运行中的任务，THE Application SHALL 弹出确认对话框，提示用户有任务正在运行。
