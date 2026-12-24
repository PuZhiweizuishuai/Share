<template>
  <AppDialog
    :model-value="modelValue"
    :title="title"
    :subtitle="subtitle"
    icon="mdi-folder-move-outline"
    max-width="520"
    @update:model-value="onModel"
  >
    <v-sheet v-if="targetName" class="target-box mb-3" color="surface-light">
      <v-icon :icon="targetIcon" size="20" class="text-medium-emphasis"></v-icon>
      <span class="target-box__text">{{ targetName }}</span>
    </v-sheet>

    <v-text-field
      v-model="keyword"
      placeholder="搜索文件夹"
      prepend-inner-icon="mdi-magnify"
      density="compact"
      clearable
      hide-details
      class="mb-3"
    ></v-text-field>

    <div class="move-list">
      <v-list density="compact" nav>
        <v-list-item
          v-for="f in filtered"
          :key="f.id"
          :active="selected === f.id"
          :disabled="f.disabled"
          color="primary"
          rounded="lg"
          @click="select(f)"
        >
          <template #prepend>
            <v-icon :icon="f.id === 0 ? 'mdi-home-outline' : 'mdi-folder-outline'"></v-icon>
          </template>
          <template #title>
            <span class="move-item__name" :style="{ paddingLeft: `${f.depth * 16}px` }">
              {{ f.name }}
            </span>
          </template>
          <template #subtitle>
            <span
              v-if="keyword && f.id !== 0"
              class="move-item__path"
            >{{ f.path }}</span>
          </template>
          <template #append>
            <v-icon v-if="selected === f.id" icon="mdi-check-circle" color="primary" size="20"></v-icon>
          </template>
        </v-list-item>
      </v-list>
      <div v-if="filtered.length === 0" class="text-caption text-medium-emphasis text-center py-6">
        没有匹配的文件夹
      </div>
    </div>

    <template #actions>
      <v-spacer></v-spacer>
      <v-btn variant="text" :disabled="loading" @click="close">取消</v-btn>
      <v-btn color="primary" variant="flat" :loading="loading" @click="confirm">
        {{ confirmText }}
      </v-btn>
    </template>
  </AppDialog>
</template>

<script>
import AppDialog from '@/components/ui/app-dialog.vue'

export default {
  name: 'MoveDialog',
  components: { AppDialog },
  props: {
    modelValue: {
      type: Boolean,
      default: false
    },
    folders: {
      type: Array,
      default: () => []
    },
    disabledIds: {
      type: Array,
      default: () => []
    },
    initialFolderId: {
      type: Number,
      default: 0
    },
    targetName: {
      type: String,
      default: ''
    },
    targetIcon: {
      type: String,
      default: 'mdi-file-outline'
    },
    title: {
      type: String,
      default: '移动到'
    },
    subtitle: {
      type: String,
      default: '选择目标文件夹，点击确认完成移动'
    },
    confirmText: {
      type: String,
      default: '移动到此处'
    },
    loading: {
      type: Boolean,
      default: false
    }
  },
  emits: ['update:modelValue', 'confirm'],
  data: () => ({
    selected: 0,
    keyword: ''
  }),
  computed: {
    options () {
      const list = [{
        id: 0,
        parentId: 0,
        name: '根目录',
        depth: 0,
        path: '根目录',
        disabled: false
      }]
      const disabledSet = new Set(this.disabledIds || [])
      for (const f of this.folders) {
        list.push({
          id: f.id,
          parentId: f.parentId,
          name: f.name,
          depth: f.depth + 1,
          path: f.path,
          disabled: disabledSet.has(f.id)
        })
      }
      return list
    },
    filtered () {
      const kw = (this.keyword || '').trim().toLowerCase()
      if (!kw) {
        return this.options
      }
      return this.options.filter((f) => {
        if (f.id === 0) {
          return true
        }
        return String(f.name).toLowerCase().includes(kw) || String(f.path).toLowerCase().includes(kw)
      })
    }
  },
  watch: {
    modelValue (val) {
      if (val) {
        this.selected = this.initialFolderId || 0
        this.keyword = ''
      }
    }
  },
  methods: {
    onModel (val) {
      this.$emit('update:modelValue', val)
    },
    select (f) {
      if (f.disabled) {
        return
      }
      this.selected = f.id
    },
    close () {
      this.$emit('update:modelValue', false)
    },
    confirm () {
      this.$emit('confirm', this.selected)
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

.move-list {
  max-height: 330px;
  overflow-y: auto;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 12px;
  padding: 4px;
}

.move-item__name {
  display: inline-block;
  font-size: 14px;
}

.move-item__path {
  font-size: 12px;
  opacity: 0.75;
}
</style>