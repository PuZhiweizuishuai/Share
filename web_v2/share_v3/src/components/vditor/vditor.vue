<template>
  <div class="vditor-wrapper">
    <div :id="idName" ref="editorHost" />

    <!-- 磁盘限额加载失败时的兜底提示，避免编辑器一直空白 -->
    <v-alert v-if="loadError" type="error" variant="tonal" density="compact" class="mt-2">
      {{ loadError }}
    </v-alert>
  </div>
</template>

<script>
import Vditor from 'vditor'
import 'vditor/dist/index.css'
import { openLinksInNewTab } from '@/utils/dom'

const DEFAULT_FILE_MAX = 100

const emojis = {
  0: '😀',
  1: '😁',
  2: '😂',
  3: '😃',
  4: '😄',
  5: '😅',
  6: '😆',
  7: '😉',
  8: '😊',
  9: '😋',
  10: '😎',
  11: '😍',
  12: '😘',
  13: '😗',
  14: '😙',
  15: '😚',
  16: '☺',
  17: '😇',
  18: '😐',
  19: '😑',
  20: '😶',
  21: '😏',
  22: '😣',
  23: '😥',
  24: '😮',
  25: '😯',
  26: '😪',
  27: '😫',
  28: '😴',
  29: '😌',
  30: '😛',
  31: '😜',
  32: '😝',
  33: '😒',
  34: '😓',
  35: '😔',
  36: '😕',
  37: '😲',
  38: '😷',
  39: '😖',
  40: '😞',
  41: '😟',
  42: '😤',
  43: '😢',
  44: '😭',
  45: '😦',
  46: '😧',
  47: '😨',
  48: '😬',
  49: '😰',
  50: '😱',
  51: '😳',
  52: '😵',
  53: '😡',
  54: '😠',
  doge: '/emoji/doge.png',
  huaji: '/emoji/huaji.gif',
  trollface: '/emoji/trollface.png',
  '+1': '👍',
  '-1': '👎',
  heart: '❤'
}

export default {
  name: 'VditorEditor',
  props: {
    idname: {
      type: String,
      default: 'Vditor'
    },
    placeholder: {
      type: String,
      default: '请自觉遵守互联网相关的政策法规，严禁发布色情、暴力、反动的言论。'
    },
    uploadurl: {
      type: String,
      default: '/api/upload'
    },
    markdown: {
      type: String,
      default: ''
    },
    cache: {
      type: Boolean,
      default: false
    },
    cacheid: {
      type: String,
      default: 'Vditor'
    },
    height: {
      type: Number,
      default: 450
    },
    hide: {
      type: Boolean,
      default: false
    }
  },
  data () {
    return {
      editor: null,
      loadError: '',
      fileMax: DEFAULT_FILE_MAX,
      inputTimer: null
    }
  },
  computed: {
    idName () {
      return this.idname
    }
  },
  mounted () {
    this.initEditor()
  },
  beforeUnmount () {
    this.destroyEditor()
  },
  methods: {
    initEditor () {
      this.httpGet('/upload/disk', (json) => {
        if (json && json.status === 200 && json.data) {
          this.fileMax = json.data.uploadFileMax || DEFAULT_FILE_MAX
        } else if (json && json.status === -1) {
          // 网络异常时仍然允许编辑，只是上传大小使用默认值
          this.loadError = json.message
        }
        this.createEditor()
      })
    },

    createEditor () {
      const host = this.$refs.editorHost
      if (!host) {
        return
      }

      this.editor = new Vditor(host, {
        cdn: '/vditor',
        theme: {
          path: '/vditor/dist/css/content-theme'
        },
        height: this.height,
        minHeight: this.height,
        icon: 'material',
        toolbarConfig: {
          pin: false,
          hide: this.hide
        },
        hint: {
          emojiPath: '/emoji',
          emoji: emojis
        },
        cache: {
          enable: this.cache,
          id: this.cacheid
        },
        placeholder: this.placeholder,
        preview: {
          delay: 300,
          // 编辑器预览区里的链接同样在新窗口打开
          parse: (element) => openLinksInNewTab(element)
        },
        upload: {
          max: this.fileMax * 1024 * 1024,
          withCredentials: true,
          fieldName: 'files',
          headers: {
            'X-XSRF-TOKEN': this.$cookies.get('XSRF-TOKEN')
          },
          url: this.uploadurl,
          linkToImgUrl: this.uploadurl,
          filename (name) {
            return name
              .replace(/[^(a-zA-Z0-9\u4e00-\u9fa5.)]/g, '')
              .replace(/[?\\/:|<>*[\]()$%{}@~]/g, '')
              .replace(/\s/g, '')
          }
        },
        after: () => {
          this.editor.setValue(this.markdown || '')
          this.$emit('vditor-input', this.markdown || '')
        },
        input: () => {
          this.emitInput()
        },
        blur: () => {
          this.emitInput(true)
        }
      })
    },

    /** 输入防抖：保证父组件拿到的是最新内容，而不用等到失焦 */
    emitInput (immediate = false) {
      if (!this.editor) {
        return
      }
      window.clearTimeout(this.inputTimer)
      const emit = () => {
        if (this.editor) {
          this.$emit('vditor-input', this.editor.getValue())
        }
      }
      if (immediate) {
        emit()
      } else {
        this.inputTimer = window.setTimeout(emit, 300)
      }
    },

    destroyEditor () {
      window.clearTimeout(this.inputTimer)
      if (this.editor) {
        this.editor.destroy()
        this.editor = null
      }
    },

    /** 供父组件调用：清空内容 */
    clean () {
      if (this.editor) {
        this.editor.setValue('')
        this.$emit('vditor-input', '')
      }
    },

    /** 供父组件调用：取当前内容 */
    getValue () {
      return this.editor ? this.editor.getValue() : ''
    }
  }
}
</script>

<style scoped>
.vditor-wrapper {
  width: 100%;
}
</style>
