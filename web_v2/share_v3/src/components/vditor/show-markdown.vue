<template>
  <div ref="wrapper" class="markdown-body"></div>
</template>

<script>
import Vditor from 'vditor'
import 'vditor/dist/index.css'
import { openLinksInNewTab } from '@/utils/dom'

/**
 * Markdown 只读渲染
 *
 * 说明：
 * 1. Vditor.preview 返回 Promise，渲染完成后统一给正文内的链接补上
 *    target="_blank" 与 rel="noopener noreferrer"，让外部链接在新窗口打开；
 *    页内锚点（#heading）保持当前窗口跳转，不破坏目录功能。
 * 2. 每次渲染都挂到一个全新的宿主节点上，避免 Vditor 内部给同一节点重复绑定
 *    事件监听导致的内存增长。
 * 3. 支持 markdown / speech / anchor 变化后重新渲染。
 */
export default {
  name: 'ShowMarkdown',
  props: {
    markdown: {
      type: String,
      default: ''
    },
    speech: {
      type: Boolean,
      default: true
    },
    anchor: {
      type: Number,
      default: 1
    }
  },
  data () {
    return {
      renderToken: 0
    }
  },
  watch: {
    markdown () {
      this.renderMarkdown()
    },
    speech () {
      this.renderMarkdown()
    },
    anchor () {
      this.renderMarkdown()
    }
  },
  mounted () {
    this.renderMarkdown()
  },
  beforeUnmount () {
    // 失活后不再操作 DOM
    this.renderToken++
    this.unmounted = true
  },
  methods: {
    async renderMarkdown () {
      const token = ++this.renderToken
      const wrapper = this.$refs.wrapper
      if (!wrapper) {
        return
      }

      const host = document.createElement('div')
      wrapper.replaceChildren(host)

      try {
        await Vditor.preview(host, this.markdown || '', {
          cdn: '/vditor',
          theme: {
            current: 'light',
            path: '/vditor/dist/css/content-theme'
          },
          speech: {
            enable: this.speech
          },
          emojiPath: '/emoji',
          anchor: this.anchor,
          icon: 'material',
          after: () => {
            if (token === this.renderToken) {
              openLinksInNewTab(host)
            }
          }
        })

        if (token === this.renderToken && !this.unmounted) {
          openLinksInNewTab(host)
        }
      } catch (error) {
        if (token !== this.renderToken) {
          return
        }
        // 渲染失败时降级为纯文本，避免页面空白
        const fallback = document.createElement('pre')
        fallback.className = 'text-body-2'
        fallback.style.whiteSpace = 'pre-wrap'
        fallback.textContent = this.markdown || '内容渲染失败'
        wrapper.replaceChildren(fallback)
      }
    }
  }
}
</script>
