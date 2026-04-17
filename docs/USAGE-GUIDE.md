# 使用指南

## 两种使用方式

### 方式一：Web UI界面（推荐）

#### 1. 启动服务

**Windows用户：**
```bash
# 双击运行
start-web.bat

# 或命令行运行
tiler.exe -web
```

**Linux/Mac用户：**
```bash
chmod +x start-web.sh
./start-web.sh

# 或直接运行
./tiler -web
```

#### 2. 打开浏览器

访问 `http://localhost:8080`

#### 3. 操作步骤

**步骤1：选择地图源**
- 在"瓦片URL模板"输入框中输入地图瓦片URL
- 或点击预设按钮快速选择（谷歌影像、天地图影像等）

**步骤2：框选下载区域**
- 点击地图右侧工具栏的矩形图标 □
- 在地图上拖动鼠标绘制矩形框
- 框选完成后，左侧会显示选中区域的经纬度范围

**步骤3：配置下载参数**
- **任务名称**：给任务起个名字，方便识别
- **最小/最大缩放级别**：设置要下载的地图层级范围
  - 0-5：全球/大洲
  - 6-10：国家/省份
  - 11-15：城市/区县
  - 16-20：街道/建筑
- **瓦片格式**：PNG/JPG/PBF（矢量）
- **输出格式**：文件夹或MBTiles数据库
- **并发数**：同时下载的线程数（建议3-8）
- **请求间隔**：每次请求间隔毫秒数（避免被限制）

**步骤4：开始下载**
- 点击"开始下载"按钮
- 在下方"下载任务"区域查看实时进度
- 任务状态：等待中 → 下载中 → 已完成

#### 4. 查看下载结果

下载完成后，文件保存在 `output` 目录下：
- **文件夹格式**：`output/任务名称-z最小级别-最大级别.任务ID/`
- **MBTiles格式**：`output/任务名称-z最小级别-最大级别.任务ID.mbtiles`

---

### 方式二：命令行模式（传统方式）

#### 1. 准备配置文件

编辑 `conf.toml` 文件：

```toml
[output]
    format = "file"        # 输出格式：file 或 mbtiles
    directory = "output"   # 输出目录

[task]
    workers = 3           # 并发数
    savepipe = 1          # 保存管道数
    timedelay = 50        # 请求间隔（毫秒）

[tm]
    name = "google satelite"
    min = 0               # 最小缩放级别
    max = 11              # 最大缩放级别
    format = "jpg"        # 瓦片格式
    schema = "xyz"        # 坐标系统
    url = "http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}"

# 不同级别使用不同的下载范围
[[lrs]]
    min = 0
    max = 5
    geojson = "./geojson/global.geojson"

[[lrs]]
    min = 6
    max = 8
    geojson = "./geojson/china.geojson"

[[lrs]]
    min = 9
    max = 10
    geojson = "./geojson/jiangsu.geojson"

[[lrs]]
    min = 11
    max = 11
    geojson = "./geojson/nanjing.geojson"
```

#### 2. 准备GeoJSON边界文件

在 `geojson` 目录下创建边界文件，例如 `my-area.geojson`：

```json
{
  "type": "FeatureCollection",
  "features": [{
    "type": "Feature",
    "properties": {},
    "geometry": {
      "type": "Polygon",
      "coordinates": [[
        [118.7, 31.9],
        [119.0, 31.9],
        [119.0, 32.2],
        [118.7, 32.2],
        [118.7, 31.9]
      ]]
    }
  }]
}
```

#### 3. 运行下载

```bash
# Windows
tiler.exe -c conf.toml

# Linux/Mac
./tiler -c conf.toml
```

---

## 常用地图源URL

### 谷歌地图

```
# 影像（无偏移）
http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}

# 影像（中国偏移）
http://mt0.google.com/vt/lyrs=s&gl=CN&x={x}&y={y}&z={z}

# 标注层（中国偏移）
http://mt0.google.com/vt/lyrs=h&gl=CN&x={x}&y={y}&z={z}

# 街道图
http://mt0.google.com/vt/lyrs=m&x={x}&y={y}&z={z}

# 地形图
http://mt0.google.com/vt/lyrs=t&x={x}&y={y}&z={z}
```

### 天地图（需要申请Token）

```
# 影像
https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN

# 影像标注
https://t0.tianditu.gov.cn/DataServer?T=cia_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN

# 矢量地图
https://t0.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN

# 矢量标注
https://t0.tianditu.gov.cn/DataServer?T=cva_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN
```

