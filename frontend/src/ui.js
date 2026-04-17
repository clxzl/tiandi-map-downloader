/**
 * ui.js - 全局 UI 工具（加载遮罩、错误对话框）
 */

let loadingTimer = null

/**
 * 显示加载遮罩（超过 300ms 才显示）
 * @param {string} text
 */
export function showLoading(text = '处理中...') {
  document.getElementById('loadingText').textContent = text
  loadingTimer = setTimeout(() => {
    document.getElementById('loading-overlay').classList.add('show')
  }, 300)
}

/**
 * 隐藏加载遮罩
 */
export function hideLoading() {
  clearTimeout(loadingTimer)
  document.getElementById('loading-overlay').classList.remove('show')
}

/**
 * 显示错误对话框
 * @param {string} title
 * @param {string} msg
 */
export function showError(title, msg) {
  document.getElementById('errorTitle').textContent = title || '操作失败'
  document.getElementById('errorMsg').textContent = msg || '未知错误'
  document.getElementById('error-dialog').classList.add('show')
}

/**
 * 包装异步调用，自动显示加载遮罩和错误处理
 * @param {function} fn
 * @param {string} loadingText
 * @returns {Promise<any>}
 */
export async function withLoading(fn, loadingText = '处理中...') {
  showLoading(loadingText)
  try {
    return await fn()
  } catch (e) {
    showError('操作失败', String(e))
    throw e
  } finally {
    hideLoading()
  }
}
