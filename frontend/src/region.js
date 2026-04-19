/**
 * region.js - 行政区划选择模块
 *
 * 数据来源：DataV GeoAtlas（阿里云）公开 API，无需 API Key
 * 覆盖范围：中国大陆省份 + 地级市
 */
import { SaveUserPreference, GetUserPreference } from './wailsjs/go/main/App.js'

// ── 常量 ──────────────────────────────────────────────

const DATAV_BASE = 'https://geo.datav.aliyun.com/areas/bound'
const CHINA_ADCODE = '100000'

// sessionStorage 缓存键
const CACHE_KEY_PROVINCES = 'datav_provinces'
const CACHE_KEY_CITIES_PREFIX = 'datav_cities_'

// ── 内部状态 ──────────────────────────────────────────

let _boundsCallback = null      // (bounds: [w,s,e,n] | null) => void
let _mapOverlayFns = null       // { setRegionOverlay, clearRegionOverlay }

let selectedProvince = null     // RegionEntry | null
let selectedCity = null         // RegionEntry | null
let isLoadingProvinces = false
let isLoadingCities = false

// ── GeoAtlas API 客户端 ───────────────────────────────

/**
 * 获取全国省份列表（含 GeoJSON Feature），优先读 sessionStorage 缓存
 * @returns {Promise<object[]>} GeoJSON Feature 数组
 */
async function fetchProvinces() {
  const cached = sessionStorage.getItem(CACHE_KEY_PROVINCES)
  if (cached) {
    try {
      return JSON.parse(cached)
    } catch (_) {
      sessionStorage.removeItem(CACHE_KEY_PROVINCES)
    }
  }

  const url = `${DATAV_BASE}/${CHINA_ADCODE}_full.json`
  const res = await fetch(url)
  if (!res.ok) {
    throw new Error(`获取省份列表失败：HTTP ${res.status}`)
  }
  const fc = await res.json()
  if (!fc || !Array.isArray(fc.features)) {
    throw new Error('省份数据格式错误：缺少 features 字段')
  }

  // 过滤掉全国本身（adcode === CHINA_ADCODE），只保留省级
  const features = fc.features.filter(
    f => f.properties && f.properties.level === 'province'
  )

  sessionStorage.setItem(CACHE_KEY_PROVINCES, JSON.stringify(features))
  return features
}

/**
 * 获取指定省份的城市列表（含 GeoJSON Feature），优先读 sessionStorage 缓存
 * @param {string} provinceAdcode - 省份行政编码
 * @returns {Promise<object[]>} GeoJSON Feature 数组
 */
async function fetchCities(provinceAdcode) {
  const cacheKey = `${CACHE_KEY_CITIES_PREFIX}${provinceAdcode}`
  const cached = sessionStorage.getItem(cacheKey)
  if (cached) {
    try {
      return JSON.parse(cached)
    } catch (_) {
      sessionStorage.removeItem(cacheKey)
    }
  }

  const url = `${DATAV_BASE}/${provinceAdcode}_full.json`
  const res = await fetch(url)
  if (!res.ok) {
    throw new Error(`获取城市列表失败：HTTP ${res.status}`)
  }
  const fc = await res.json()
  if (!fc || !Array.isArray(fc.features)) {
    throw new Error('城市数据格式错误：缺少 features 字段')
  }

  // 过滤掉省份本身，只保留城市级
  const features = fc.features.filter(
    f => f.properties && f.properties.level === 'city'
  )

  sessionStorage.setItem(cacheKey, JSON.stringify(features))
  return features
}

// ── BoundingBox 计算 ──────────────────────────────────

/**
 * 递归提取 GeoJSON Geometry 中的所有坐标点
 * 支持：Point / MultiPoint / LineString / MultiLineString /
 *       Polygon / MultiPolygon / GeometryCollection
 * @param {object} geometry - GeoJSON Geometry 对象
 * @returns {number[][]} 坐标点数组，每项为 [lng, lat]
 */
