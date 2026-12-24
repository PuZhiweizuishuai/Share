<template>
  <div class="file-search-list">
    <template v-if="fileList.length > 0">
      <v-card
        v-for="item in fileList"
        :key="item.id"
        class="file-card"
        variant="flat"
        border
      >
        <div class="file-row">
          <v-avatar
            :style="fileIconStyle(item.uploadFilename)"
            size="46"
            rounded="lg"
            variant="flat"
            class="file-row__icon"
          >
            <v-icon :icon="fileMeta(item.uploadFilename).icon" size="24"></v-icon>
          </v-avatar>

          <div class="file-row__main">
            <div class="file-row__name" :title="item.uploadFilename">
              {{ middleEllipsis(item.uploadFilename, 48, 24, 16) }}
            </div>
            <div class="file-row__meta">
              <span class="file-row__meta-item">
                <v-icon size="14" icon="mdi-database-outline"></v-icon>
                {{ formatSize(item.size) }}
              </span>
              <span class="file-row__meta-item">
                <v-icon size="14" icon="mdi-clock-outline"></v-icon>
                {{ formatDateTime(item.createTime) }}
              </span>
              <v-chip
                v-if="item.publicUser"
                size="x-small"
                color="purple"
                variant="tonal"
                prepend-icon="mdi-share-variant-outline"
                class="file-row__chip"
                @click="showShareStatus(item)"
              >
                已共享
              </v-chip>
              <v-chip
                v-if="item.haveUserSeeKey"
                size="x-small"
                color="warning"
                variant="tonal"
                prepend-icon="mdi-lock-outline"
              >
                加密
              </v-chip>
              <span v-if="item.folderName" class="file-row__meta-item">
                <v-icon size="14" icon="mdi-folder-outline"></v-icon>
                {{ item.folderName }}
              </span>
              <span
                v-for="tag in (item.tags || []).slice(0, 3)"
                :key="tag.id"
                class="file-row__tag"
                :style="tagChipStyle(tag)"
              >{{ tag.name }}</span>
              <span v-if="(item.tags || []).length > 3" class="file-row__tag file-row__tag--more">
                +{{ item.tags.length - 3 }}
              </span>
            </div>
          </div>

          <div class="file-row__actions">
            <v-tooltip text="预览">
              <template #activator="{ props }">
                <v-btn
                  v-bind="props"
                  icon="mdi-eye-outline"
                  variant="text"
                  size="small"
                  color="primary"
                  aria-label="预览"
                  :href="`${item.path}?filename=${encodeURIComponent(item.uploadFilename)}&type=inline`"
                  target="_blank"
                  rel="noopener noreferrer"
                ></v-btn>
              </template>
            </v-tooltip>

            <v-tooltip text="下载">
              <template #activator="{ props }">
                <v-btn
                  v-bind="props"
                  icon="mdi-download-outline"
                  variant="text"
                  size="small"
                  color="success"
                  aria-label="下载"
                  :href="`${item.path}?filename=${encodeURIComponent(item.uploadFilename)}&type=attachment`"
                  target="_blank"
                  rel="noopener noreferrer"
                ></v-btn>
              </template>
            </v-tooltip>

            <template v-if="showShareBtn">
              <v-tooltip
                v-if="item.publicUser == false || item.publicUser == null"
                text="分享"
              >
                <template #activator="{ props }">
                  <v-btn
                    v-bind="props"
                    icon="mdi-share-variant-outline"
                    variant="text"
                    size="small"
                    color="purple"
                    aria-label="分享"
                    @click="openShareDialog(item)"
                  ></v-btn>
                </template>
              </v-tooltip>

              <v-tooltip text="删除">
                <template #activator="{ props }">
                  <v-btn
                    v-bind="props"
                    icon="mdi-delete-outline"
                    variant="text"
                    size="small"
                    color="error"
                    aria-label="删除"
                    @click="openDeleteDialog(item)"
                  ></v-btn>
                </template>
              </v-tooltip>
            </template>
          </div>
        </div>
      </v-card>
    </template>

    <EmptyState
      v-else
      icon="mdi-file-search-outline"
      title="没有找到匹配的文件"
      subtitle="换个关键词试试，或切换到文本分享看看。"
    ></EmptyState>

    <!-- 删除确认 -->
    <ConfirmDialog
      v-model="showDelete"
      title="删除文件"
      subtitle="删除后将无法恢复，请谨慎操作"
      icon="mdi-delete-alert-outline"
      confirm-text="确认删除"
      :loading="deleting"
      @confirm="deleteFile"
    >
      <v-sheet class="target-box" color="surface-light">
        <v-avatar :style="fileIconStyle(deleteTarget.uploadFilename)" size="34" rounded="lg">
          <v-icon size="18" :icon="fileMeta(deleteTarget.uploadFilename).icon"></v-icon>
        </v-avatar>
        <span class="target-box__text">{{ deleteTarget.uploadFilename }}</span>
      </v-sheet>
    </ConfirmDialog>

    <!-- 分享设置 -->
    <AppDialog
      v-model="showShareDialog"
      title="分享这份文件"
      subtitle="分享后任何拿到链接的人都可以下载"
      icon="mdi-share-variant-outline"
      max-width="480"
    >
      <v-sheet class="target-box mb-4" color="surface-light">
        <v-avatar :style="fileIconStyle(shareItem.uploadFilename)" size="34" rounded="lg">
          <v-icon size="18" :icon="fileMeta(shareItem.uploadFilename).icon"></v-icon>
        </v-avatar>
        <span class="target-box__text">{{ shareItem.uploadFilename }}</span>
      </v-sheet>

      <v-switch v-model="shareItem.haveUserSeeKey" label="启用访问密码" color="primary"></v-switch>

      <v-text-field
        v-show="shareItem.haveUserSeeKey"
        v-model="shareItem.userSeeKey"
        class="mt-2"
        label="访问密码"
        prepend-inner-icon="mdi-key-variant"
        clearable
      ></v-text-field>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showShareDialog = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="sharing" @click="submitShare">立即分享</v-btn>
      </template>
    </AppDialog>

    <!-- 分享结果 -->
    <AppDialog
      v-model="showSuccessDialog"
      title="分享成功"
      subtitle="复制下面的内容，发送给需要的人"
      icon="mdi-check-circle-outline"
      tone="success"
      max-width="480"
    >
      <div class="share-link">{{ successShareInfo }}</div>
      <v-btn class="mt-3" block variant="tonal" color="primary" prepend-icon="mdi-content-copy" @click="copy">
        复制链接与密码
      </v-btn>
    </AppDialog>

    <!-- 共享状态 -->
    <AppDialog
      v-model="showStatusDialog"
      title="共享状态"
      subtitle="任何拿到链接的人都可以下载这个文件"
      icon="mdi-share-variant-outline"
      tone="purple"
      max-width="960"
    >
      <div class="share-link">{{ successShareInfo }}</div>

      <div class="d-flex justify-center mt-3">
        <v-btn variant="tonal" color="primary" size="small" prepend-icon="mdi-content-copy" @click="copy">
          复制链接
        </v-btn>
      </div>

      <v-divider class="my-4"></v-divider>

      <ViewLogTable v-if="showStatusDialog" :target="statusItem.id" :types="1"></ViewLogTable>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showStatusDialog = false">关闭</v-btn>
        <v-btn
          v-if="showShareBtn"
          color="error"
          variant="flat"
          :loading="cancelling"
          @click="cancelShare"
        >
          取消分享
        </v-btn>
      </template>
    </AppDialog>

    <v-snackbar v-model="snackbar" :color="color">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import ViewLogTable from '@/components/view-log-list.vue'
