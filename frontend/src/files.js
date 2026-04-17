/**
 * files.js - 输出文件面板
 */
import { GetOutputFiles, OpenDirectory } from './wailsjs/go/main/App.js'
import { formatSize, formatDateTime } from './utils.js'
import { showError } from './ui.js'

/**
 * 初始化文件面板
 */
export function initFiles() {
  document.getElementById('btnRefreshFiles').addEventListener('click', refreshFiles)
}

/**
 * 刷新文件列表
 */
export async function refreshFiles() {
  try {
    const files = await GetOutputFiles()
    renderFiles(files || [])
  } catch (e) {
    showError('获取文件列表失败', String(e))
  }
}

function renderFiles(files) {
  const list = document.getElementById('filesList')

  if (!files || files.length === 0) {
    list.innerHTML = '<div class="files-empty">暂无输出文件</div>'
    return
  }

  // 按修改时间降序
  files.sort((a, b) => new Date(b.modTime) - new Date(a.modTime))

  list.innerHTML = ''
  files.forEach(f => {
    const item = document.createElement('div')
    item.className = 'file-item'
    item.innerHTML = `
      <span class="file-icon">${f.isDir ? '📁' : '📄'}</span>
      <div class="file-info">
        <div class="file-name" title="${f.path}">${f.name}</div>
        <div class="file-meta">${formatSize(f.size)} · ${formatDateTime(f.modTime)}</div>
      </div>
    `
    item.addEventListener('click', () => {
      OpenDirectory(f.path).catch(e => showError('打开失败', String(e)))
    })
    list.appendChild(item)
  })
}
