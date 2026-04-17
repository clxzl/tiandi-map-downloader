// 初始化地图
const map = L.map('map').setView([32.06, 118.78], 10); // 默认南京

// 添加底图
L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: '© OpenStreetMap contributors',
    maxZoom: 19
}).addTo(map);

// 绘制控件
const drawnItems = new L.FeatureGroup();
map.addLayer(drawnItems);

const drawControl = new L.Control.Draw({
    position: 'topright',
    draw: {
        polygon: false,
        polyline: false,
        circle: false,
        marker: false,
        circlemarker: false,
        rectangle: {
            shapeOptions: {
                color: '#667eea',
                weight: 3,
                fillOpacity: 0.2
            }
        }
    },
    edit: {
        featureGroup: drawnItems,
        remove: true
    }
});
map.addControl(drawControl);

// 存储当前选择的边界
let currentBounds = null;

// 监听绘制完成事件
map.on(L.Draw.Event.CREATED, function (event) {
    const layer = event.layer;
    
    // 清除之前的绘制
    drawnItems.clearLayers();
    drawnItems.addLayer(layer);
    
    // 获取边界
    const bounds = layer.getBounds();
    currentBounds = [
        bounds.getWest(),
        bounds.getSouth(),
        bounds.getEast(),
        bounds.getNorth()
    ];
    
    updateBoundsDisplay();
    document.getElementById('downloadBtn').disabled = false;
});

// 监听编辑事件
map.on(L.Draw.Event.EDITED, function (event) {
    const layers = event.layers;
    layers.eachLayer(function (layer) {
        const bounds = layer.getBounds();
        currentBounds = [
            bounds.getWest(),
            bounds.getSouth(),
            bounds.getEast(),
            bounds.getNorth()
        ];
        updateBoundsDisplay();
    });
});

// 监听删除事件
map.on(L.Draw.Event.DELETED, function () {
    currentBounds = null;
    document.getElementById('boundsInfo').textContent = '请在地图上绘制矩形框选区域';
    document.getElementById('boundsDisplay').style.display = 'none';
    document.getElementById('downloadBtn').disabled = true;
});

// 更新边界显示
function updateBoundsDisplay() {
    if (currentBounds) {
        const [west, south, east, north] = currentBounds;
        document.getElementById('boundsInfo').textContent = '已选择区域';
        const display = document.getElementById('boundsDisplay');
        display.style.display = 'block';
        display.textContent = `西: ${west.toFixed(6)}\n南: ${south.toFixed(6)}\n东: ${east.toFixed(6)}\n北: ${north.toFixed(6)}`;
    }
}

// 预设URL
const presetUrls = {
    'google-satellite': 'http://mt0.google.com/vt/lyrs=s&x={x}&y={y}&z={z}',
    'tianditu-img': 'https://t0.tianditu.gov.cn/DataServer?T=img_w&x={x}&y={y}&l={z}&tk=75f0434f240669f4a2df6359275146d2',
    'tianditu-vec': 'https://t0.tianditu.gov.cn/DataServer?T=vec_w&x={x}&y={y}&l={z}&tk=75f0434f240669f4a2df6359275146d2',
    'osm': 'https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png'
};

function setPresetUrl(preset) {
    document.getElementById('tileUrl').value = presetUrls[preset];
}

// 下载按钮点击事件
document.getElementById('downloadBtn').addEventListener('click', async function() {
    if (!currentBounds) {
        alert('请先在地图上框选下载区域');
        return;
    }

    const taskName = document.getElementById('taskName').value;
    const tileUrl = document.getElementById('tileUrl').value;
    const minZoom = parseInt(document.getElementById('minZoom').value);
    const maxZoom = parseInt(document.getElementById('maxZoom').value);
    const format = document.getElementById('format').value;
    const output = document.getElementById('output').value;
    const workers = parseInt(document.getElementById('workers').value);
    const timeDelay = parseInt(document.getElementById('timeDelay').value);

    if (!tileUrl) {
        alert('请输入瓦片URL模板');
        return;
    }

    if (minZoom > maxZoom) {
        alert('最小缩放级别不能大于最大缩放级别');
        return;
    }

    const downloadData = {
        name: taskName,
        url: tileUrl,
        format: format,
        minZoom: minZoom,
        maxZoom: maxZoom,
        bounds: currentBounds,
        workers: workers,
        savePipe: 1,
        timeDelay: timeDelay,
        output: output
    };

    try {
        this.disabled = true;
        this.textContent = '正在创建任务...';

        const response = await fetch('/api/download', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(downloadData)
        });

        if (!response.ok) {
            throw new Error('创建任务失败');
        }

        const result = await response.json();
        alert(`任务创建成功！任务ID: ${result.taskId}`);
        
        // 开始轮询任务状态
        pollTaskStatus(result.taskId);
        
    } catch (error) {
        alert('创建任务失败: ' + error.message);
    } finally {
        this.disabled = false;
        this.textContent = '开始下载';
    }
});

// 任务状态轮询
const pollingTasks = new Set();

function pollTaskStatus(taskId) {
    if (pollingTasks.has(taskId)) {
        return;
    }
    
    pollingTasks.add(taskId);
    
    const interval = setInterval(async () => {
        try {
            const response = await fetch(`/api/task/status?id=${taskId}`);
            if (!response.ok) {
                throw new Error('获取任务状态失败');
            }
            
            const task = await response.json();
            updateTaskDisplay(task);
            
            if (task.status === 'completed' || task.status === 'failed') {
                clearInterval(interval);
                pollingTasks.delete(taskId);
            }
        } catch (error) {
            console.error('轮询任务状态失败:', error);
        }
    }, 2000);
}

// 更新任务显示
function updateTaskDisplay(task) {
    const tasksList = document.getElementById('tasksList');
    
    // 如果是第一个任务，清除提示文字
    if (tasksList.querySelector('p')) {
        tasksList.innerHTML = '';
    }
    
    let taskElement = document.getElementById(`task-${task.id}`);
    
    if (!taskElement) {
        taskElement = document.createElement('div');
        taskElement.id = `task-${task.id}`;
        taskElement.className = 'task-item';
        tasksList.insertBefore(taskElement, tasksList.firstChild);
    }
    
    const statusClass = `status-${task.status}`;
    const statusText = {
        'pending': '等待中',
        'running': '下载中',
        'completed': '已完成',
        'failed': '失败'
    }[task.status] || task.status;
    
    taskElement.innerHTML = `
        <div class="task-header">
            <span class="task-id">${task.id}</span>
            <span class="task-status ${statusClass}">${statusText}</span>
        </div>
        <div class="progress-bar">
            <div class="progress-fill" style="width: ${task.progress}%"></div>
        </div>
        <div class="task-message">${task.message}</div>
    `;
}

// 页面加载时获取所有任务
async function loadAllTasks() {
    try {
        const response = await fetch('/api/task/list');
        if (!response.ok) {
            throw new Error('获取任务列表失败');
        }
        
        const tasks = await response.json();
        tasks.forEach(task => {
            updateTaskDisplay(task);
            
            // 如果任务正在运行，开始轮询
            if (task.status === 'running' || task.status === 'pending') {
                pollTaskStatus(task.id);
            }
        });
    } catch (error) {
        console.error('加载任务列表失败:', error);
    }
}

// 页面加载完成后加载任务列表
window.addEventListener('load', loadAllTasks);