export function _extractCoords(geometry) {
  if (!geometry) return []

  switch (geometry.type) {
    case 'Point':
      return [geometry.coordinates]

    case 'MultiPoint':
    case 'LineString':
      return geometry.coordinates

    case 'MultiLineString':
    case 'Polygon':
      return geometry.coordinates.flat(1)

    case 'MultiPolygon':
      return geometry.coordinates.flat(2)

    case 'GeometryCollection':
      return (geometry.geometries || []).flatMap(_extractCoords)

    default:
      return []
  }
}

/**
 * 从 GeoJSON Feature 计算 BoundingBox
 * 优先使用 Feature.bbox 字段（若存在且长度为 4）
 * 否则遍历 geometry 坐标计算最小外接矩形
 * @param {object} feature - GeoJSON Feature
 * @returns {[number, number, number, number]} [west, south, east, north]，精度 6 位小数
 */
export function computeBBoxFromFeature(feature) {
  // 优先使用 Feature.bbox
  if (feature.bbox && feature.bbox.length === 4) {
    return feature.bbox.map(v => parseFloat(v.toFixed(6)))
  }

  const coords = _extractCoords(feature.geometry)
  if (coords.length === 0) {
    throw new Error('Feature 不包含任何坐标点，无法计算 BoundingBox')
  }

  let west = Infinity, south = Infinity, east = -Infinity, north = -Infinity
  for (const [lng, lat] of coords) {
    if (lng < west)  west  = lng
    if (lng > east)  east  = lng
    if (lat < south) south = lat
    if (lat > north) north = lat
  }

  return [
    parseFloat(west.toFixed(6)),
    parseFloat(south.toFixed(6)),
    parseFloat(east.toFixed(6)),
    parseFloat(north.toFixed(6)),
  ]
}

// ── GCJ-02 → WGS-84 坐标转换 ─────────────────────────
// DataV GeoAtlas 数据使用 GCJ-02（火星坐标系）
// 天地图瓦片使用 WGS-84，需要转换后才能正确对齐

const GCJ_A = 6378245.0          // 克拉索夫斯基椭球长半轴
const GCJ_EE = 0.00669342162296594323  // 第一偏心率平方

function _isOutOfChina(lng, lat) {
  return lng < 72.004 || lng > 137.8347 || lat < 0.8293 || lat > 55.8271
}

function _transformLat(x, y) {
  let ret = -100.0 + 2.0 * x + 3.0 * y + 0.2 * y * y + 0.1 * x * y + 0.2 * Math.sqrt(Math.abs(x))
  ret += (20.0 * Math.sin(6.0 * x * Math.PI) + 20.0 * Math.sin(2.0 * x * Math.PI)) * 2.0 / 3.0
  ret += (20.0 * Math.sin(y * Math.PI) + 40.0 * Math.sin(y / 3.0 * Math.PI)) * 2.0 / 3.0
  ret += (160.0 * Math.sin(y / 12.0 * Math.PI) + 320.0 * Math.sin(y * Math.PI / 30.0)) * 2.0 / 3.0
  return ret
}

function _transformLng(x, y) {
  let ret = 300.0 + x + 2.0 * y + 0.1 * x * x + 0.1 * x * y + 0.1 * Math.sqrt(Math.abs(x))
  ret += (20.0 * Math.sin(6.0 * x * Math.PI) + 20.0 * Math.sin(2.0 * x * Math.PI)) * 2.0 / 3.0
  ret += (20.0 * Math.sin(x * Math.PI) + 40.0 * Math.sin(x / 3.0 * Math.PI)) * 2.0 / 3.0
  ret += (150.0 * Math.sin(x / 12.0 * Math.PI) + 300.0 * Math.sin(x / 30.0 * Math.PI)) * 2.0 / 3.0
  return ret
}

/**
 * GCJ-02 → WGS-84 坐标转换
 * @param {number} lng - GCJ-02 经度
 * @param {number} lat - GCJ-02 纬度
 * @returns {[number, number]} [wgs84_lng, wgs84_lat]
 */
