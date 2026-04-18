/**
 * config.js - 配置面板逻辑
 */
import { GetConfig, SaveConfig, ResetConfig, SelectOutputDirectory } from './wailsjs/go/main/App.js'
import { showError } from './ui.js'

let isDirty = false

/**
 * 初始化配置面板
 * @returns {Promise<object>} 当前配置
 */
export async function initConfig() {
  const config = await _loadAndApply()

  // 标记脏状态
  document.getElementById('cfgWorkers').addEventListener('input', () => { isDirty = true })
  document.getElementById('cfgTimeDelay').addEventListener('input', () => { isDirty = true })
  document.getElementById('cfgOutputDir').addEventListener('input', () => { isDirty = true })

  // 浏览目录
  document.getElementById('btnCfgBrowseDir').addEventListener('click', async () => {
    try {
      const dir = await SelectOutputDirectory()
      if (dir) {
        document.getElementById('cfgOutputDir').value = dir
        isDirty = true
      }
    } catch (e) {
      showError('选择目录失败', String(e))
    }
  })

  // 保存
  document.getElementById('btnSaveConfig').addEventListener('click', async () => {
    try {
      const cfg = _readForm()
      await SaveConfig(cfg)
      isDirty = false
      // 同步更新下载面板的输出目录
      const downloadOutputEl = document.getElementById('outputDir')
      if (downloadOutputEl) {
        downloadOutputEl.value = cfg.outputDirectory
      }
      alert('配置已保存')
    } catch (e) {
      showError('保存配置失败', String(e))
    }
  })

  // 恢复默认
  document.getElementById('btnResetConfig').addEventListener('click', async () => {
    if (!confirm('确定要恢复默认配置吗？')) return
    try {
      await ResetConfig()
      await _loadAndApply()
      isDirty = false
      // 同步更新下载面板的输出目录为默认值
      const downloadOutputEl = document.getElementById('outputDir')
      if (downloadOutputEl) {
        downloadOutputEl.value = document.getElementById('cfgOutputDir').value
      }
    } catch (e) {
      showError('重置配置失败', String(e))
    }
  })

  return config
}

/**
 * 检查是否有未保存的配置（关闭前调用）
 * @returns {boolean}
 */
export function hasUnsavedConfig() {
  return isDirty
}

// ── 内部函数 ──────────────────────────────────────────

async function _loadAndApply() {
  try {
    const cfg = await GetConfig()
    if (cfg) {
      document.getElementById('cfgWorkers').value   = cfg.workers ?? 4
      document.getElementById('cfgTimeDelay').value = cfg.timeDelay ?? 50
      document.getElementById('cfgOutputDir').value = cfg.outputDirectory || 'output'
    }
    return cfg
  } catch {
    return { workers: 4, outputDirectory: 'output', timeDelay: 50 }
  }
}

function _readForm() {
  return {
    workers:         parseInt(document.getElementById('cfgWorkers').value) || 4,
    outputDirectory: document.getElementById('cfgOutputDir').value || 'output',
    timeDelay:       parseInt(document.getElementById('cfgTimeDelay').value) ?? 50,
  }
}
