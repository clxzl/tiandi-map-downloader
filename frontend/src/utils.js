/**
 * utils.js - 格式化工具函数
 */

/** 任务状态 → 中文标签 */
export const STATUS_LABELS = {
  pending:   '等待中',
  running:   '下载中',
  paused:    '已暂停',
  completed: '已完成',
  failed:    '已失败',
  cancelled: '已取消',
}

/** 任务状态 → badge CSS 类 */
export const STATUS_BADGE_CLASS = {
  pending:   'badge-pending',
  running:   'badge-running',
  paused:    'badge-paused',
  completed: 'badge-completed',
  failed:    'badge-failed',
  cancelled: 'badge-cancelled',
}

/**
 * 格式化下载速度
 * @param {number} tilesPerSec
 * @returns {string}
 */
export function formatSpeed(tilesPerSec) {
  if (!tilesPerSec || tilesPerSec <= 0) return '0 瓦片/秒'
  return `${Math.round(tilesPerSec)} 瓦片/秒`
}

/**
 * 格式化文件大小
 * @param {number} bytes
 * @returns {string}
 */
export function formatSize(bytes) {
  if (!bytes || bytes <= 0) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
}

/**
 * 格式化时长（毫秒）
 * @param {number} ms
 * @returns {string}
 */
export function formatDuration(ms) {
  if (!ms || ms <= 0) return '0秒'
  const s = Math.floor(ms / 1000)
  if (s < 60) return `${s}秒`
  const m = Math.floor(s / 60)
  const rs = s % 60
  if (m < 60) return rs > 0 ? `${m}分${rs}秒` : `${m}分`
  const h = Math.floor(m / 60)
  const rm = m % 60
  return rm > 0 ? `${h}时${rm}分` : `${h}时`
}

/**
 * 格式化进度（已下载/总数）
 * @param {number} current
 * @param {number} total
 * @returns {string}
 */
export function formatProgress(current, total) {
  return `${current ?? 0} / ${total ?? 0}`
}

/**
 * 格式化日期时间
 * @param {string|Date} dt
 * @returns {string}
 */
export function formatDateTime(dt) {
  if (!dt) return ''
  const d = new Date(dt)
  if (isNaN(d.getTime())) return ''
  return d.toLocaleString('zh-CN', { hour12: false })
}

/**
 * 防抖
 * @param {Function} fn
 * @param {number} delay
 * @returns {Function}
 */
export function debounce(fn, delay) {
  let timer = null
  return function (...args) {
    clearTimeout(timer)
    timer = setTimeout(() => fn.apply(this, args), delay)
  }
}
