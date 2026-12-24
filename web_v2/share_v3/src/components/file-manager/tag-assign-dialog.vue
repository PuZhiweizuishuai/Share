<template>
  <AppDialog
    :model-value="modelValue"
    :title="title"
    :subtitle="subtitle"
    icon="mdi-tag-multiple-outline"
    max-width="520"
    @update:model-value="onModel"
  >
    <v-sheet v-if="targetLabel" class="target-box mb-3" color="surface-light">
      <v-icon :icon="targetIcon" size="20" class="text-medium-emphasis"></v-icon>
      <span class="target-box__text">{{ targetLabel }}</span>
    </v-sheet>

    <div v-if="tags.length" class="tag-picker">
      <button
        v-for="tag in tags"
        :key="tag.id"
        type="button"
        class="tag-option"
        :class="{ 'tag-option--active': selected.includes(tag.id) }"
        :style="tagOptionStyle(tag)"
        @click="toggleTag(tag.id)"
      >
        <v-icon :icon="selected.includes(tag.id) ? 'mdi-check' : (tag.private ? 'mdi-lock-outline' : 'mdi-tag-outline')" size="15"></v-icon>
        <span>{{ tag.name }}</span>
      </button>
    </div>
    <div v-else class="text-caption text-medium-emphasis mb-3">
      还没有标签，在下方输入名称创建一个吧
    </div>

    <div class="tag-create">
      <v-switch
        v-if="allowPrivate"
        v-model="newPrivate"
        class="tag-private-switch"
        color="primary"
        density="compact"
        inset
        hide-details
        label="私有标签（仅自己可见，带有该标签的内容其他人不可读）"
      ></v-switch>
      <div class="tag-colors">
        <button
          v-for="color in palette"
          :key="color"
          type="button"
          class="color-dot"
          :class="{ 'color-dot--active': newColor === color }"
          :style="{ background: color }"
          :aria-label="`选择颜色 ${color}`"
          @click="newColor = color"
        ></button>
      </div>
      <div class="tag-create__row">
        <v-text-field
          v-model="newName"
          placeholder="新建标签名称"
          prepend-inner-icon="mdi-tag-plus-outline"
          density="compact"
          hide-details
          maxlength="50"
          @keyup.enter="createNewTag"
        ></v-text-field>
        <v-btn
          variant="tonal"
          color="primary"
          :loading="creating"
          :disabled="!newName.trim()"
          @click="createNewTag"
        >
          新建
        </v-btn>
      </div>
      <div v-if="error" class="text-caption text-error mt-1">{{ error }}</div>
    </div>

    <template #actions>
      <v-spacer></v-spacer>
      <v-btn variant="text" :disabled="loading" @click="close">取消</v-btn>
      <v-btn color="primary" variant="flat" :loading="loading" @click="confirm">
        {{ mode === 'replace' ? '保存标签' : '添加标签' }}
      </v-btn>
    </template>
  </AppDialog>
</template>

<script>
import AppDialog from '@/components/ui/app-dialog.vue'

const PALETTE = ['#1976D2', '#2E7D32', '#EF6C00', '#D32F2F', '#673AB7', '#00897B', '#D81B60', '#546E7A']

function hexToRgba (hex, alpha) {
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

export default {
  name: 'TagAssignDialog',
  components: { AppDialog },
  props: {
    modelValue: {
      type: Boolean,
      default: false
    },
    tags: {
      type: Array,
      default: () => []
    },
    initialTagIds: {
      type: Array,
      default: () => []
    },
    mode: {
      type: String,
      default: 'replace'
    },
    targetLabel: {
      type: String,
      default: ''
    },
    targetIcon: {
      type: String,
      default: 'mdi-file-outline'
    },
    allowPrivate: {
      type: Boolean,
      default: false
    },
    title: {
      type: String,
      default: '设置标签'
    },
    subtitle: {
      type: String,
      default: '点击标签进行选择，支持同时选择多个标签'
    },
    loading: {
      type: Boolean,
      default: false
    },
    createTag: {
      type: Function,
      required: true
    }
  },
  emits: ['update:modelValue', 'confirm'],
  data: () => ({
    palette: PALETTE,
    selected: [],
    newName: '',
    newColor: '#1976D2',
    newPrivate: false,
    creating: false,
    error: ''
  }),
  watch: {
    modelValue (val) {
      if (val) {
        this.selected = [...(this.initialTagIds || [])]
        this.newName = ''
        this.newColor = this.palette[0]
        this.newPrivate = false
        this.error = ''
      }
    }
  },
  methods: {
    onModel (val) {
      this.$emit('update:modelValue', val)
    },
    close () {
      this.$emit('update:modelValue', false)
    },
    toggleTag (id) {
      const idx = this.selected.indexOf(id)
      if (idx >= 0) {
        this.selected.splice(idx, 1)
      } else {
        this.selected.push(id)
      }
      this.error = ''
    },
    tagOptionStyle (tag) {
      const active = this.selected.includes(tag.id)
      if (active) {
        return { background: tag.color || '#1976D2', color: '#fff', borderColor: tag.color || '#1976D2' }
      }
      return {
        background: hexToRgba(tag.color, 0.1),
        color: tag.color || '#1976D2',
        borderColor: hexToRgba(tag.color, 0.35)
      }
    },
    async createNewTag () {
      const name = (this.newName || '').trim()
      if (!name) {
        return
      }
      if (this.creating) {
        return
      }
      this.creating = true
      this.error = ''
      try {
        const res = await this.createTag({
          name,
          color: this.newColor,
          private: Boolean(this.allowPrivate && this.newPrivate)
        })
        if (res && res.success && res.tag) {
          this.newName = ''
          if (!this.selected.includes(res.tag.id)) {
            this.selected.push(res.tag.id)
          }
        } else {
          this.error = (res && res.message) || '创建标签失败'
        }
      } catch (e) {
        this.error = '创建标签失败，请稍后重试'
      } finally {
        this.creating = false
      }
    },
    confirm () {
      if (this.mode === 'add' && this.selected.length === 0) {
        this.error = '请至少选择一个标签'
        return
      }
      this.error = ''
      this.$emit('confirm', [...this.selected])
    }
  }
}
</script>

<style scoped>
.target-box {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
}

.target-box__text {
  font-size: 13.5px;
  color: rgba(var(--v-theme-on-surface), 0.75);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.tag-picker {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
  max-height: 220px;
  overflow-y: auto;
}

.tag-option {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid transparent;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}

.tag-option:hover {
  transform: translateY(-1px);
}

.tag-option--active {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.14);
}

.tag-create {
  border-top: 1px dashed rgba(15, 23, 42, 0.12);
  padding-top: 12px;
}

.tag-private-switch {
  margin-bottom: 8px;
}

.tag-private-switch :deep(.v-label) {
  font-size: 12.5px;
  opacity: 0.8;
}

.tag-colors {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.color-dot {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  padding: 0;
  opacity: 0.85;
}

.color-dot--active {
  border-color: rgba(var(--v-theme-on-surface), 0.75);
  opacity: 1;
  transform: scale(1.08);
}

.tag-create__row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.tag-create__row .v-text-field {
  flex: 1;
}
</style>