import EmptyState from '@/components/ui/empty-state.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import ConfirmDialog from '@/components/ui/confirm-dialog.vue'
import {
  formatDateTime,
  formatSize,
  fileMeta,
  fileIconStyle,
  middleEllipsis
} from '@/utils/format'
import { copyText } from '@/utils/clipboard'

export default {
  name: 'FileSearchList',
  components: { ViewLogTable, EmptyState, AppDialog, ConfirmDialog },
  props: {
    fileList: {
      type: Array,
      default: () => []
    }
  },
  data () {
    return {
      showShareBtn: false,
      showDelete: false,
      deleteTarget: {},
      deleting: false,
      showShareDialog: false,
      shareItem: {},
      sharing: false,
      showSuccessDialog: false,
      successShareInfo: '',
      showStatusDialog: false,
      statusItem: {},
      cancelling: false,
      snackbar: false,
      message: '',
      color: 'success'
    }
  },
  created () {
    this.checkLogin()
  },
  methods: {
    formatDateTime,
    formatSize,
    fileMeta,
    fileIconStyle,
    middleEllipsis,

    toast (message, color = 'success') {
      this.message = message
      this.color = color
      this.snackbar = true
    },

    tagChipStyle (tag) {
      const value = String(tag.color || '#1976D2').replace('#', '')
      const full = value.length === 3 ? value.split('').map((c) => c + c).join('') : value
      const num = parseInt(full, 16)
      const color = Number.isNaN(num) ? '#1976D2' : (tag.color || '#1976D2')
      const r = (num >> 16) & 255
      const g = (num >> 8) & 255
      const b = num & 255
      return { background: Number.isNaN(num) ? 'rgba(25,118,210,0.12)' : `rgba(${r}, ${g}, ${b}, 0.12)`, color }
    },

    async copy () {
      const ok = await copyText(this.successShareInfo)
      this.toast(ok ? '已复制到剪贴板' : '复制失败，请手动选择内容复制', ok ? 'success' : 'error')
    },

    checkLogin () {
      this.httpGet('/login/check', (json) => {
        this.showShareBtn = json.status === 200
      })
    },

    // ===== 删除 =====
    openDeleteDialog (item) {
      this.deleteTarget = { ...item }
      this.showDelete = true
    },

    deleteFile () {
      this.deleting = true
      this.httpDelete('/file/delete', { ...this.deleteTarget, size: 0, createTime: 0 }, (json) => {
        this.deleting = false
        this.showDelete = false

        if (json.status === 200) {
          this.toast('删除成功')
          this.$emit('refresh')
        } else {
          this.toast(json.message || '删除失败', 'error')
        }
      })
    },

    // ===== 分享 =====
    openShareDialog (item) {
      this.shareItem = {
        ...item,
        haveUserSeeKey: Boolean(item.haveUserSeeKey),
        userSeeKey: item.userSeeKey || ''
      }
      this.showShareDialog = true
    },

    buildShareInfo (url, password) {
      let info = `链接：${location.origin}/#/share/file/${url}`
      if (password) {
        info += `\n密码：${password}`
      }
      return info
    },

    submitShare () {
      if (this.shareItem.haveUserSeeKey && !this.shareItem.userSeeKey) {
        this.toast('请填写访问密码，或关闭密码保护', 'warning')
        return
      }

      this.sharing = true
      this.httpPost('/public/file', {
        ...this.shareItem,
        size: 0,
        createTime: 0
      }, (json) => {
        this.sharing = false

        if (json.data) {
          this.successShareInfo = this.buildShareInfo(
            json.data.url,
            this.shareItem.haveUserSeeKey ? this.shareItem.userSeeKey : ''
          )
          this.showShareDialog = false
          this.showSuccessDialog = true
          this.$emit('refresh')
        } else {
          this.toast(json.message || '分享失败', 'error')
        }
      })
    },

    showShareStatus (item) {
      this.statusItem = item
      this.successShareInfo = this.buildShareInfo(
        item.url,
        item.haveUserSeeKey ? item.userSeeKey : ''
      )
      this.showStatusDialog = true
    },

    cancelShare () {
      this.cancelling = true
      this.httpPost('/public/file/cancel', {
        ...this.statusItem,
        size: 0,
        createTime: 0
      }, (json) => {
        this.cancelling = false
        this.showStatusDialog = false

        if (json.data) {
          this.toast('已取消分享')
          this.$emit('refresh')
        } else {
          this.toast('取消失败，请稍后重试', 'error')
        }
      })
    }
  }
}
</script>