export function gcj02ToWgs84(lng, lat) {
  if (_isOutOfChina(lng, lat)) return [lng, lat]

  let dLat = _transformLat(lng - 105.0, lat - 35.0)
  let dLng = _transformLng(lng - 105.0, lat - 35.0)

  const radLat = lat / 180.0 * Math.PI
  let magic = Math.sin(radLat)
  magic = 1 - GCJ_EE * magic * magic
  const sqrtMagic = Math.sqrt(magic)

  dLat = (dLat * 180.0) / ((GCJ_A * (1 - GCJ_EE)) / (magic * sqrtMagic) * Math.PI)
  dLng = (dLng * 180.0) / (GCJ_A / sqrtMagic * Math.cos(radLat) * Math.PI)

  return [
    parseFloat((lng - dLng).toFixed(6)),
    parseFloat((lat - dLat).toFixed(6)),
  ]
}

/**
 * 将 GeoJSON Geometry 的所有坐标从 GCJ-02 转换为 WGS-84（深拷贝，不修改原对象）
 * @param {object} geometry - GeoJSON Geometry 对象
 * @returns {object} 转换后的新 Geometry 对象
 */
export function convertGeometryToWgs84(geometry) {
  if (!geometry) return geometry

  function convertCoord(coord) {
    return gcj02ToWgs84(coord[0], coord[1])
  }

  function convertRing(ring) {
    return ring.map(convertCoord)
  }

  switch (geometry.type) {
    case 'Point':
      return { ...geometry, coordinates: convertCoord(geometry.coordinates) }

    case 'MultiPoint':
    case 'LineString':
      return { ...geometry, coordinates: geometry.coordinates.map(convertCoord) }

    case 'MultiLineString':
    case 'Polygon':
      return { ...geometry, coordinates: geometry.coordinates.map(convertRing) }

    case 'MultiPolygon':
      return { ...geometry, coordinates: geometry.coordinates.map(poly => poly.map(convertRing)) }

    case 'GeometryCollection':
      return { ...geometry, geometries: geometry.geometries.map(convertGeometryToWgs84) }

    default:
      return geometry
  }
}

// ── RegionEntry 工厂 ──────────────────────────────────

/**
 * 将 GeoJSON Feature 转换为 RegionEntry
 * @param {object} feature
 * @returns {{ adcode: string, name: string, level: string, feature: object }}
 */
function featureToEntry(feature) {
  const p = feature.properties || {}
  return {
    adcode:  String(p.adcode || ''),
    name:    String(p.name   || ''),
    level:   String(p.level  || ''),
    feature,
  }
}

// ── UI 辅助 ───────────────────────────────────────────

function _showLoading(msg = '加载中...') {
  const el = document.getElementById('regionLoading')
  if (el) { el.textContent = msg; el.style.display = '' }
}

function _hideLoading() {
  const el = document.getElementById('regionLoading')
  if (el) el.style.display = 'none'
}

function _showError(msg) {
  const errEl  = document.getElementById('regionError')
  const msgEl  = document.getElementById('regionErrorMsg')
  if (msgEl) msgEl.textContent = msg
  if (errEl) errEl.style.display = ''
  _hideLoading()
}

function _hideError() {
  const el = document.getElementById('regionError')
  if (el) el.style.display = 'none'
}

/**
 * 渲染省份下拉选项
 * @param {object[]} features - GeoJSON Feature 数组
 */
export function renderProvinceOptions(features) {
  const sel = document.getElementById('provinceSelect')
  if (!sel) return
  // 保留占位项，清除其余
  while (sel.options.length > 1) sel.remove(1)
  for (const f of features) {
    const entry = featureToEntry(f)
    const opt = document.createElement('option')
    opt.value = entry.adcode
    opt.textContent = entry.name
    sel.appendChild(opt)
  }
}

/**
 * 渲染城市下拉选项并启用城市下拉
 * 第一项固定为"全省"，选中后使用省份的 BoundingBox
 * @param {object[]} features - GeoJSON Feature 数组
 * @param {string} provinceName - 省份名称，用于"全省"选项文本
 */
