<template>
  <v-menu location="bottom end">
    <template #activator="{ props }">
      <v-btn
        v-bind="props"
        icon="mdi-dots-vertical"
        variant="text"
        size="small"
        density="comfortable"
        aria-label="更多操作"
        @click.stop
      ></v-btn>
    </template>

    <v-list density="compact" min-width="168">
      <v-list-item
        :href="inlineUrl"
        target="_blank"
        rel="noopener noreferrer"
        prepend-icon="mdi-eye-outline"
        title="预览"
        @click="closeMenu"
      ></v-list-item>
      <v-list-item
        :href="attachmentUrl"
        target="_blank"
        rel="noopener noreferrer"
        prepend-icon="mdi-download-outline"
        title="下载"
        @click="closeMenu"
      ></v-list-item>

      <v-list-item
        v-if="showShareBtn && !item.publicUser"
        prepend-icon="mdi-share-variant-outline"
        title="分享"
        base-color="purple"
        @click="emitAndClose('share')"
      ></v-list-item>
      <v-list-item
        v-if="item.publicUser"
        prepend-icon="mdi-share-variant-outline"
        title="共享状态"
        base-color="purple"
        @click="emitAndClose('status')"
      ></v-list-item>

      <v-list-item
        prepend-icon="mdi-pencil-outline"
        title="重命名"
        @click="emitAndClose('rename')"
      ></v-list-item>
      <v-list-item
        prepend-icon="mdi-folder-move-outline"
        title="移动到"
        @click="emitAndClose('move')"
      ></v-list-item>
      <v-list-item
        v-if="canManageTags"
        prepend-icon="mdi-tag-multiple-outline"
        title="设置标签"
        @click="emitAndClose('tags')"
      ></v-list-item>

      <v-divider class="my-1"></v-divider>
      <v-list-item
        prepend-icon="mdi-delete-outline"
        title="删除"
        base-color="error"
        @click="emitAndClose('delete')"
      ></v-list-item>
    </v-list>
  </v-menu>
</template>

<script>
export default {
  name: 'FileActionsMenu',
  props: {
    item: {
      type: Object,
      required: true
    },
    showShareBtn: {
      type: Boolean,
      default: false
    },
    canManageTags: {
      type: Boolean,
      default: false
    }
  },
  emits: ['share', 'status', 'rename', 'move', 'tags', 'delete'],
  computed: {
    inlineUrl () {
      return `${this.item.path}?filename=${encodeURIComponent(this.item.uploadFilename || '')}&type=inline`
    },
    attachmentUrl () {
      return `${this.item.path}?filename=${encodeURIComponent(this.item.uploadFilename || '')}&type=attachment`
    }
  },
  methods: {
    closeMenu () {
      // v-menu 在点击列表项后自动关闭
    },
    emitAndClose (event) {
      this.$emit(event, this.item)
    }
  }
}
</script>