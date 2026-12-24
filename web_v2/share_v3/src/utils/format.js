/**
 * utils/format.js
 *
 * 展示层格式化工具：时间、文件大小、文件类型（图标 / 配色）。
 * 原先是分散在 file-list / file-search-list / share-file / view-log-list 里复制粘贴的代码。
 */

const IMAGE_EXT = ['jpg', 'jpeg', 'png', 'gif', 'bmp', 'webp', 'svg', 'ico', 'tif', 'tiff', 'avif']
const VIDEO_EXT = ['mp4', 'mkv', 'avi', 'mov', 'wmv', 'flv', 'webm', 'm4v', 'mpeg', '3gp']
const AUDIO_EXT = ['mp3', 'wav', 'flac', 'ape', 'ogg', 'm4a', 'aac', 'wma']

function pad (value) {
  return String(value).padStart(2, '0')
}

function toDate (value) {
  if (value === '' || value === null || value === undefined) {
    return null
  }
  const date = value instanceof Date ? value : new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

/** 2026年12月1日 17:12 */
export function formatDateTime (value) {
  const date = toDate(value)
  if (!date) {
    return ''
  }
  return `${date.getFullYear()}年${date.getMonth() + 1}月${date.getDate()}日 ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/** 2026-12-01 17:12 */
export function formatShortDateTime (value) {
  const date = toDate(value)
  if (!date) {
    return ''
  }
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/** 刚刚 / 5 分钟前 / 3 小时前 / 2 天前 / 具体日期 */
export function formatRelativeTime (value) {
  const date = toDate(value)
  if (!date) {
    return ''
  }
  const diff = Date.now() - date.getTime()
  if (diff < 0) {
    return formatDateTime(value)
  }
  const minute = 60 * 1000
  const hour = 60 * minute
  const day = 24 * hour
  if (diff < minute) {
    return '刚刚'
  }
  if (diff < hour) {
    return `${Math.floor(diff / minute)} 分钟前`
  }
  if (diff < day) {
    return `${Math.floor(diff / hour)} 小时前`
  }
  if (diff < 7 * day) {
    return `${Math.floor(diff / day)} 天前`
  }
  return formatDateTime(value)
}

/** 字节数转可读大小 */
export function formatSize (size) {
  const value = Number(size)
  if (size === null || size === undefined || Number.isNaN(value)) {
    return ''
  }
  if (value < 1024) {
    return `${value} B`
  }
  const kb = value / 1024
  if (kb < 1024) {
    return `${kb.toFixed(2)} KB`
  }
  const mb = kb / 1024
  if (mb < 1024) {
    return `${mb.toFixed(2)} MB`
  }
  return `${(mb / 1024).toFixed(2)} GB`
}

/** 取扩展名 */
export function fileExt (name) {
  if (!name) {
    return ''
  }
  return String(name).split('.').pop().toLowerCase()
}

/** 文件预览类型：image / video / audio / other */
export function fileType (name) {
  const ext = fileExt(name)
  if (IMAGE_EXT.includes(ext)) {
    return 'image'
  }
  if (VIDEO_EXT.includes(ext)) {
    return 'video'
  }
  if (AUDIO_EXT.includes(ext)) {
    return 'audio'
  }
  return 'other'
}

/** 根据文件名返回图标与配色 */
export function fileMeta (name) {
  const ext = fileExt(name)
  if (IMAGE_EXT.includes(ext)) {
    return { icon: 'mdi-file-image-outline', color: '#8E44AD', bg: 'rgba(142, 68, 173, 0.1)' }
  }
  if (VIDEO_EXT.includes(ext)) {
    return { icon: 'mdi-file-video-outline', color: '#D81B60', bg: 'rgba(216, 27, 96, 0.1)' }
  }
  if (AUDIO_EXT.includes(ext)) {
    return { icon: 'mdi-file-music-outline', color: '#00897B', bg: 'rgba(0, 137, 123, 0.1)' }
  }
  if (['zip', 'rar', '7z', 'tar', 'gz', 'bz2', 'xz'].includes(ext)) {
    return { icon: 'mdi-folder-zip-outline', color: '#EF6C00', bg: 'rgba(239, 108, 0, 0.1)' }
  }
  if (ext === 'pdf') {
    return { icon: 'mdi-file-pdf-box', color: '#E53935', bg: 'rgba(229, 57, 53, 0.1)' }
  }
  if (['doc', 'docx', 'rtf'].includes(ext)) {
    return { icon: 'mdi-file-word-box', color: '#1E88E5', bg: 'rgba(30, 136, 229, 0.1)' }
  }
  if (['xls', 'xlsx', 'csv'].includes(ext)) {
    return { icon: 'mdi-file-excel-box', color: '#43A047', bg: 'rgba(67, 160, 71, 0.1)' }
  }
  if (['ppt', 'pptx'].includes(ext)) {
    return { icon: 'mdi-file-powerpoint-box', color: '#F4511E', bg: 'rgba(244, 81, 30, 0.1)' }
  }
  if (['txt', 'md', 'log', 'json', 'xml', 'yml', 'yaml'].includes(ext)) {
    return { icon: 'mdi-file-document-outline', color: '#546E7A', bg: 'rgba(84, 110, 122, 0.1)' }
  }
  if (['apk', 'exe', 'msi', 'dmg', 'iso'].includes(ext)) {
    return { icon: 'mdi-application-cog-outline', color: '#6D4C41', bg: 'rgba(109, 76, 65, 0.1)' }
  }
  return { icon: 'mdi-file-outline', color: '#546E7A', bg: 'rgba(84, 110, 122, 0.08)' }
}

/** 文件卡片图标的内联样式 */
export function fileIconStyle (name) {
  const meta = fileMeta(name)
  return { background: meta.bg, color: meta.color }
}

/** 长文件名中间省略 */
export function middleEllipsis (name, max = 40, head = 15, tail = 10) {
  const value = String(name || '')
  if (value.length < max) {
    return value
  }
  return `${value.slice(0, head)}...${value.slice(-tail)}`
}

/** 十六进制颜色转 rgba，用于标签等半透明配色 */
export function hexToRgba (hex, alpha) {
  const value = String(hex || '#1976D2').replace('#', '')
  const full = value.length === 3 ? value.split('').map((c) => c + c).join('') : value
  const num = parseInt(full, 16)
  if (Number.isNaN(num)) {
    return `rgba(25, 118, 210, ${alpha})`
  }
  const r = (num >> 16) & 255
  const g = (num >> 8) & 255
  const b = num & 255
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

/** 标签 chip 的内联样式：浅色背景 + 同色文字 */
export function tagChipStyle (tag, alpha = 0.12) {
  const color = (tag && tag.color) || '#1976D2'
  return { background: hexToRgba(color, alpha), color }
}

/** 文本摘要（用于删除/分享确认框），会去掉 Markdown 标记，只保留可读文字 */
export function excerpt (text, length = 40) {  const value = String(text || '')
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1') // 图片 → alt
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1') // 链接 → 文本
    .replace(/<[^>]+>/g, '') // HTML 标签
    .replace(/[#>*_`~]/g, '')
    .replace(/\s+/g, ' ')
    .trim()
  return value.length > length ? `${value.slice(0, length)}…` : (value || '无标题内容')
}

/**
 * 后端部分提示是英文（如 not find!），转换为更友好的中文提示
 * @param {string} message 后端返回的 message
 * @param {string} fallback 兜底中文提示
 */
export function friendlyError (message, fallback) {
  const value = String(message || '').trim()
  if (!value || !/[\u4e00-\u9fa5]/.test(value)) {
    return fallback
  }
  return value
}
