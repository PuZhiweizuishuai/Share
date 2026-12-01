/**
 * utils/dom.js
 *
 * 轻量 DOM 工具。
 */

/**
 * 让容器内所有链接在新标签页打开。
 * - 跳过页内锚点（#xxx），避免破坏 Vditor 目录跳转
 * - 补齐 rel="noopener noreferrer"，防止新页面通过 window.opener 反向控制当前页
 *
 * @param {HTMLElement|null} root 容器
 * @param {string[]} [extraHrefs] 需要额外处理的地址前缀
 */
export function openLinksInNewTab (root, extraHrefs = []) {
  if (!root || typeof root.querySelectorAll !== 'function') {
    return
  }

  root.querySelectorAll('a[href]').forEach((link) => {
    const href = link.getAttribute('href') || ''
    if (!href || href.startsWith('#')) {
      return
    }

    link.setAttribute('target', '_blank')
    link.setAttribute('rel', 'noopener noreferrer')

    // 允许调用方追加自定义属性处理（例如需要带鉴权参数的文件链接）
    extraHrefs.forEach((prefix) => {
      if (href.startsWith(prefix)) {
        link.setAttribute('data-requires-key', 'true')
      }
    })
  })
}

/** 滚动到页面顶部（优先使用更平滑的方式，且不影响锚点） */
export function scrollToTop (smooth = true) {
  try {
    window.scrollTo({
      top: 0,
      behavior: smooth ? 'smooth' : 'auto',
    })
  } catch (e) {
    window.scrollTo(0, 0)
  }
}
