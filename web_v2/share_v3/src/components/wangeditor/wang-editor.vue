<template>
  <div class="wang-editor">
    <v-skeleton-loader v-if="!showEdit" type="image, article" />

    <template v-else>
      <Toolbar
        class="wang-editor__toolbar"
        :editor="editor"
        :default-config="toolbarConfig"
        mode="default"
      />
      <Editor
        v-model="html"
        class="wang-editor__body"
        :style="{ height: `${height}px`, overflowY: 'hidden' }"
        :default-config="editorConfig"
        mode="default"
        @onCreated="onCreated"
        @onChange="onChange"
        @onBlur="onBlur"
      />
    </template>
  </div>
</template>

<script>
import { Editor, Toolbar } from '@wangeditor/editor-for-vue'

export default {
  name: 'WangEditor',
  components: { Editor, Toolbar },
  props: {
    height: {
      type: Number,
      default: 420
    }
  },
  data () {
    return {
      editor: null,
      html: '',
      filemax: 100 * 1024 * 1024,
      showEdit: false,
      toolbarConfig: {
        excludeKeys: ['fullScreen']
      },
      editorConfig: {
        placeholder: '请输入内容...',
        MENU_CONF: {
          uploadImage: {
            fieldName: 'files',
            server: '/api/upload?type=1',
            maxFileSize: 1024 * 1024 * 1024,
            maxNumberOfFiles: 9,
            headers: {
              'X-XSRF-TOKEN': this.$cookies.get('XSRF-TOKEN')
            },
            withCredentials: true,
            onError (file, err, res) {
              console.error(`${file.name} 上传出错`, err, res)
            }
          },
          uploadVideo: {
            fieldName: 'files',
            server: '/api/upload?type=1',
            maxFileSize: 1024 * 1024 * 1024,
            maxNumberOfFiles: 9,
            headers: {
              'X-XSRF-TOKEN': this.$cookies.get('XSRF-TOKEN')
            },
            withCredentials: true,
            onError (file, err, res) {
              console.error(`${file.name} 上传出错`, err, res)
            }
          }
        }
      }
    }
  },
  created () {
    this.httpGet('/upload/disk', (json) => {
      if (json && json.status === 200 && json.data) {
        this.filemax = (json.data.uploadFileMax || 100) * 1024 * 1024
      }
      this.showEdit = true
    })
  },
  beforeUnmount () {
    this.destroyEditor()
  },
  methods: {
    onCreated (editor) {
      // 必须使用 Object.seal，否则 wangEditor 内部会报错
      this.editor = Object.seal(editor)
    },
    onChange () {
      this.$emit('edit-value', this.getHtml())
    },
    onBlur () {
      this.$emit('edit-value', this.getHtml())
    },
    getHtml () {
      return this.editor ? this.editor.getHtml() : ''
    },
    /** 供父组件调用：清空内容 */
    clean () {
      if (this.editor) {
        this.editor.clear()
        this.$emit('edit-value', '')
      }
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
.wang-editor {
  overflow: hidden;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 12px;
  background: rgb(var(--v-theme-surface));
}

.wang-editor__toolbar {
  border-bottom: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  background: rgb(var(--v-theme-surface));
}

.wang-editor__body {
  background: rgb(var(--v-theme-surface));
}

.wang-editor :deep(.w-e-text-container) {
  background: rgb(var(--v-theme-surface));
}
</style>