export function renderCityOptions(features, provinceName = '') {
  const sel = document.getElementById('citySelect')
  if (!sel) return
  while (sel.options.length > 1) sel.remove(1)

  // 第一项：全省
  const allOpt = document.createElement('option')
  allOpt.value = '__province__'
  allOpt.textContent = provinceName ? `全部（${provinceName}）` : '全部（整个省份）'
  sel.appendChild(allOpt)

  for (const f of features) {
    const entry = featureToEntry(f)
    const opt = document.createElement('option')
    opt.value = entry.adcode
    opt.textContent = entry.name
    sel.appendChild(opt)
  }
  sel.disabled = false
}

// ── 公开 API ──────────────────────────────────────────

/**
 * 初始化区划选择器
 * @param {function} boundsCallback - (bounds: [w,s,e,n] | null) => void
 * @param {{ setRegionOverlay: function, clearRegionOverlay: function }} mapOverlayFns
 */
export function initRegionSelector(boundsCallback, mapOverlayFns) {
  _boundsCallback  = boundsCallback
  _mapOverlayFns   = mapOverlayFns

  const provinceSelect = document.getElementById('provinceSelect')
  const citySelect     = document.getElementById('citySelect')
  const btnClear       = document.getElementById('btnClearRegion')
  const btnRetry       = document.getElementById('btnRetryRegion')

  // 省份下拉变更
  if (provinceSelect) {
    provinceSelect.addEventListener('change', async () => {
      const adcode = provinceSelect.value
      // 重置城市下拉
      if (citySelect) {
        citySelect.disabled = true
        while (citySelect.options.length > 1) citySelect.remove(1)
        citySelect.value = ''
      }
      selectedCity = null

      if (!adcode) {
        selectedProvince = null
        _hideClearBtn()
        return
      }

      // 找到对应 Feature
      const cached = sessionStorage.getItem(CACHE_KEY_PROVINCES)
      if (cached) {
        const features = JSON.parse(cached)
        const f = features.find(x => String(x.properties?.adcode) === adcode)
        if (f) selectedProvince = featureToEntry(f)
      }

      // 加载城市列表
      isLoadingCities = true
      _showLoading('加载城市...')
      _hideError()
      if (citySelect) citySelect.disabled = true

      try {
        const cityFeatures = await fetchCities(adcode)
        renderCityOptions(cityFeatures, selectedProvince?.name || '')
        _hideLoading()
      } catch (e) {
        _showError(`加载城市失败：${e.message}`)
      } finally {
        isLoadingCities = false
      }
    })
  }

  // 城市下拉变更
  if (citySelect) {
    citySelect.addEventListener('change', async () => {
      const adcode = citySelect.value
      if (!adcode) {
        selectedCity = null
        _hideClearBtn()
        return
      }

      // 特殊值：选择"全省"，使用省份的 BoundingBox
      if (adcode === '__province__') {
        selectedCity = null
        if (selectedProvince) {
          await _applyProvinceBounds(selectedProvince)
        }
        return
      }

      // 找到对应 Feature
      const provinceAdcode = provinceSelect?.value
      if (provinceAdcode) {
        const cacheKey = `${CACHE_KEY_CITIES_PREFIX}${provinceAdcode}`
        const cached = sessionStorage.getItem(cacheKey)
        if (cached) {
          const features = JSON.parse(cached)
          const f = features.find(x => String(x.properties?.adcode) === adcode)
          if (f) {
            await selectCity(featureToEntry(f))
          }
        }
      }
    })
  }

  // 清除按钮
  if (btnClear) {
    btnClear.addEventListener('click', () => {
      clearRegionSelection()
      if (_boundsCallback) _boundsCallback(null)
    })
  }

  // 重试按钮
  if (btnRetry) {
    btnRetry.addEventListener('click', async () => {
      _hideError()
      const provinceAdcode = provinceSelect?.value
      if (!provinceAdcode) {
        // 重试加载省份
        await _loadProvinces()
      } else {
        // 重试加载城市
        isLoadingCities = true
        _showLoading('加载城市...')
        if (citySelect) citySelect.disabled = true
        try {
          sessionStorage.removeItem(`${CACHE_KEY_CITIES_PREFIX}${provinceAdcode}`)
          const cityFeatures = await fetchCities(provinceAdcode)
          renderCityOptions(cityFeatures, selectedProvince?.name || '')
          _hideLoading()
        } catch (e) {
          _showError(`加载城市失败：${e.message}`)
        } finally {
          isLoadingCities = false
        }
      }
    })
  }

  // 初始加载省份列表
  _loadProvinces()
}

