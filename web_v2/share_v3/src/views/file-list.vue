<template>
  <div class="page-shell">
    <PageHeader
      title="文件分享列表"
      subtitle="上传、预览并管理你的文件，支持一键生成分享链接"
      icon="mdi-folder-multiple-outline"
      :chips="headerChips"
    >
      <template #actions>
        <v-btn
          variant="tonal"
          color="primary"
          prepend-icon="mdi-refresh"
          :loading="loading"
          @click="refresh"
        >
          刷新
        </v-btn>
      </template>
    </PageHeader>

    <!-- 首次加载骨架屏 -->
    <div v-if="loading && fileList.length === 0" class="mt-4">
      <v-skeleton-loader
        v-for="i in 5"
        :key="i"
        type="list-item-avatar-two-line"
        class="mb-2"
      ></v-skeleton-loader>
    </div>

    <template v-else>
      <div v-if="fileList.length > 0" class="mt-4">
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
                    :href="inlineUrl(item)"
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
                    :href="attachmentUrl(item)"
                    target="_blank"
                    rel="noopener noreferrer"
                  ></v-btn>
                </template>
              </v-tooltip>

              <v-tooltip v-if="showShareBtn" text="分享">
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

              <v-tooltip text="重命名">
                <template #activator="{ props }">
                  <v-btn
                    v-bind="props"
                    icon="mdi-pencil-outline"
                    variant="text"
                    size="small"
                    color="warning"
                    aria-label="重命名"
                    @click="openRenameDialog(item)"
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
            </div>
          </div>
        </v-card>

        <div v-if="pageCount > 1" class="d-flex justify-center mt-6">
          <v-pagination
            v-model="page"
            :length="pageCount"
            @update:model-value="pageChange"
          ></v-pagination>
        </div>
      </div>

      <EmptyState
        v-else
        class="mt-4"
        icon="mdi-folder-open-outline"
        title="还没有上传过文件"
        subtitle="在编辑器中粘贴或上传文件后，就能在这里统一预览、分享和管理。"
      ></EmptyState>
    </template>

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

    <!-- 重命名 -->
    <AppDialog
      v-model="showRename"
      title="重命名文件"
      subtitle="修改后立即生效，不影响文件内容"
      icon="mdi-pencil-outline"
      max-width="480"
    >
      <v-sheet class="target-box mb-4" color="surface-light">
        <v-avatar :style="fileIconStyle(renameTarget.uploadFilename)" size="34" rounded="lg">
          <v-icon size="18" :icon="fileMeta(renameTarget.uploadFilename).icon"></v-icon>
        </v-avatar>
        <span class="target-box__text">{{ renameTarget.uploadFilename }}</span>
      </v-sheet>

      <v-text-field
        v-model="newName"
        label="新文件名"
        prepend-inner-icon="mdi-rename-box"
        clearable
        :error-messages="renameError"
        @keyup.enter="submitRename"
      ></v-text-field>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showRename = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="renaming" @click="submitRename">保存</v-btn>
      </template>
    </AppDialog>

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
import PageHeader from '@/components/ui/page-header.vue'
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
  name: 'FileListPage',
  components: { ViewLogTable, PageHeader, EmptyState, AppDialog, ConfirmDialog },
  data: () => ({
    fileList: [],
    page: 1,
    size: 20,
    pageCount: 0,
    total: 0,
    useSize: '',
    availableDisk: '',
    loading: true,
    showDelete: false,
    deleteTarget: {},
    deleting: false,
    showRename: false,
    renameTarget: {},
    newName: '',
    renameError: '',
    renaming: false,
    showShareDialog: false,
    shareItem: {},
    sharing: false,
    showSuccessDialog: false,
    successShareInfo: '',
    showStatusDialog: false,
    statusItem: {},
    cancelling: false,
    showShareBtn: false,
    snackbar: false,
    message: '',
    color: 'success'
  }),
  computed: {
    headerChips () {
      const chips = []
      if (this.useSize) {
        chips.push({ icon: 'mdi-database-outline', text: `已用 ${this.useSize}` })
      }
      if (this.availableDisk) {
        chips.push({ icon: 'mdi-harddisk', text: `剩余 ${this.availableDisk}`, color: 'secondary' })
      }
      chips.push({ icon: 'mdi-file-multiple-outline', text: `共 ${this.total} 个文件` })
      return chips
    }
  },
  created () {
    const page = parseInt(this.$route.query.page, 10)
    if (!Number.isNaN(page)) {
      this.page = page > 0 ? page : 1
    }
    this.getFileList()
    this.getDiskMessage()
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

    inlineUrl (item) {
      return `${item.path}?filename=${encodeURIComponent(item.uploadFilename)}&type=inline`
    },

    attachmentUrl (item) {
      return `${item.path}?filename=${encodeURIComponent(item.uploadFilename)}&type=attachment`
    },

    refresh () {
      this.getFileList()
      this.getDiskMessage()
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

    getDiskMessage () {
      this.httpGet('/upload/disk', (json) => {
        if (json.status !== 200 || !json.data) {
          return
        }
        this.useSize = this.bytes(json.data.userDisk)
        this.availableDisk = this.bytes(json.data.availableDisk)
      })
    },

    bytes (value) {
      const mb = Number(value || 0) / 1024 / 1024
      return mb < 1024 ? `${mb.toFixed(2)} MB` : `${(mb / 1024).toFixed(2)} GB`
    },

    getFileList () {
      this.loading = true
      this.httpGet(`/file/list?page=${this.page}&size=${this.size}`, (json) => {
        this.loading = false

        if (json.status !== 200) {
          this.toast(json.message || '文件列表加载失败', 'error')
          return
        }

        const page = json.page || {}
        this.fileList = page.content || []
        this.total = page.page?.totalElements || 0
        this.pageCount = page.page?.totalPages || 0
      })
    },

    pageChange (page) {
      this.page = page
      this.$router.push({ path: this.$route.path, query: { page } })
      this.getFileList()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },

    // ===== 删除 =====
    openDeleteDialog (item) {
      this.deleteTarget = { ...item }
      this.showDelete = true
    },

    deleteFile () {
      this.deleting = true
      const payload = { ...this.deleteTarget, size: 0, createTime: 0 }
      this.httpDelete('/file/delete', payload, (json) => {
        this.deleting = false
        this.showDelete = false

        if (json.status === 200) {
          this.toast('删除成功')
          this.refresh()
        } else {
          this.toast(json.message || '删除失败', 'error')
        }
      })
    },

    // ===== 重命名 =====
    openRenameDialog (item) {
      this.renameTarget = { ...item }
      this.newName = item.uploadFilename
      this.renameError = ''
      this.showRename = true
    },

    submitRename () {
      const name = (this.newName || '').trim()
      if (!name) {
        this.renameError = '文件名不能为空'
        return
      }
      if (/[\\/:*?"<>|]/.test(name)) {
        this.renameError = '文件名不能包含 \\ / : * ? " < > |'
        return
      }
      if (name.length > 255) {
        this.renameError = '文件名过长，请控制在 255 个字符以内'
        return
      }
      this.renameError = ''

      this.renaming = true
      this.httpPost('/file/rename', {
        ...this.renameTarget,
        uploadFilename: name,
        size: 0,
        createTime: 0
      }, (json) => {
        this.renaming = false
        this.showRename = false

        if (json.status === 200) {
          this.toast('重命名成功')
          this.getFileList()
        } else {
          this.toast(json.message || '重命名失败', 'error')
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
          this.getFileList()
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
          this.getFileList()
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
