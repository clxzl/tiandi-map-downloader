/**
 * tasks.js - 任务列表渲染与控制
 */
import { STATUS_LABELS, STATUS_BADGE_CLASS, formatSpeed, formatProgress, formatDuration, formatDateTime } from './utils.js'
import { PauseTask, ResumeTask, CancelTask, ClearCompletedTasks, OpenDirectory } from './wailsjs/go/main/App.js'
import { showError } from './ui.js'

// 任务数据 Map: taskId -> TaskProgressEvent
const tasksMap = new Map()
let currentFilter = 'all'

// 外部状态回调
let onStatsChange = null

/**
 * 初始化任务面板
 * @param {function} statsCallback - (runningCount, totalTiles) => void
 */
export function initTasks(statsCallback) {
  onStatsChange = statsCallback

  // 筛选按钮
  document.querySelectorAll('.filter-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      document.querySelectorAll('.filter-btn').forEach(b => b.classList.remove('active'))
      btn.classList.add('active')
      currentFilter = btn.dataset.filter
      renderTaskList()
    })
  })

  // 清除已完成
  document.getElementById('btnClearCompleted').addEventListener('click', async () => {
    try {
      const count = await ClearCompletedTasks()
      // 从本地 map 中移除
      for (const [id, t] of tasksMap) {
        if (t.status === 'completed' || t.status === 'cancelled') {
          tasksMap.delete(id)
        }
      }
      renderTaskList()
      _updateStats()
    } catch (e) {
      showError('清除失败', String(e))
    }
  })
}

/**
 * 处理任务进度事件（由 events.js 调用）
 * @param {object} event - TaskProgressEvent
 */
export function handleTaskProgress(event) {
  if (!event || !event.taskId) return

  const existing = tasksMap.get(event.taskId) || {}
  tasksMap.set(event.taskId, {
    ...existing,
    ...event,
    startTime: existing.startTime || new Date().toISOString(),
  })

  renderTaskCard(event.taskId)
  _updateStats()
}

/**
 * 从后端加载所有任务（启动时调用）
 * @param {Array} tasks
 */
export function loadTasks(tasks) {
  if (!tasks) return
  tasks.forEach(t => {
    tasksMap.set(t.id, {
      taskId:    t.id,
      name:      t.name || t.id,
      layerType: t.layerType || '',
      status:    t.status,
      progress:  t.progress,
      current:   t.current || 0,
      total:     t.total || 0,
      speed:     t.speed || 0,
      message:   t.message || '',
      outputDir: t.outputDir || '',
      error:     t.error || '',
      startTime: t.startTime,
      endTime:   t.endTime,
    })
  })
  renderTaskList()
  _updateStats()
}

// ── 渲染 ──────────────────────────────────────────────

function renderTaskList() {
  const list = document.getElementById('tasksList')
  const filtered = _getFiltered()

  if (filtered.length === 0) {
    list.innerHTML = '<div class="tasks-empty">暂无任务</div>'
    return
  }

  // 按时间降序
  filtered.sort((a, b) => new Date(b.startTime) - new Date(a.startTime))

  list.innerHTML = ''
  filtered.forEach(t => {
    const card = _buildCard(t)
    list.appendChild(card)
  })
}

function renderTaskCard(taskId) {
  const t = tasksMap.get(taskId)
  if (!t) return

  // 如果当前筛选不包含该任务，重新渲染整个列表
  if (currentFilter !== 'all' && t.status !== currentFilter) {
    renderTaskList()
    return
  }

  const existing = document.getElementById(`task-card-${taskId}`)
  const card = _buildCard(t)

  if (existing) {
    existing.replaceWith(card)
  } else {
    const list = document.getElementById('tasksList')
    const empty = list.querySelector('.tasks-empty')
    if (empty) empty.remove()
    list.insertBefore(card, list.firstChild)
  }
}

