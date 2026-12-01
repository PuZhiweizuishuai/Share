<template>
  <div class="html-view">
    <Editor
      v-if="ready"
      v-model="html"
      class="html-view__editor"
      :default-config="editorConfig"
      mode="default"
      @onCreated="onCreated"
    />
  </div>
</template>

<script>
import { Editor } from '@wangeditor/editor-for-vue'
import { sanitizeHtml } from '@/utils/sanitize'

export default {
  name: 'ShowHtml',
  components: { Editor },
  props: {
    text: {
      type: String,
      default: ''
    }
  },
  data () {
    return {
      editor: null,
      html: sanitizeHtml(this.text),
      ready: false,
      editorConfig: {
        readOnly: true,
        placeholder: '',
        autoFocus: false
      }
    }
  },
  watch: {
    text (value) {
      this.html = sanitizeHtml(value)
    }
  },
  mounted () {
    // 延迟到下一帧再挂载，避免只读编辑器初始化时拿到空内容导致高度抖动
    this.ready = true
  },
  beforeUnmount () {
    this.destroyEditor()
  },
  unmounted () {
    this.destroyEditor()
  },
  methods: {
    onCreated (editor) {
      this.editor = Object.seal(editor)
    },
    destroyEditor () {
      if (this.editor) {
        this.editor.destroy()
        this.editor = null
      }
    }
  }
}
</script>

<style src="@wangeditor/editor/dist/css/style.css"></style>

<style scoped>
.html-view :deep(.w-e-text-container) {
  min-height: 0;
  border: none !important;
  background: transparent;
}

.html-view :deep(.w-e-text-container [data-slate-editor]) {
  padding: 0 !important;
  min-height: 0 !important;
}

.html-view :deep(.w-e-scroll) {
  overflow: hidden;
}
</style>
