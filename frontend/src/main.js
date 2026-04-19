/**
 * main.js - 应用入口，模块化初始化
 */
import './styles/base.css'
import './styles/layout.css'
import './styles/components.css'
import './styles/panels.css'

import { GetAllTasks, GetUserPreference } from './wailsjs/go/main/App.js'
import { initEvents, onTaskProgress } from './events.js'
import { initMap, setRegionOverlay, clearRegionOverlay } from './map.js'
import { initParams, setBounds, applyConfig, restorePreference } from './params.js'
import { initTasks, handleTaskProgress, loadTasks } from './tasks.js'
import { initConfig } from './config.js'
import { initFiles, refreshFiles } from './files.js'
import { showError } from './ui.js'
import { initRegionSelector, restoreRegionSelection } from './region.js'

// ── 全局状态 ──────────────────────────────────────────
const AppState = {
  currentBounds:    null,
  isDownloading:    false,
  totalDownloaded:  0,
  runningCount:     0,
}

// ── 标签页切换 ────────────────────────────────────────
function initTabs() {
  document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      const tab = btn.dataset.tab
      document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'))
      document.querySelectorAll('.tab-panel').forEach(p => p.classList.remove('active'))
      btn.classList.add('active')
      document.getElementById(`panel-${tab}`).classList.add('active')

      // 切换到文件面板时自动刷新
      if (tab === 'files') refreshFiles()
    })
  })
}

// ── 状态栏更新 ────────────────────────────────────────
function updateStatusBar(runningCount, totalTiles) {
  AppState.runningCount    = runningCount
  AppState.totalDownloaded = totalTiles
  document.getElementById('statusRunning').textContent = runningCount
  document.getElementById('statusTiles').textContent   = totalTiles.toLocaleString()
}

// ── 首次引导 ──────────────────────────────────────────
function initGuide() {
  const guided = localStorage.getItem('tiler_guided')
  if (!guided) {
    document.getElementById('guide-overlay').classList.add('show')
  }
  document.getElementById('btnGuideClose').addEventListener('click', () => {
    document.getElementById('guide-overlay').classList.remove('show')
    localStorage.setItem('tiler_guided', '1')
  })
}

// ── 关闭前确认 ────────────────────────────────────────
function initBeforeClose() {
  // Wails 关闭事件（通过 runtime）
  // 使用 beforeunload 作为备用
  window.addEventListener('beforeunload', (e) => {
    if (AppState.runningCount > 0) {
      e.preventDefault()
      e.returnValue = '有任务正在运行，确定要退出吗？'
    }
  })
}

// ── 全局错误处理 ──────────────────────────────────────
function initErrorHandling() {
  window.addEventListener('unhandledrejection', (e) => {
    console.error('[unhandledrejection]', e.reason)
    showError('发生未知错误', String(e.reason))
  })
  window.addEventListener('error', (e) => {
    console.error('[error]', e.message)
  })
}

// ── 主初始化 ──────────────────────────────────────────
async function main() {
  initErrorHandling()
  initTabs()
  initGuide()
  initBeforeClose()

  // 初始化 Wails 事件
  initEvents()

  // 订阅任务进度事件
  onTaskProgress((event) => {
    handleTaskProgress(event)
    // 任务完成时刷新文件列表
    if (event.status === 'completed') {
      refreshFiles()
    }
  })

  // 初始化地图
  initMap('map', (bounds) => {
    AppState.currentBounds = bounds
    setBounds(bounds)
  })

  // 初始化区划选择器（在地图初始化之后，确保 mapInstance 已就绪）
  initRegionSelector(
    (bounds) => {
      AppState.currentBounds = bounds
      setBounds(bounds, true)  // fromRegion=true，跳过清除区划状态
    },
    { setRegionOverlay, clearRegionOverlay }
  )

  // 初始化任务面板
  initTasks(updateStatusBar)

  // 初始化配置，获取默认值
  let config = null
  try {
    config = await initConfig()
  } catch {
    config = { workers: 4, outputDirectory: 'output', timeDelay: 50 }
  }

  // 初始化参数面板
  initParams((taskIds) => {
    console.log('Tasks created:', taskIds)
  })

  // 从数据库恢复上次的下载参数（优先级高于 AppConfig 默认值）
  await restorePreference()

  // 恢复上次选中的行政区划（在 restorePreference 之后执行）
  try {
    const pref = await GetUserPreference()
    if (pref?.selectedRegionAdcode) {
      await restoreRegionSelection(pref.selectedRegionAdcode)
    }
  } catch (e) {
    console.warn('恢复区划选择失败（静默忽略）:', e)
  }

  // AppConfig 作为兜底（当 UserPreference 中无值时）
  applyConfig(config)

  // 初始化文件面板
  initFiles()

  // 加载已有任务
  try {
    const tasks = await GetAllTasks()
    loadTasks(tasks)
  } catch (e) {
    console.warn('加载任务列表失败:', e)
  }

  // 更新版本号
  document.getElementById('statusVersion').textContent = 'v0.3.0'
}

// 等待 DOM 就绪
if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', main)
} else {
  main()
}
