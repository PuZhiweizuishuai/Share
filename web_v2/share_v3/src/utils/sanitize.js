/**
 * utils/sanitize.js
 *
 * 富文本展示前的轻量清洗：
 * - 移除 script / style / object / embed 等可执行或影响全局样式的标签
 * - 移除 on* 事件属性与 javascript: 协议链接，降低存储型 XSS 风险
 * - 外链统一补 target="_blank" + rel="noopener noreferrer"
 *
 * 说明：这里做的是展示侧的兜底处理，服务端仍应对用户输入做校验。
 */
const FORBIDDEN_TAGS = ['script', 'style', 'object', 'embed', 'link', 'meta', 'base']

export function sanitizeHtml (html) {
  const source = String(html || '')
  if (!source || typeof DOMParser === 'undefined') {
    return source
  }

  const doc = new DOMParser().parseFromString(`<div id="sanitize-root">${source}</div>`, 'text/html')
  const root = doc.getElementById('sanitize-root')
  if (!root) {
    return source
  }

  root.querySelectorAll(FORBIDDEN_TAGS.join(',')).forEach((el) => el.remove())

  root.querySelectorAll('*').forEach((el) => {
    Array.from(el.attributes).forEach((attr) => {
      const name = attr.name.toLowerCase()
      if (name.startsWith('on')) {
        el.removeAttribute(attr.name)
        return
      }
      if (['href', 'src', 'xlink:href'].includes(name) && /^\s*javascript:/i.test(attr.value)) {
        el.removeAttribute(attr.name)
      }
    })
  })

  root.querySelectorAll('a[href]').forEach((link) => {
    const href = link.getAttribute('href') || ''
    if (!href || href.startsWith('#')) {
      return
    }
    link.setAttribute('target', '_blank')
    link.setAttribute('rel', 'noopener noreferrer')
  })

  return root.innerHTML
}