/**
 * 内部：应用省份级别的 BoundingBox 和高亮
 * @param {{ adcode: string, name: string, feature: object }} provinceEntry
 */
async function _applyProvinceBounds(provinceEntry) {
  try {
    const rawBbox = computeBBoxFromFeature(provinceEntry.feature)
    const [west, south] = gcj02ToWgs84(rawBbox[0], rawBbox[1])
    const [east, north] = gcj02ToWgs84(rawBbox[2], rawBbox[3])
    const bbox = [west, south, east, north]
    if (_boundsCallback) _boundsCallback(bbox)
    if (_mapOverlayFns?.setRegionOverlay) {
      _mapOverlayFns.setRegionOverlay(convertGeometryToWgs84(provinceEntry.feature.geometry))
    }
    _showClearBtn(provinceEntry.name)

    // 持久化省份 adcode
    try {
      const pref = await GetUserPreference()
      await SaveUserPreference({ ...pref, selectedRegionAdcode: provinceEntry.adcode })
    } catch (e) {
      console.warn('保存区划偏好失败（静默忽略）:', e)
    }
  } catch (e) {
    console.error('应用省份 BoundingBox 失败:', e)
  }
}

/**
 * 内部：加载并渲染省份列表
 */
async function _loadProvinces() {
  if (isLoadingProvinces) return
  isLoadingProvinces = true

  const sel = document.getElementById('provinceSelect')
  if (sel) sel.disabled = true
  _showLoading('加载省份...')
  _hideError()

  try {
    const features = await fetchProvinces()
    renderProvinceOptions(features)
    _hideLoading()
    if (sel) sel.disabled = false
  } catch (e) {
    _showError(`加载省份失败：${e.message}`)
    if (sel) sel.disabled = false
  } finally {
    isLoadingProvinces = false
  }
}

/**
 * 选中城市：设置 ActiveBounds、触发回调、绘制高亮、持久化
 * @param {{ adcode: string, name: string, level: string, feature: object }} entry
 */
export async function selectCity(entry) {
  selectedCity = entry

  let bbox
  try {
    const rawBbox = computeBBoxFromFeature(entry.feature)
    // DataV GeoAtlas 使用 GCJ-02，天地图瓦片使用 WGS-84，需要转换
    const [west,  south] = gcj02ToWgs84(rawBbox[0], rawBbox[1])
    const [east,  north] = gcj02ToWgs84(rawBbox[2], rawBbox[3])
    bbox = [west, south, east, north]
  } catch (e) {
    console.error('计算 BoundingBox 失败:', e)
    return
  }

  // 触发 boundsCallback（与手动框选相同路径）
  if (_boundsCallback) _boundsCallback(bbox)

  // 地图高亮（GCJ-02 → WGS-84，与天地图底图对齐）
  if (_mapOverlayFns?.setRegionOverlay) {
    try {
      _mapOverlayFns.setRegionOverlay(convertGeometryToWgs84(entry.feature.geometry))
    } catch (e) {
      console.warn('绘制区划高亮失败（静默忽略）:', e)
    }
  }

  // 显示清除按钮
  _showClearBtn(entry.name)

  // 持久化
  try {
    const pref = await GetUserPreference()
    await SaveUserPreference({ ...pref, selectedRegionAdcode: entry.adcode })
  } catch (e) {
    console.warn('保存区划偏好失败（静默忽略）:', e)
  }
}