天地图Token申请：https://console.tianditu.gov.cn/

### OpenStreetMap

```
https://tile.openstreetmap.org/{z}/{x}/{y}.png
```

### 高德地图

```
# 影像
https://webst01.is.autonavi.com/appmaptile?style=6&x={x}&y={y}&z={z}

# 矢量
https://webrd01.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x={x}&y={y}&z={z}
```

---

## 注意事项

### 1. 瓦片数量计算

不同缩放级别的瓦片数量差异巨大：

| 级别 | 全球瓦片数 | 1°×1°区域瓦片数 |
|------|-----------|----------------|
| 0    | 1         | 1              |
| 5    | 1,024     | ~1             |
| 10   | 1,048,576 | ~100           |
| 15   | 1,073,741,824 | ~100,000   |
| 20   | 1,099,511,627,776 | ~100,000,000 |

⚠️ **建议**：
- 小范围区域可以下载到15-18级
- 大范围区域建议只下载到10-12级
- 避免大范围下载高级别瓦片

### 2. 速率限制

大多数地图服务都有速率限制：

- **天地图**：建议设置 `timedelay = 50-100`，并发数不超过5
- **谷歌地图**：建议设置 `timedelay = 20-50`，并发数不超过8
- **OSM**：建议设置 `timedelay = 100-200`，并发数不超过3

### 3. 存储空间

估算所需存储空间：
- PNG格式：平均每个瓦片 20-50KB
- JPG格式：平均每个瓦片 10-30KB
- PBF格式：平均每个瓦片 5-20KB

例如：下载10万个PNG瓦片约需要 2-5GB 空间

### 4. 合法使用

- 遵守地图服务提供商的使用条款
- 不要用于商业用途（除非获得授权）
- 合理控制下载速度，避免对服务器造成压力
- 建议缓存下载的瓦片，避免重复下载

---

## 故障排除

### 问题1：Web UI无法访问

**解决方案：**
- 检查端口是否被占用，尝试使用其他端口：`tiler -web -port 9000`
- 检查防火墙设置
- 确保程序正常启动，查看控制台输出

### 问题2：下载速度很慢

**解决方案：**
- 增加并发数（workers）
- 减少请求间隔（timeDelay）
- 检查网络连接
- 尝试更换地图源

### 问题3：天地图返回429错误

**解决方案：**
- 增加请求间隔：`timedelay = 100` 或更高
- 减少并发数：`workers = 2-3`
- 检查Token是否有效
- 等待一段时间后重试

### 问题4：下载的瓦片是空白的

**解决方案：**
- 检查URL模板是否正确
- 检查选择的区域是否有数据
- 检查缩放级别是否在地图源支持的范围内
- 尝试在浏览器中直接访问瓦片URL测试

### 问题5：程序崩溃或卡住

**解决方案：**
- 减少并发数
- 检查磁盘空间是否充足
- 检查内存使用情况
- 查看日志文件排查具体错误

---

## 高级技巧

### 1. 批量下载多个区域

创建多个配置文件，使用脚本批量执行：

```bash
# Windows (batch script)
tiler.exe -c area1.toml
tiler.exe -c area2.toml
tiler.exe -c area3.toml

# Linux/Mac (shell script)
./tiler -c area1.toml
./tiler -c area2.toml
./tiler -c area3.toml
```

### 2. 使用代理

如果需要通过代理访问地图服务，可以设置环境变量：

```bash
# Windows
set HTTP_PROXY=http://proxy.example.com:8080
set HTTPS_PROXY=http://proxy.example.com:8080

# Linux/Mac
export HTTP_PROXY=http://proxy.example.com:8080
export HTTPS_PROXY=http://proxy.example.com:8080
```

### 3. 定时任务

使用系统定时任务定期更新地图数据：

**Windows任务计划程序：**
- 打开"任务计划程序"
- 创建基本任务
- 设置触发器（每天/每周等）
- 操作：启动程序 `tiler.exe -c conf.toml`

**Linux Cron：**
```bash
# 每天凌晨2点执行
0 2 * * * /path/to/tiler -c /path/to/conf.toml
```

---

## 获取帮助

如有问题，请：
1. 查看本文档和 [WEB-UI-README.md](WEB-UI-README.md)
2. 查看项目的 [README.md](README.md)
3. 提交 Issue 到项目仓库

祝使用愉快！🎉