function _buildCard(t) {
  const card = document.createElement('div')
  card.className = 'task-card'
  card.id = `task-card-${t.taskId}`

  const statusLabel = STATUS_LABELS[t.status] || t.status
  const badgeClass  = STATUS_BADGE_CLASS[t.status] || ''
  const progress    = Math.min(100, Math.max(0, Math.round(t.progress || 0)))
  const fillClass   = t.status === 'completed' ? 'done' : t.status === 'failed' ? 'fail' : ''

  const layerNames = {
    img_w: '影像图', cia_w: '影像标注图', vec_w: '矢量图', cva_w: '矢量标注图',
  }
  const layerLabel = layerNames[t.layerType] || t.layerType || ''

  let extraHtml = ''
  if (t.status === 'running' || t.status === 'paused') {
    extraHtml += `<div class="task-stats">
      <span>${formatProgress(t.current, t.total)}</span>
      <span>${formatSpeed(t.speed)}</span>
    </div>`
  }
  if (t.status === 'completed' && t.outputDir) {
    const elapsed = t.endTime && t.startTime
      ? formatDuration(new Date(t.endTime) - new Date(t.startTime))
      : ''
    extraHtml += `<div class="task-output">
      耗时 ${elapsed}　
      <a id="open-dir-${t.taskId}">📂 打开目录</a>
    </div>`
  }
  if (t.status === 'failed' && t.error) {
    extraHtml += `<div class="task-error">❌ ${t.error}</div>`
  }
  if (t.message && t.status === 'running') {
    extraHtml += `<div class="task-message">${t.message}</div>`
  }

  // 控制按钮
  let actionsHtml = ''
  if (t.status === 'running') {
    actionsHtml = `
      <button class="task-btn pause"  data-id="${t.taskId}" data-action="pause">暂停</button>
      <button class="task-btn cancel" data-id="${t.taskId}" data-action="cancel">取消</button>`
  } else if (t.status === 'paused') {
    actionsHtml = `
      <button class="task-btn resume" data-id="${t.taskId}" data-action="resume">恢复</button>
      <button class="task-btn cancel" data-id="${t.taskId}" data-action="cancel">取消</button>`
  }

  card.innerHTML = `
    <div class="task-card-header">
      <div>
        <div class="task-name">${t.name || t.taskId}</div>
        ${layerLabel ? `<div class="task-layer">${layerLabel}</div>` : ''}
      </div>
      <span class="task-badge ${badgeClass}">${statusLabel}</span>
    </div>
    <div class="task-progress-bar">
      <div class="task-progress-fill ${fillClass}" style="width:${progress}%"></div>
    </div>
    ${extraHtml}
    ${actionsHtml ? `<div class="task-actions">${actionsHtml}</div>` : ''}
  `

  // 绑定事件
  card.querySelectorAll('[data-action]').forEach(btn => {
    btn.addEventListener('click', () => _handleAction(btn.dataset.id, btn.dataset.action))
  })
  const openDirBtn = card.querySelector(`#open-dir-${t.taskId}`)
  if (openDirBtn) {
    openDirBtn.addEventListener('click', () => OpenDirectory(t.outputDir).catch(e => showError('打开目录失败', String(e))))
  }

  return card
}

async function _handleAction(taskId, action) {
  try {
    if (action === 'pause') {
      await PauseTask(taskId)
    } else if (action === 'resume') {
      await ResumeTask(taskId)
    } else if (action === 'cancel') {
      if (!confirm('确定要取消该任务吗？已下载的文件将保留。')) return
      await CancelTask(taskId)
    }
  } catch (e) {
    showError('操作失败', String(e))
  }
}

function _getFiltered() {
  const all = Array.from(tasksMap.values())
  if (currentFilter === 'all') return all
  return all.filter(t => t.status === currentFilter)
}

function _updateStats() {
  if (!onStatsChange) return
  let running = 0
  let tiles = 0
  for (const t of tasksMap.values()) {
    if (t.status === 'running') running++
    tiles += (t.current || 0)
  }
  onStatsChange(running, tiles)
}
