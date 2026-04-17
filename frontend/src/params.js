/**
 * params.js - 下载参数面板逻辑
 */
import { SelectOutputDirectory, CreateDownloadTask } from './wailsjs/go/main/App.js'
import { showError } from './ui.js'

let currentBounds = null
let onTaskCreated = null

/**
 * 初始化参数面板
 * @param {function} taskCreatedCallback - 任务创建后回调
 */
export function initParams(taskCreatedCallback) {
  onTaskCreated = taskCreatedCallback

  // 图层复选框样式同步
  document.querySelectorAll('#layerGrid .layer-item input').forEach(cb => {
    cb.addEventListener('change', () => {
      cb.closest('.layer-item').classList.toggle('checked', cb.checked)
      _validateLayers()
    })
  })

  // 浏览输出目录
  document.getElementById('btnBrowseDir').addEventListener('click', async () => {
    try {
      const dir = await SelectOutputDirectory()
      if (dir) document.getElementById('outputDir').value = dir
    } catch (e) {
      showError('选择目录失败', String(e))
    }
  })

  // 下载按钮
  document.getElementById('downloadBtn').addEventListener('click', _handleDownload)
}

/**
 * 更新当前选区（由 map.js 回调）
 * @param {Array|null} bounds - [west, south, east, north] 或 null
 */
export function setBounds(bounds) {
  currentBounds = bounds

  const box    = document.getElementById('boundsBox')
  const hint   = document.getElementById('boundsHint')
  const coords = document.getElementById('boundsCoords')
  const errEl  = document.getElementById('boundsError')

  if (bounds) {
    box.classList.add('has-bounds')
    hint.style.display = 'none'
    coords.style.display = 'block'
    coords.textContent =
      `西: ${bounds[0].toFixed(6)}  东: ${bounds[2].toFixed(6)}\n` +
      `南: ${bounds[1].toFixed(6)}  北: ${bounds[3].toFixed(6)}`
    errEl.classList.remove('show')
    document.getElementById('downloadBtn').disabled = false
  } else {
    box.classList.remove('has-bounds')
    hint.style.display = ''
    coords.style.display = 'none'
    document.getElementById('downloadBtn').disabled = true
  }
}

/**
 * 用配置初始化默认值
 * @param {object} config - AppConfig
 */
export function applyConfig(config) {
  if (!config) return
  if (config.workers) document.getElementById('workers').value = config.workers
  if (config.outputDirectory) document.getElementById('outputDir').value = config.outputDirectory
}

// ── 内部函数 ──────────────────────────────────────────

function _getSelectedLayers() {
  return Array.from(document.querySelectorAll('#layerGrid input:checked')).map(cb => cb.value)
}

function _validateLayers() {
  const layers = _getSelectedLayers()
  const errEl = document.getElementById('layerError')
  if (layers.length === 0) {
    errEl.classList.add('show')
    return false
  }
  errEl.classList.remove('show')
  return true
}

function _validateZoom() {
  const minEl = document.getElementById('minZoom')
  const maxEl = document.getElementById('maxZoom')
  const errEl = document.getElementById('zoomError')

  const min = parseInt(minEl.value)
  const max = parseInt(maxEl.value)

  const ZOOM_MIN = 1
  const ZOOM_MAX = 18

  let msg = ''
  if (isNaN(min) || isNaN(max)) {
    return true
  }
  if (min < ZOOM_MIN || min > ZOOM_MAX || max < ZOOM_MIN || max > ZOOM_MAX) {
    msg = `缩放级别须在 ${ZOOM_MIN}–${ZOOM_MAX} 之间`
  } else if (min > max) {
    msg = '最小级别不能大于最大级别'
  }

  if (msg) {
    minEl.classList.add('error')
    maxEl.classList.add('error')
    errEl.textContent = msg
    errEl.classList.add('show')
    return false
  }
  minEl.classList.remove('error')
  maxEl.classList.remove('error')
  errEl.classList.remove('show')
  return true
}

async function _handleDownload() {
  let valid = true
  if (!currentBounds) {
    document.getElementById('boundsError').classList.add('show')
    valid = false
  }
  if (!_validateLayers()) valid = false
  if (!_validateZoom()) valid = false
  if (!valid) return

  const layers    = _getSelectedLayers()
  const taskName  = document.getElementById('taskName').value.trim() || '地图下载任务'
  const minZoom   = parseInt(document.getElementById('minZoom').value)
  const maxZoom   = parseInt(document.getElementById('maxZoom').value)
  const workers   = parseInt(document.getElementById('workers').value) || 4
  const outputDir = document.getElementById('outputDir').value || 'output'

  const btn = document.getElementById('downloadBtn')
  btn.disabled = true
  btn.textContent = '创建任务中...'

  try {
    const taskIds = []
    for (const layerType of layers) {
      const req = {
        name:      taskName,
        layerType: layerType,
        minZoom:   minZoom,
        maxZoom:   maxZoom,
        bounds:    currentBounds,
        workers:   workers,
        savePipe:  1,
        timeDelay: 50,
        output:    outputDir,
      }
      const taskId = await CreateDownloadTask(req)
      taskIds.push(taskId)
    }

    if (onTaskCreated) onTaskCreated(taskIds)
    document.querySelector('[data-tab="tasks"]').click()
  } catch (e) {
    showError('创建任务失败', String(e))
  } finally {
    btn.disabled = false
    btn.textContent = '开始下载'
  }
}
