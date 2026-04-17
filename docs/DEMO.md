# 功能演示指南

## 🎬 演示场景

本文档提供几个典型的使用场景演示，帮助你快速了解Tiler的功能。

## 场景1：下载城市影像地图（推荐新手）

### 目标
下载南京市的卫星影像，缩放级别10-12

### 步骤

#### 使用Web UI（推荐）

1. **启动程序**
   ```bash
   # Windows
   双击 start-web.bat
   
   # Linux/Mac
   ./start-web.sh
   ```

2. **打开浏览器**
   访问 `http://localhost:8080`

3. **配置参数**
   - 任务名称：`南京市影像`
   - 点击"天地图影像"预设按钮
   - 最小缩放级别：`10`
   - 最大缩放级别：`12`
   - 瓦片格式：`JPG`
   - 输出格式：`文件夹`
   - 并发数：`4`
   - 请求间隔：`50`

4. **框选区域**
   - 在地图上找到南京市（或使用搜索功能）
   - 点击右侧工具栏的矩形图标 □
   - 在南京市区域拖动绘制矩形框

5. **开始下载**
   - 点击"开始下载"按钮
   - 在下方任务列表查看进度

6. **查看结果**
   下载完成后，文件保存在：
   ```
   output/南京市影像-z10-12.任务ID/
   ├── 10/
   ├── 11/
   └── 12/
   ```

#### 使用命令行

1. **使用演示配置**
   ```bash
   ./tiler -c conf_demo.toml
   ```

2. **查看进度**
   命令行会显示实时进度：
   ```
   Zoom 10 : [████████████████████] 100%
   Zoom 11 : [████████████████████] 100%
   Zoom 12 : [████████████████████] 100%
   Task finished ~
   ```

### 预期结果
- 下载时间：约5-15分钟（取决于网络速度）
- 文件大小：约100-500MB
- 瓦片数量：约1000-5000个

---

## 场景2：下载全球低级别地图

### 目标
下载全球0-5级的地图，用于制作世界地图

### 步骤

#### 使用Web UI

1. **配置参数**
   - 任务名称：`全球地图`
   - URL：选择"谷歌影像"或"OpenStreetMap"
   - 最小缩放级别：`0`
   - 最大缩放级别：`5`
   - 并发数：`6`

2. **框选区域**
   - 缩小地图到全球视图
   - 框选整个地球（或不框选，使用全球范围）

3. **开始下载**

### 预期结果
- 下载时间：约1-3分钟
- 文件大小：约10-50MB
- 瓦片数量：约1,000个

---

## 场景3：下载高精度街道地图

### 目标
下载某个小区域的高精度地图（15-18级）

### 步骤

1. **配置参数**
   - 任务名称：`某某街道高精度`
   - 最小缩放级别：`15`
   - 最大缩放级别：`18`
   - 并发数：`3`（高级别建议降低并发）
   - 请求间隔：`100`（避免被限制）

2. **框选区域**
   - ⚠️ **重要**：只框选很小的区域（如1-2个街区）
   - 高级别瓦片数量巨大，大区域会导致下载时间过长

3. **开始下载**

### 预期结果
- 下载时间：约10-30分钟（小区域）
- 文件大小：约500MB-2GB
- 瓦片数量：约10,000-50,000个

⚠️ **警告**：18级的1平方公里区域约有65,000个瓦片！

---

## 场景4：下载矢量瓦片

### 目标
下载Mapbox矢量瓦片数据

### 步骤

1. **配置参数**
   - 任务名称：`矢量地图`
   - URL：输入Mapbox矢量瓦片URL
     ```
     https://api.mapbox.com/v4/mapbox.mapbox-streets-v8/{z}/{x}/{y}.vector.pbf?access_token=YOUR_TOKEN
     ```
   - 瓦片格式：`PBF`
   - 输出格式：`MBTiles`（推荐）

2. **框选区域并下载**

### 预期结果
- 文件格式：`.mbtiles`
- 可用于：QGIS、Mapbox Studio等

---

## 场景5：批量下载多个城市

### 目标
使用命令行模式批量下载多个城市

### 步骤

1. **创建配置文件**

   **beijing.toml**
   ```toml
   [tm]
       name = "beijing"
       min = 10
       max = 12
       url = "https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN"
   
   [[lrs]]
       min = 10
       max = 12
       geojson = "./geojson/beijing.geojson"
   ```

   **shanghai.toml**
   ```toml
   [tm]
       name = "shanghai"
       min = 10
       max = 12
       url = "https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=YOUR_TOKEN"
   
   [[lrs]]
       min = 10
       max = 12
       geojson = "./geojson/shanghai.geojson"
   ```

2. **创建批处理脚本**

   **Windows (batch_download.bat)**
   ```batch
   @echo off
   echo 开始批量下载...
   tiler.exe -c beijing.toml
   tiler.exe -c shanghai.toml
   tiler.exe -c guangzhou.toml
   echo 批量下载完成！
   pause
   ```

   **Linux/Mac (batch_download.sh)**
   ```bash
   #!/bin/bash
   echo "开始批量下载..."
   ./tiler -c beijing.toml
   ./tiler -c shanghai.toml
   ./tiler -c guangzhou.toml
   echo "批量下载完成！"
   ```

3. **运行脚本**
   ```bash
   # Windows
   batch_download.bat
   
   # Linux/Mac
   chmod +x batch_download.sh
   ./batch_download.sh
   ```

---

## 场景6：定时更新地图数据

### 目标
每天自动更新某个区域的地图数据

### 步骤

#### Windows任务计划

1. **打开任务计划程序**
   - Win+R，输入 `taskschd.msc`

