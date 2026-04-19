/**
 * map.js - 天地图底图初始化与区域绘制
 * 瓦片通过本地代理 /proxy/tile 加载，绕过 WebView2 外部请求限制
 */
import 'leaflet'
import 'leaflet-draw'

// 本地代理 URL（后端转发到天地图）
// 格式：/proxy/tile?T={layerType}&x={x}&y={y}&z={z}
const PROXY_TILE_URL = '/proxy/tile?T=img_w&x={x}&y={y}&z={z}'

// 汉化 Leaflet.Draw 提示文字
function applyChineseLocale() {
  if (!L.drawLocal) return
  L.drawLocal.draw.toolbar.buttons.rectangle = '框选下载区域'
  L.drawLocal.draw.toolbar.actions.title = '取消绘制'
  L.drawLocal.draw.toolbar.actions.text = '取消'
  L.drawLocal.draw.toolbar.finish = { title: '完成绘制', text: '完成' }
  L.drawLocal.draw.toolbar.undo = { title: '删除最后一个点', text: '删除最后一个点' }
  L.drawLocal.draw.handlers.rectangle = {
    tooltip: { start: '按住鼠标左键拖拽，框选下载区域' },
  }
  L.drawLocal.edit.toolbar.actions.save = { title: '保存修改', text: '保存' }
  L.drawLocal.edit.toolbar.actions.cancel = { title: '取消修改', text: '取消' }
  L.drawLocal.edit.toolbar.actions.clearAll = { title: '清除所有', text: '清除所有' }
  L.drawLocal.edit.toolbar.buttons.edit = '编辑选区'
  L.drawLocal.edit.toolbar.buttons.editDisabled = '无可编辑的选区'
  L.drawLocal.edit.toolbar.buttons.remove = '删除选区'
  L.drawLocal.edit.toolbar.buttons.removeDisabled = '无可删除的选区'
  L.drawLocal.edit.handlers.edit = {
    tooltip: { text: '拖拽控制点修改选区', subtext: '点击取消撤销修改' },
  }
  L.drawLocal.edit.handlers.remove = {
    tooltip: { text: '点击选区将其删除' },
  }
}

let mapInstance = null
let drawnItems = null
let currentBoundsLayer = null
let onBoundsChange = null  // 外部回调
let regionLayer = null     // 区划边界高亮图层

/**
 * 初始化地图
 * @param {string} containerId - 地图容器 ID
 * @param {function} boundsCallback - 区域变化回调 (bounds | null)
 */
export function initMap(containerId, boundsCallback) {
  onBoundsChange = boundsCallback

  // 应用中文本地化
  applyChineseLocale()

  mapInstance = L.map(containerId, {
    center: [32.06, 118.78],
    zoom: 10,
    minZoom: 1,
    maxZoom: 18,
    zoomControl: true,
  })

  // 天地图影像底图（通过本地代理）
  L.tileLayer(PROXY_TILE_URL, {
    attribution: '© 天地图',
    maxZoom: 18,
    tileSize: 256,
  }).addTo(mapInstance)

  // 叠加影像标注图层
  L.tileLayer('/proxy/tile?T=cia_w&x={x}&y={y}&z={z}', {
    maxZoom: 18,
    tileSize: 256,
    opacity: 1,
  }).addTo(mapInstance)

  // 绘制图层
  drawnItems = new L.FeatureGroup()
  mapInstance.addLayer(drawnItems)

  // 绘制控件（只允许矩形）
  const drawControl = new L.Control.Draw({
    position: 'topright',
    draw: {
      polygon:      false,
      polyline:     false,
      circle:       false,
      marker:       false,
      circlemarker: false,
      rectangle: {
        shapeOptions: {
          color: '#ff4444',
          weight: 3,
          fillColor: '#ff4444',
          fillOpacity: 0.15,
          dashArray: null,
        },
        showArea: false,
      },
    },
    edit: {
      featureGroup: drawnItems,
      remove: true,
    },
  })
  mapInstance.addControl(drawControl)

  // 地图操作提示（无选区时显示）
  const hintControl = L.Control.extend({
    options: { position: 'bottomleft' },
    onAdd() {
      const div = L.DomUtil.create('div', 'map-hint')
      div.innerHTML = '📐 点击右上角矩形图标，拖拽框选下载区域'
      div.id = 'mapHint'
      return div
    },
  })
  mapInstance.addControl(new hintControl())

  // 绘制完成
  mapInstance.on(L.Draw.Event.CREATED, (e) => {
    drawnItems.clearLayers()
    currentBoundsLayer = e.layer

    // 设置醒目的矩形样式
    currentBoundsLayer.setStyle({
      color: '#ff4444',
      weight: 3,
      fillColor: '#ff4444',
      fillOpacity: 0.15,
      opacity: 1,
    })

    drawnItems.addLayer(currentBoundsLayer)
    _notifyBounds(e.layer.getBounds())
    // 隐藏提示
    const hint = document.getElementById('mapHint')
    if (hint) hint.style.display = 'none'
  })

  // 编辑完成
  mapInstance.on(L.Draw.Event.EDITED, (e) => {
    e.layers.eachLayer((layer) => {
      currentBoundsLayer = layer
      _notifyBounds(layer.getBounds())
    })
  })

  // 删除
  mapInstance.on(L.Draw.Event.DELETED, () => {
    currentBoundsLayer = null
    if (onBoundsChange) onBoundsChange(null)
    // 重新显示提示
    const hint = document.getElementById('mapHint')
    if (hint) hint.style.display = ''
  })
}

/**
 * 更新地图上的估算 Tooltip（已移除，保留空函数避免引用错误）
 */
export function updateEstimateTooltip() {}

/**
 * 在地图上绘制区划边界高亮图层，并自动调整视野
 * @param {object} geojsonGeometry - GeoJSON Geometry 对象
 */
export function setRegionOverlay(geojsonGeometry) {
  clearRegionOverlay()
  try {
    regionLayer = L.geoJSON(geojsonGeometry, {
      style: {
        color:       '#2196F3',
        weight:      2,
        fillColor:   '#2196F3',
        fillOpacity: 0.1,
        opacity:     0.8,
      },
    }).addTo(mapInstance)
    mapInstance.fitBounds(regionLayer.getBounds())
  } catch (e) {
    console.warn('setRegionOverlay 失败（静默忽略）:', e)
    regionLayer = null
  }
}

/**
 * 清除区划边界高亮图层
 */
export function clearRegionOverlay() {
  if (regionLayer) {
    try {
      mapInstance.removeLayer(regionLayer)
    } catch (_) {}
    regionLayer = null
  }
}

function _notifyBounds(leafletBounds) {
  const bounds = [
    parseFloat(leafletBounds.getWest().toFixed(6)),
    parseFloat(leafletBounds.getSouth().toFixed(6)),
    parseFloat(leafletBounds.getEast().toFixed(6)),
    parseFloat(leafletBounds.getNorth().toFixed(6)),
  ]
  if (onBoundsChange) onBoundsChange(bounds)
}
