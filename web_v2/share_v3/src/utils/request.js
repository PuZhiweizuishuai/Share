/**
 * utils/request.js
 *
 * 统一的请求封装：
 * - 统一 baseURL、超时、Cookie / CSRF 头、JSON 解析
 * - 所有回调「必定」被调用一次（失败时返回 status: -1），页面不会因为异常一直停在加载态
 * - 同时提供 Promise 接口，方便新代码使用 async/await
 */

const BASE_URL = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/+$/, '')
const DEFAULT_TIMEOUT = Number(import.meta.env.VITE_API_TIMEOUT || 20000)

/** 读取 cookie，避免请求工具强依赖 vue-cookies */
function readCookie (name) {
  if (typeof document === 'undefined') {
    return ''
  }
  const match = document.cookie.match(new RegExp('(^|;\\s*)' + name + '=([^;]*)'))
  return match ? decodeURIComponent(match[2]) : ''
}

/** 拼接接口地址，支持绝对地址 */
export function resolveURL (path) {
  if (!path) {
    return BASE_URL
  }
  if (/^https?:\/\//i.test(path)) {
    return path
  }
  return `${BASE_URL}${path.startsWith('/') ? path : `/${path}`}`
}

function normalize (json, response) {
  if (json && typeof json === 'object' && !Array.isArray(json)) {
    if (typeof json.status !== 'number') {
      json.status = response.ok ? 200 : response.status
    }
    return json
  }
  return {
    status: response.ok ? 200 : response.status,
    message: response.ok ? '' : `请求失败（HTTP ${response.status}）`,
    data: json ?? null,
  }
}

/**
 * 发送请求
 * @param {string} path 接口路径，如 /share/list
 * @param {object} options { method, data, body, headers, timeout, signal, credentials }
 * @returns {Promise<object>} 后端返回的 JSON（异常时为 { status: -1, message }）
 */
export async function request (path, options = {}) {
  const {
    method = 'GET',
    data,
    body,
    headers = {},
    timeout = DEFAULT_TIMEOUT,
    signal,
    credentials = 'include',
  } = options

  const controller = new AbortController()
  let timedOut = false
  let timer = null
  // timeout <= 0 表示不限制超时（大文件上传等场景）
  if (timeout > 0) {
    timer = window.setTimeout(() => {
      timedOut = true
      controller.abort()
    }, timeout)
  }

  const abortFromOuter = () => controller.abort()
  if (signal) {
    if (signal.aborted) {
      controller.abort()
    } else {
      signal.addEventListener('abort', abortFromOuter, { once: true })
    }
  }

  const isFormData = typeof FormData !== 'undefined' && body instanceof FormData
  const requestHeaders = {
    Accept: 'application/json',
    'X-XSRF-TOKEN': readCookie('XSRF-TOKEN'),
    ...headers,
  }

  let payload
  if (isFormData) {
    payload = body
  } else if (body !== undefined) {
    payload = body
  } else if (data !== undefined) {
    requestHeaders['Content-Type'] = 'application/json; charset=UTF-8'
    payload = JSON.stringify(data)
  }

  try {
    const response = await fetch(resolveURL(path), {
      method,
      credentials,
      headers: requestHeaders,
      body: payload,
      signal: controller.signal,
    })

    const text = await response.text()
    let json = null
    if (text) {
      try {
        json = JSON.parse(text)
      } catch (e) {
        return {
          status: -1,
          message: response.ok ? '接口返回内容无法解析' : `请求失败（HTTP ${response.status}）`,
          data: null,
        }
      }
    }

    if (!json) {
      return {
        status: response.ok ? 200 : response.status,
        message: response.ok ? '' : `请求失败（HTTP ${response.status}）`,
        data: null,
      }
    }

    return normalize(json, response)
  } catch (error) {
    if (error.name === 'AbortError') {
      return {
        status: -1,
        aborted: !timedOut,
        message: timedOut ? '请求超时，请稍后重试' : '请求已取消',
        data: null,
      }
    }
    return {
      status: -1,
      message: '网络异常，请检查网络连接后重试',
      data: null,
    }
  } finally {
    if (timer) {
      window.clearTimeout(timer)
    }
    if (signal) {
      signal.removeEventListener('abort', abortFromOuter)
    }
  }
}

/** 回调风格包装：保证回调只执行一次 */
function withCallback (promise, callback) {
  if (typeof callback !== 'function') {
    return promise
  }
  promise.then((json) => {
    callback(json)
  }).catch(() => {
    callback({ status: -1, message: '请求失败，请稍后重试', data: null })
  })
  return promise
}

export const http = {
  request,
  get (path, callback, options) {
    return withCallback(request(path, { ...options, method: 'GET' }), callback)
  },
  post (path, data, callback, options) {
    return withCallback(request(path, { ...options, method: 'POST', data }), callback)
  },
  put (path, data, callback, options) {
    return withCallback(request(path, { ...options, method: 'PUT', data }), callback)
  },
  delete (path, data, callback, options) {
    return withCallback(request(path, { ...options, method: 'DELETE', data }), callback)
  },
  upload (path, form, callback, options) {
    return withCallback(request(path, { ...options, method: 'POST', body: form }), callback)
  },
}

/** 把请求能力挂到 app.config.globalProperties，兼容现有的 this.httpGet / this.httpPost 写法 */
export function installRequest (app) {
  app.config.globalProperties.SERVER_API_URL = BASE_URL
  app.config.globalProperties.$http = http
  app.config.globalProperties.httpGet = (url, callback, options) => http.get(url, callback, options)
  app.config.globalProperties.httpPost = (url, data, callback, options) => http.post(url, data, callback, options)
  app.config.globalProperties.httpDelete = (url, data, callback, options) => http.delete(url, data, callback, options)
  app.config.globalProperties.uploadFiles = (url, form, callback, options) => http.upload(url, form, callback, options)
}