2. **创建基本任务**
   - 名称：`Tiler每日更新`
   - 触发器：每天凌晨2点
   - 操作：启动程序
   - 程序：`C:\path\to\tiler.exe`
   - 参数：`-c C:\path\to\conf.toml`

#### Linux Cron

1. **编辑crontab**
   ```bash
   crontab -e
   ```

2. **添加定时任务**
   ```bash
   # 每天凌晨2点执行
   0 2 * * * /path/to/tiler -c /path/to/conf.toml >> /path/to/logs/tiler.log 2>&1
   ```

---

## 场景7：使用自定义区域边界

### 目标
下载自己绘制的不规则区域

### 步骤

1. **绘制GeoJSON**
   - 访问 http://geojson.io
   - 在地图上绘制多边形
   - 点击"Save" → "GeoJSON"
   - 保存为 `my-area.geojson`

2. **放置文件**
   ```bash
   cp my-area.geojson geojson/
   ```

3. **创建配置文件**
   ```toml
   [tm]
       name = "my-custom-area"
       min = 10
       max = 14
       url = "YOUR_TILE_URL"
   
   [[lrs]]
       min = 10
       max = 14
       geojson = "./geojson/my-area.geojson"
   ```

4. **运行下载**
   ```bash
   ./tiler -c my-config.toml
   ```

---

## 场景8：下载多个图层叠加

### 目标
分别下载影像层和标注层，用于叠加显示

### 步骤

1. **下载影像层**
   ```toml
   [tm]
       name = "satellite"
       url = "https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=TOKEN"
   ```

2. **下载标注层**
   ```toml
   [tm]
       name = "annotation"
       url = "https://t0.tianditu.gov.cn/DataServer?T=cia_w&x={x}&y={y}&l={z}&tk=TOKEN"
   ```

3. **在GIS软件中叠加**
   - 使用QGIS或其他GIS软件
   - 添加两个图层
   - 设置标注层为透明叠加

---

## 🎯 性能测试场景

### 测试1：最大并发测试

**目标**：测试系统最大并发能力

**配置**：
- 并发数：逐步增加（4 → 8 → 12 → 16）
- 观察：CPU使用率、内存占用、下载速度

### 测试2：长时间运行测试

**目标**：测试程序稳定性

**配置**：
- 下载大量瓦片（如10-15级的省份）
- 运行时间：数小时
- 观察：内存泄漏、错误率

### 测试3：网络中断恢复测试

**目标**：测试网络中断后的表现

**步骤**：
1. 开始下载任务
2. 中途断开网络
3. 恢复网络
4. 观察程序是否继续下载

---

## 📊 结果展示

### 在QGIS中查看

1. **打开QGIS**
2. **添加栅格图层**
   - 图层 → 添加图层 → 添加栅格图层
   - 选择下载的瓦片目录

3. **或添加MBTiles**
   - 图层 → 添加图层 → 添加矢量图层
   - 选择 `.mbtiles` 文件

### 在Leaflet中使用

```javascript
// 使用本地瓦片
L.tileLayer('file:///path/to/output/{z}/{x}/{y}.jpg', {
    maxZoom: 18
}).addTo(map);

// 或搭建本地瓦片服务器
L.tileLayer('http://localhost:8000/{z}/{x}/{y}.jpg', {
    maxZoom: 18
}).addTo(map);
```

---

## 💡 最佳实践

### 1. 分级下载策略
```
0-5级：全球范围
6-10级：国家/省份范围
11-15级：城市/区县范围
16-18级：街道/小区范围
```

### 2. 并发和间隔设置
```
天地图：workers=3-5, delay=50-100ms
谷歌地图：workers=4-8, delay=20-50ms
OSM：workers=2-3, delay=100-200ms
```

### 3. 存储格式选择
```
小范围高级别：文件夹格式（便于查看）
大范围多级别：MBTiles格式（便于管理）
矢量瓦片：MBTiles格式（标准格式）
```

---

## ❓ 演示中的常见问题

### Q1: 下载速度慢？
- 增加并发数
- 减少请求间隔
- 检查网络连接

### Q2: 遇到429错误？
- 增加请求间隔
- 减少并发数
- 更换地图源

### Q3: 磁盘空间不足？
- 降低最大缩放级别
- 减小下载区域
- 使用JPG格式（比PNG小）

### Q4: 内存占用过高？
- 减少并发数
- 分批下载
- 重启程序

---

## 🎓 进阶演示

### 使用API进行集成

```python
import requests
import time

# 创建下载任务
def create_task():
    url = "http://localhost:8080/api/download"
    data = {
        "name": "API测试任务",
        "url": "http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}",
        "format": "jpg",
        "minZoom": 10,
        "maxZoom": 12,
        "bounds": [118.7, 31.9, 119.0, 32.2],
        "workers": 4,
        "timeDelay": 50,
        "output": "file"
    }
    
    response = requests.post(url, json=data)
    return response.json()

# 查询任务状态
def check_status(task_id):
    url = f"http://localhost:8080/api/task/status?id={task_id}"
    response = requests.get(url)
    return response.json()

# 主流程
task = create_task()
task_id = task['taskId']
print(f"任务创建成功: {task_id}")

# 轮询状态
while True:
    status = check_status(task_id)
    print(f"进度: {status['progress']:.1f}% - {status['message']}")
    
    if status['status'] in ['completed', 'failed']:
        break
    
    time.sleep(2)

print("任务完成！")
```

---

**更多演示场景和技巧，请查看 [USAGE-GUIDE.md](USAGE-GUIDE.md)** 🎉