<style scoped>
.file-card {
  margin-bottom: 10px;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.file-card:hover {
  border-color: rgba(var(--v-theme-primary), 0.35);
  box-shadow: var(--app-hover-shadow);
}

.file-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 16px;
}

.file-row__icon {
  flex-shrink: 0;
}

.file-row__main {
  flex: 1;
  min-width: 0;
}

.file-row__name {
  font-size: 15px;
  font-weight: 600;
  color: rgba(var(--v-theme-on-surface), 0.87);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-row__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 6px;
}

.file-row__meta-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  white-space: nowrap;
}

.file-row__chip {
  cursor: pointer;
}

.file-row__tag {
  display: inline-flex;
  align-items: center;
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  line-height: 18px;
  max-width: 110px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-row__tag--more {
  background: rgba(var(--v-theme-on-surface), 0.08);
  color: rgba(var(--v-theme-on-surface), 0.6);
}

.file-row__actions {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
}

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
}

.share-link {
  padding: 14px;
  border-radius: 12px;
  border: 1px dashed rgba(var(--v-theme-primary), 0.35);
  background: rgba(var(--v-theme-primary), 0.04);
  font-size: 13px;
  line-height: 1.9;
  color: rgba(var(--v-theme-on-surface), 0.75);
  white-space: pre-line;
  word-break: break-all;
}

@media (max-width: 600px) {
  .file-row {
    flex-wrap: wrap;
    padding: 12px;
    gap: 10px;
  }

  .file-row__actions {
    width: 100%;
    justify-content: flex-end;
    border-top: 1px solid rgba(var(--v-border-color), 0.6);
    padding-top: 8px;
  }
}
</style>
