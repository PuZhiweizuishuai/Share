/**
 * utils/clipboard.js
 *
 * 复制文本：优先使用 Clipboard API（需要 HTTPS / localhost），
 * 不可用时降级到 execCommand，避免在 http 环境下直接抛错。
 */
export async function copyText (text) {
  const value = String(text ?? '')
  if (!value) {
    return false
  }

  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(value)
      return true
    }
  } catch (e) {
    // 继续尝试降级方案
  }

  try {
    const textarea = document.createElement('textarea')
    textarea.value = value
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.top = '-1000px'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(textarea)
    return ok
  } catch (e) {
    return false
  }
}