/**
 * 获取当前选中的区划（城市优先，无城市则返回省份）
 * @returns {{ adcode: string, name: string, level: string, feature: object } | null}
 */
export function getSelectedRegion() {
  return selectedCity || selectedProvince || null
}

/**
 * 清除区划选择状态（手动框选时调用）
 */
export function clearRegionSelection() {
  selectedProvince = null
  selectedCity     = null

  const provinceSelect = document.getElementById('provinceSelect')
  const citySelect     = document.getElementById('citySelect')

  if (provinceSelect) provinceSelect.value = ''
  if (citySelect) {
    citySelect.value    = ''
    citySelect.disabled = true
    while (citySelect.options.length > 1) citySelect.remove(1)
  }

  _hideClearBtn()

  if (_mapOverlayFns?.clearRegionOverlay) {
    try {
      _mapOverlayFns.clearRegionOverlay()
    } catch (e) {
      console.warn('清除区划高亮失败（静默忽略）:', e)
    }
  }
}

/**
 * 应用启动时恢复持久化的区划选择
 * @param {string} adcode - 上次选中的区划 adcode
 */
export async function restoreRegionSelection(adcode) {
  if (!adcode) return

  try {
    // 确保省份列表已加载
    const provinceFeatures = await fetchProvinces()

    // 先在省份中查找
    const provinceFeature = provinceFeatures.find(
      f => String(f.properties?.adcode) === adcode
    )
    if (provinceFeature) {
      const entry = featureToEntry(provinceFeature)
      selectedProvince = entry
      const sel = document.getElementById('provinceSelect')
      if (sel) sel.value = adcode

      // 省份级别：直接设置 bounds 和高亮（GCJ-02 → WGS-84）
      const rawBbox = computeBBoxFromFeature(provinceFeature)
      const [west,  south] = gcj02ToWgs84(rawBbox[0], rawBbox[1])
      const [east,  north] = gcj02ToWgs84(rawBbox[2], rawBbox[3])
      const bbox = [west, south, east, north]
      if (_boundsCallback) _boundsCallback(bbox)
      if (_mapOverlayFns?.setRegionOverlay) {
        _mapOverlayFns.setRegionOverlay(convertGeometryToWgs84(provinceFeature.geometry))
      }
      _showClearBtn(entry.name)
      return
    }

    // 在城市中查找：需要遍历所有省份的城市列表
    // 先尝试从已缓存的城市数据中查找
    for (const pf of provinceFeatures) {
      const pAdcode = String(pf.properties?.adcode)
      const cacheKey = `${CACHE_KEY_CITIES_PREFIX}${pAdcode}`
      const cached = sessionStorage.getItem(cacheKey)
      if (!cached) continue

      const cityFeatures = JSON.parse(cached)
      const cityFeature = cityFeatures.find(
        f => String(f.properties?.adcode) === adcode
      )
      if (cityFeature) {
        // 恢复省份选中
        selectedProvince = featureToEntry(pf)
        const provinceSelect = document.getElementById('provinceSelect')
        if (provinceSelect) provinceSelect.value = pAdcode

        // 加载并渲染城市列表
        renderCityOptions(cityFeatures, featureToEntry(pf).name)
        const citySelect = document.getElementById('citySelect')
        if (citySelect) citySelect.value = adcode

        // 恢复城市选中
        await selectCity(featureToEntry(cityFeature))
        return
      }
    }

    // adcode 在当前列表中不存在，静默忽略
    console.warn(`restoreRegionSelection: adcode "${adcode}" 不在当前区划列表中，已忽略`)
  } catch (e) {
    // 恢复失败静默忽略，不影响应用启动
    console.warn('恢复区划选择失败（静默忽略）:', e)
  }
}

// ── 内部 UI 辅助 ──────────────────────────────────────

function _showClearBtn(name) {
  const btn = document.getElementById('btnClearRegion')
  if (btn) {
    btn.title = `清除区划选择：${name}`
    btn.style.display = ''
  }
}

function _hideClearBtn() {
  const btn = document.getElementById('btnClearRegion')
  if (btn) btn.style.display = 'none'
}
