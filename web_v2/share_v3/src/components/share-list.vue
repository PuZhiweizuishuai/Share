<template>
  <div class="share-list">
    <v-card
      v-for="item in shareList"
      :key="item.id"
      class="share-card"
      variant="flat"
      border
    >
      <!-- 卡片头部 -->
      <div class="share-card__head">
        <v-chip prepend-icon="mdi-clock-outline" color="primary">
          {{ formatDateTime(item.createTime) }}
        </v-chip>
        <v-chip color="secondary" variant="tonal">
          {{ item.editType == 1 ? '富文本' : 'Markdown' }}
        </v-chip>
        <v-chip
          v-if="item.haveUserSeeKey"
          prepend-icon="mdi-lock-outline"
          color="warning"
          variant="tonal"
        >
          加密
        </v-chip>

        <v-spacer></v-spacer>

        <div class="share-card__actions">
          <v-tooltip v-if="showShareBtn" text="设置标签">
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                icon="mdi-tag-outline"
                variant="text"
                size="small"
                color="primary"
                aria-label="设置标签"
                @click="openTagDialog(item)"
              ></v-btn>
            </template>
          </v-tooltip>

          <v-tooltip v-if="item.publicUser" text="查看共享状态">
            <template #activator="{ props }">
              <v-chip
                v-bind="props"
                class="share-card__badge"
                prepend-icon="mdi-share-variant-outline"
                color="purple"
                variant="tonal"
                @click="showShareStatus(item)"
              >
                已共享
              </v-chip>
            </template>
          </v-tooltip>

          <v-tooltip
            v-else-if="showShareBtn && (item.publicUser == false || item.publicUser == null)"
            text="分享这条内容"
          >
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                icon="mdi-share-variant-outline"
                variant="text"
                size="small"
                color="primary"
                aria-label="分享"
                @click="openShareDialog(item)"
              ></v-btn>
            </template>
          </v-tooltip>

          <v-tooltip text="删除这条分享">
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

      <div v-if="item.tags && item.tags.length" class="share-card__tags">
        <v-icon icon="mdi-tag-multiple-outline" size="14" class="share-card__tags-icon"></v-icon>
        <span
          v-for="tag in item.tags"
          :key="tag.id"
          class="share-card__tag"
          :style="tagChipStyle(tag)"
        >
          <v-icon v-if="tag.private" icon="mdi-lock-outline" size="10"></v-icon>{{ tag.name }}
        </span>
      </div>

      <v-divider></v-divider>

      <v-card-text class="share-card__body">
        <div
          class="markdown-body share-card__content"
          :class="{ 'share-card__content--collapsed': isCollapsed(item) }"
        >
          <ShowHtml v-if="item.editType == 1" :text="item.data"></ShowHtml>
          <ShowMarkdown v-else :markdown="item.data" :speech="false"></ShowMarkdown>
        </div>

        <div v-if="needsCollapse(item)" class="share-card__toggle">
          <v-btn
            variant="text"
            size="small"
            color="primary"
            :append-icon="expandedIds.includes(item.id) ? 'mdi-chevron-up' : 'mdi-chevron-down'"
            @click="toggleExpand(item.id)"
          >
            {{ expandedIds.includes(item.id) ? '收起' : '展开全文' }}
          </v-btn>
        </div>
      </v-card-text>
    </v-card>

    <!-- 删除确认 -->
    <ConfirmDialog
      v-model="showDelete"
      title="删除这条分享"
      subtitle="删除后将无法恢复，请谨慎操作"
      icon="mdi-delete-alert-outline"
      confirm-text="确认删除"
      :loading="deleting"
      @confirm="deleteShare"
    >
      <v-sheet class="target-box" color="surface-light">
        <v-icon icon="mdi-text-box-outline" color="primary"></v-icon>
        <span class="target-box__text">{{ excerpt(deleteTarget.data, 60) }}</span>
      </v-sheet>
    </ConfirmDialog>

    <!-- 分享设置 -->
    <AppDialog
      v-model="showShareDialog"
      title="分享这条内容"
      subtitle="分享后任何拿到链接的人都可以查看"
      icon="mdi-share-variant-outline"
      max-width="480"
    >
      <v-sheet class="target-box mb-4" color="surface-light">
        <v-icon icon="mdi-text-box-outline" color="primary"></v-icon>
        <span class="target-box__text">{{ excerpt(shareItem.data, 60) }}</span>
      </v-sheet>

      <v-switch
        v-model="shareItem.haveUserSeeKey"
        label="启用访问密码"
        color="primary"
      ></v-switch>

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
        <v-btn color="primary" variant="flat" :loading="sharing" @click="submitShare">
          立即分享
        </v-btn>
      </template>
    </AppDialog>

    <!-- 分享结果 -->
    <AppDialog
      v-model="showSuccessDialog"
      title="分享成功"
      subtitle="复制下面的内容，发送给需要查看的人"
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
      v-model="showShareStatusDialog"
      title="共享状态"
      subtitle="任何拿到链接的人都可以查看这条分享"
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

      <ViewLogTable
        v-if="showShareStatusDialog"
        :target="statusItem.id"
        :types="0"
      ></ViewLogTable>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showShareStatusDialog = false">关闭</v-btn>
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

    <!-- 设置标签 -->
    <TagAssignDialog
      v-model="showTagAssign"
      :tags="tagOptions"
      :initial-tag-ids="tagAssignTagIds"
      mode="replace"
      :target-label="tagAssignLabel"
      target-icon="mdi-text-box-outline"
      :allow-private="showShareBtn"
      title="设置分享标签"
      subtitle="点击选择标签，保存后将替换这条分享的标签；私有标签仅自己可见"
      :loading="tagging"
      :create-tag="createNewTag"
      @confirm="confirmTagAssign"
    ></TagAssignDialog>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import { defineAsyncComponent } from 'vue'
