/**
 * params.js - 下载参数面板逻辑
 */
import { SelectOutputDirectory, CreateDownloadTask, GetUserPreference, SaveUserPreference } from './wailsjs/go/main/App.js'
import { showError } from './ui.js'
import { clearRegionSelection, getSelectedRegion, computeBBoxFromFeature, gcj02ToWgs84 } from './region.js'

let currentBounds = null
let onTaskCreated = null

// 防抖定时器，避免用户快速输入时频繁写库
let _savePrefTimer = null

/**
 * 读取当前表单状态并保存到数据库（防抖 800ms）
 */
function _scheduleSavePref() {
  clearTimeout(_savePrefTimer)
  _savePrefTimer = setTimeout(async () => {
    try {
      // 保留当前选中的区划 adcode（若有），不覆盖区划持久化
      const region = getSelectedRegion()
      const pref = {
        bounds:    currentBounds ? currentBounds : [73, 3, 136, 54],
        minZoom:   parseInt(document.getElementById('minZoom').value) || 1,
        maxZoom:   parseInt(document.getElementById('maxZoom').value) || 16,
        layers:    Array.from(document.querySelectorAll('#layerGrid input:checked')).map(cb => cb.value),
        taskName:  document.getElementById('taskName').value.trim(),
        workers:   parseInt(document.getElementById('workers').value) || 4,
        outputDir: document.getElementById('outputDir').value || 'output',
        selectedRegionAdcode: region ? region.adcode : '',
      }
      await SaveUserPreference(pref)
    } catch (e) {
      console.warn('自动保存偏好失败:', e)
    }
  }, 800)
}

/**
 * 初始化参数面板
 * @param {function} taskCreatedCallback - 任务创建后回调
 */
export function initParams(taskCreatedCallback) {
  onTaskCreated = taskCreatedCallback

  // 图层复选框：变更时同步样式并实时保存
  document.querySelectorAll('#layerGrid .layer-item input').forEach(cb => {
    cb.addEventListener('change', () => {
      cb.closest('.layer-item').classList.toggle('checked', cb.checked)
      _validateLayers()
      _scheduleSavePref()
    })
  })

  // 文本/数字输入：实时保存
  ;['taskName', 'minZoom', 'maxZoom', 'workers'].forEach(id => {
    document.getElementById(id).addEventListener('input', _scheduleSavePref)
  })

  // 浏览输出目录
  document.getElementById('btnBrowseDir').addEventListener('click', async () => {
    try {
      const dir = await SelectOutputDirectory()
      if (dir) {
        document.getElementById('outputDir').value = dir
        _scheduleSavePref()
      }
    } catch (e) {
      showError('选择目录失败', String(e))
    }
  })

  // 下载按钮
  document.getElementById('downloadBtn').addEventListener('click', _handleDownload)
}

/**
 * 从数据库恢复上次的下载参数
 */
export async function restorePreference() {
  try {
    const pref = await GetUserPreference()
    if (!pref) return

    // 恢复任务名称
    if (pref.taskName) {
      document.getElementById('taskName').value = pref.taskName
    }

    // 恢复选中图层
    if (pref.layers && pref.layers.length > 0) {
      document.querySelectorAll('#layerGrid .layer-item input').forEach(cb => {
        const checked = pref.layers.includes(cb.value)
        cb.checked = checked
        cb.closest('.layer-item').classList.toggle('checked', checked)
      })
    }

    // 恢复缩放级别
    if (pref.minZoom) document.getElementById('minZoom').value = pref.minZoom
    if (pref.maxZoom) document.getElementById('maxZoom').value = pref.maxZoom

    // 恢复并发数
    if (pref.workers) document.getElementById('workers').value = pref.workers

    // 输出目录不从 UserPreference 恢复，始终跟随 AppConfig 的默认输出目录
    // （由 applyConfig 负责，确保设置面板修改后下载面板同步更新）
  } catch (e) {
    // 恢复失败静默处理，不影响正常使用
    console.warn('恢复用户偏好失败:', e)
  }
}

/**
 * 更新当前选区（由 map.js 回调）
 * @param {Array|null} bounds - [west, south, east, north] 或 null
 * @param {boolean} [fromRegion=false] - 是否由区划选择触发（跳过清除区划状态）
 */
export function setBounds(bounds, fromRegion = false) {
  if (bounds !== null) {
    // 仅手动框选时清除区划状态，区划选择触发时跳过（需求 4.4、6.5）
    if (!fromRegion) {
      clearRegionSelection()
    }
    currentBounds = bounds
  } else {
    // 清除手动框选时，若有选中区划则恢复其 BoundingBox（需求 4.5）
    const region = getSelectedRegion()
    if (region) {
      try {
        const rawBbox = computeBBoxFromFeature(region.feature)
        const [west, south] = gcj02ToWgs84(rawBbox[0], rawBbox[1])
        const [east, north] = gcj02ToWgs84(rawBbox[2], rawBbox[3])
        currentBounds = [west, south, east, north]
      } catch (_) {
        currentBounds = null
      }
    } else {
      currentBounds = null
    }
  }

  const box    = document.getElementById('boundsBox')
  const hint   = document.getElementById('boundsHint')
  const coords = document.getElementById('boundsCoords')
  const errEl  = document.getElementById('boundsError')

  if (currentBounds) {
    box.classList.add('has-bounds')
    hint.style.display = 'none'
    coords.style.display = 'block'
    coords.textContent =
      `东: ${currentBounds[2].toFixed(6)}  南: ${currentBounds[1].toFixed(6)}\n` +
      `西: ${currentBounds[0].toFixed(6)}  北: ${currentBounds[3].toFixed(6)}`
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
 * 用 AppConfig 初始化下载面板的默认值
 * 输出目录始终跟随 AppConfig，确保设置面板修改后下载面板同步
 * @param {object} config - AppConfig
 */
export function applyConfig(config) {
  if (!config) return
  if (config.outputDirectory) {
    document.getElementById('outputDir').value = config.outputDirectory
  }
  // workers 只在 UserPreference 未恢复时作为兜底
  const workersEl = document.getElementById('workers')
  if (workersEl && workersEl.value === '4' && config.workers) {
    workersEl.value = config.workers
  }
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
    // 同批次任务共享同一时间戳，确保多图层输出在同一父目录下
    const now = new Date()
    const pad = n => String(n).padStart(2, '0')
    const timeStr = `${now.getFullYear()}${pad(now.getMonth()+1)}${pad(now.getDate())}_${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`
    const batchName = `${taskName}_${timeStr}`
    for (const layerType of layers) {
      const req = {
        name:      batchName,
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
