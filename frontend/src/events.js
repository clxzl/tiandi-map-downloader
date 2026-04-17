/**
 * events.js - 封装 Wails 事件监听
 */
import { EventsOn } from './wailsjs/runtime/runtime.js'

const handlers = {
  'task:progress': [],
}

let registered = false

/**
 * 初始化事件监听（只注册一次）
 */
export function initEvents() {
  if (registered) return
  registered = true

  EventsOn('task:progress', (event) => {
    handlers['task:progress'].forEach(h => h(event))
  })
}

/**
 * 订阅任务进度事件
 * @param {function} handler
 */
export function onTaskProgress(handler) {
  handlers['task:progress'].push(handler)
}