import ShowMarkdown from '@/components/vditor/show-markdown.vue'
import ViewLogTable from '@/components/view-log-list.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import ConfirmDialog from '@/components/ui/confirm-dialog.vue'
import TagAssignDialog from '@/components/file-manager/tag-assign-dialog.vue'
import { formatDateTime, excerpt, tagChipStyle } from '@/utils/format'
import { copyText } from '@/utils/clipboard'

// 富文本展示依赖体积较大的 wangEditor，按需加载，避免拖慢首屏
const ShowHtml = defineAsyncComponent(() => import('@/components/wangeditor/show-html.vue'))

export default {
  name: 'ShareList',
  components: { ShowMarkdown, ShowHtml, ViewLogTable, AppDialog, ConfirmDialog, TagAssignDialog },
  props: {
    shareList: {
      type: Array,
      default: () => []
    },
    // 父级可传入标签列表与创建方法；未传入时组件自行加载与创建
    tags: {
      type: Array,
      default: null
    },
    createTag: {
      type: Function,
      default: null
    }
  },
  emits: ['refresh', 'tags-updated'],
  data () {
    return {
      showDelete: false,
      deleteTarget: {},
      deleting: false,
      showShareDialog: false,
      shareItem: {},
      sharing: false,
      showSuccessDialog: false,
      successShareInfo: '',
      showShareStatusDialog: false,
      statusItem: {},
      cancelling: false,
      showShareBtn: false,
      expandedIds: [],
      localTags: [],
      showTagAssign: false,
      tagAssignTarget: {},
      tagAssignLabel: '',
      tagAssignTagIds: [],
      tagging: false,
      snackbar: false,
      message: '',
      snackbarColor: 'success'
    }
  },
  computed: {
    tagOptions () {
      return Array.isArray(this.tags) ? this.tags : this.localTags
    }
  },
  created () {
    this.checkLogin()
    if (!this.tags) {
      this.loadTags()
    }
  },
  methods: {
    formatDateTime,
    excerpt,
    tagChipStyle,

    loadTags () {
      this.httpGet('/share/tags', (json) => {
        if (json.status === 200 && Array.isArray(json.data)) {
          this.localTags = json.data
        }
      })
    },

    openTagDialog (item) {
      if (!this.showShareBtn) {
        this.toast('请先登录后再管理标签', 'warning')
        return
      }
      this.tagAssignTarget = item
      this.tagAssignLabel = excerpt(item.data, 60)
      this.tagAssignTagIds = (item.tags || []).map((t) => t.id)
      this.showTagAssign = true
    },

    createNewTag (payload) {
      if (this.createTag) {
        return this.createTag(payload)
      }
      return new Promise((resolve) => {
        this.httpPost('/share/tags/create', payload, (json) => {
          if (json.status === 200 && json.data) {
            this.loadTags()
            resolve({ success: true, tag: json.data })
          } else {
            resolve({ success: false, message: json.message || '创建标签失败' })
          }
        })
      })
    },

    confirmTagAssign (tagIds) {
      if (this.tagging) {
        return
      }
      const target = this.tagAssignTarget || {}
      if (!target.id) {
        this.showTagAssign = false
        return
      }
      this.tagging = true
      this.httpPost('/share/tags/apply', {
        shareIds: [target.id],
        tagIds,
        mode: 'replace'
      }, (json) => {
        this.tagging = false
        if (json.status === 200) {
          this.showTagAssign = false
          this.toast('标签已更新')
          if (!this.tags) {
            this.loadTags()
          }
          this.$emit('tags-updated')
          this.$emit('refresh')
        } else {
          this.toast(json.message || '标签更新失败', 'error')
        }
      })
    },

    toast (message, color = 'success') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    needsCollapse (item) {
      return (item.data || '').length > 800
    },

    isCollapsed (item) {
      return this.needsCollapse(item) && !this.expandedIds.includes(item.id)
    },

    toggleExpand (id) {
      const index = this.expandedIds.indexOf(id)
      if (index === -1) {
        this.expandedIds.push(id)
      } else {
        this.expandedIds.splice(index, 1)
      }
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

    deleteShare () {
      this.deleting = true
      this.httpPost('/share/delete', this.deleteTarget, (json) => {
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
      this.shareItem = { ...item, haveUserSeeKey: Boolean(item.haveUserSeeKey), userSeeKey: item.userSeeKey || '' }
      this.showShareDialog = true
    },

    buildShareInfo (url, password) {
      let info = `链接：${location.origin}/#/share/share/${url}`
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
      this.httpPost('/public/share', this.shareItem, (json) => {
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
      this.showShareStatusDialog = true
    },

    cancelShare () {
      this.cancelling = true
      const payload = { ...this.statusItem, createTime: 0, size: 0, data: '' }
      this.httpPost('/public/share/cancel', payload, (json) => {
        this.cancelling = false
        this.showShareStatusDialog = false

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
.share-card {
  margin-bottom: 14px;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.share-card:hover {
  border-color: rgba(var(--v-theme-primary), 0.35);
  box-shadow: var(--app-hover-shadow);
}

.share-card__head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 16px;
}

.share-card__actions {
  display: flex;
  align-items: center;
  gap: 2px;
}

.share-card__badge {
  cursor: pointer;
  margin-right: 4px;
}

.share-card__tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  padding: 0 16px 10px;
}

.share-card__tags-icon {
  color: rgba(var(--v-theme-on-surface), 0.4);
  flex-shrink: 0;
}

.share-card__tag {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 1px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 500;
  line-height: 20px;
  max-width: 170px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.share-card__body {
  padding: 16px;
}

.share-card__content {
  position: relative;
}

.share-card__content--collapsed {
  max-height: 280px;
  overflow: hidden;
}

.share-card__content--collapsed::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 80px;
  pointer-events: none;
  background: linear-gradient(to bottom, rgba(var(--v-theme-surface), 0), rgb(var(--v-theme-surface)));
}

.share-card__toggle {
  display: flex;
  justify-content: center;
  margin-top: 4px;
}

/* 列表里限制图片高度，避免单张长图占满整屏 */
.share-card__content :deep(img) {
  max-height: 360px;
  width: auto;
  max-width: 100%;
}

/* 弹窗内的目标对象展示 */
.target-box {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px;
}

.target-box__text {
  font-size: 13.5px;
  line-height: 1.6;
  color: rgba(var(--v-theme-on-surface), 0.75);
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  word-break: break-word;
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
  .share-card__head {
    padding: 10px 12px;
  }

  .share-card__tags {
    padding: 0 12px 8px;
  }

  .share-card__body {
    padding: 12px;
  }
}
</style>
