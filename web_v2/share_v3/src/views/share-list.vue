<template>
  <div class="page-shell">
    <PageHeader
      title="我的文本分享"
      subtitle="记录、查看并管理你发布过的所有文本分享"
      icon="mdi-text-box-multiple-outline"
      :chips="headerChips"
    >
      <template #actions>
        <v-btn
          variant="tonal"
          :color="tagFilterOpen || hasTagFilter ? 'primary' : 'secondary'"
          prepend-icon="mdi-filter-variant"
          :append-icon="tagFilterOpen ? 'mdi-chevron-up' : 'mdi-chevron-down'"
          aria-label="标签筛选"
          @click="tagFilterOpen = !tagFilterOpen"
        >
          <span class="d-none d-sm-inline">标签筛选</span>
          <span class="d-sm-none">筛选</span>
          <v-chip
            v-if="activeTagFilterCount"
            size="x-small"
            color="primary"
            variant="flat"
            class="ml-2"
          >
            {{ activeTagFilterCount }}
          </v-chip>
        </v-btn>
        <v-btn
          v-if="loggedIn"
          variant="tonal"
          color="primary"
          prepend-icon="mdi-tag-multiple-outline"
          aria-label="管理标签"
          @click="openTagManager"
        >
          <span class="d-none d-sm-inline">管理标签</span>
        </v-btn>
        <v-switch
          v-model="auto"
          label="自动刷新"
          density="compact"
          color="primary"
          hide-details
          class="share-auto-switch"
          @update:model-value="autoUpdate"
        ></v-switch>
        <v-btn
          variant="tonal"
          color="primary"
          prepend-icon="mdi-refresh"
          :loading="loading"
          aria-label="刷新"
          @click="refreshAll()"
        >
          <span class="d-none d-sm-inline">刷新</span>
        </v-btn>
      </template>
    </PageHeader>

    <!-- 标签筛选面板：默认收起，点击右上角「标签筛选」展开 -->
    <transition name="tag-expand">
      <v-card v-if="tagFilterOpen" class="tag-filter-bar mt-3" variant="flat" border>
        <div class="tag-filter-bar__scroll">
          <button
            type="button"
            class="filter-chip"
            :class="{ 'filter-chip--active': !hasTagFilter }"
            @click="clearTagFilters"
          >
            <v-icon icon="mdi-text-box-multiple-outline" size="15"></v-icon>
            <span>全部</span>
          </button>
          <button
            type="button"
            class="filter-chip"
            :class="{ 'filter-chip--active': quickFilter === 'untagged' }"
            @click="toggleQuickFilter('untagged')"
          >
            <v-icon icon="mdi-tag-off-outline" size="15"></v-icon>
            <span>未标签</span>
          </button>

          <span v-if="tags.length" class="filter-divider"></span>

          <button
            v-for="tag in tags"
            :key="tag.id"
            type="button"
            class="filter-chip filter-chip--tag"
            :class="{ 'filter-chip--active': tagFilter.includes(tag.id) }"
            :style="tagFilter.includes(tag.id) ? tagActiveStyle(tag) : null"
            :aria-pressed="tagFilter.includes(tag.id)"
            @click="toggleTagFilter(tag.id)"
          >
            <span class="filter-chip__dot" :style="{ background: tag.color || '#1976D2' }"></span>
            <v-icon v-if="tag.private" icon="mdi-lock-outline" size="12"></v-icon>
            <span class="filter-chip__name">{{ tag.name }}</span>
            <span class="filter-chip__count">{{ tag.shareCount }}</span>
          </button>

          <span v-if="!tags.length" class="filter-empty">
            {{ loggedIn ? '还没有标签，点击右上角「管理标签」创建' : '还没有标签' }}
          </span>
        </div>
        <v-btn
          v-if="hasTagFilter"
          class="filter-clear"
          variant="text"
          size="small"
          color="primary"
          prepend-icon="mdi-filter-remove-outline"
          @click="clearTagFilters"
        >
          清除筛选
        </v-btn>
      </v-card>
    </transition>

    <!-- 首次加载骨架屏 -->
    <div v-if="loading && shareList.length === 0" class="mt-4">
      <v-skeleton-loader
        v-for="i in 3"
        :key="i"
        type="article, actions"
        class="mb-3"
      ></v-skeleton-loader>
    </div>

    <template v-else>
      <div v-if="shareList.length > 0" class="mt-4">
        <ShareListCom
          :share-list="shareList"
          :tags="tags"
          :create-tag="createShareTag"
          @refresh="getShareList"
          @tags-updated="loadTags"
        ></ShareListCom>

        <div v-if="length > 1" class="d-flex justify-center mt-6">
          <v-pagination
            v-model="page"
            :length="length"
            @update:model-value="pageChange"
          ></v-pagination>
        </div>
      </div>

      <EmptyState
        v-else
        class="mt-4"
        :icon="hasTagFilter ? 'mdi-text-box-search-outline' : 'mdi-text-box-plus-outline'"
        :title="emptyTitle"
        :subtitle="emptySubtitle"
      >
        <v-btn
          v-if="hasTagFilter"
          variant="tonal"
          color="primary"
          prepend-icon="mdi-filter-remove-outline"
          @click="clearTagFilters"
        >
          清除筛选条件
        </v-btn>
      </EmptyState>
    </template>

    <!-- 标签管理 -->
    <AppDialog
      v-model="showTagManager"
      title="管理分享标签"
      subtitle="给标签起个名字、挑个颜色，私有标签仅自己可见，可用它保护私密分享"
      icon="mdi-tag-multiple-outline"
      max-width="540"
    >
      <div class="tag-form">
        <div class="tag-form__title">{{ tagForm.id ? '编辑标签' : '新建标签' }}</div>
        <div class="tag-form__row">
          <v-text-field
            v-model="tagForm.name"
            label="标签名称"
            prepend-inner-icon="mdi-tag-outline"
            density="compact"
            maxlength="50"
            hide-details="auto"
            :error-messages="tagError"
            @keyup.enter="submitTagForm"
          ></v-text-field>
          <v-btn
            v-if="tagForm.id"
            variant="text"
            :disabled="tagSaving"
            @click="resetTagForm"
          >
            取消编辑
          </v-btn>
          <v-btn
            color="primary"
            variant="flat"
            :loading="tagSaving"
            @click="submitTagForm"
          >
            {{ tagForm.id ? '保存' : '新建' }}
          </v-btn>
        </div>
        <div class="tag-form__palette">
          <button
            v-for="color in tagPalette"
            :key="color"
            type="button"
            class="color-dot"
            :class="{ 'color-dot--active': tagForm.color === color }"
            :style="{ background: color }"
            :aria-label="`选择颜色 ${color}`"
            @click="tagForm.color = color"
          ></button>
        </div>
        <v-switch
          v-if="loggedIn && !tagForm.id"
          v-model="tagForm.private"
          class="mt-2"
          color="primary"
          density="compact"
          inset
          hide-details
          label="私有标签（仅自己可见，带有该标签的分享其他人不可读）"
        ></v-switch>
        <div v-else-if="tagForm.id && tagForm.private" class="text-caption text-medium-emphasis mt-2 d-flex align-center ga-1">
          <v-icon icon="mdi-lock-outline" size="14"></v-icon>
          这是一个私有标签，仅你和管理员可见
        </div>
      </div>

      <v-divider class="my-4"></v-divider>

      <div v-if="tags.length" class="tag-manage-list">
        <div v-for="tag in tags" :key="tag.id" class="tag-manage-item">
          <span class="tag-manage-item__dot" :style="{ background: tag.color || '#1976D2' }"></span>
          <v-icon v-if="tag.private" icon="mdi-lock-outline" size="13" class="tag-manage-item__lock"></v-icon>
          <span class="tag-manage-item__name" :title="tag.name">{{ tag.name }}</span>
          <span class="tag-manage-item__count">{{ tag.shareCount }} 条分享</span>
          <v-btn
            icon="mdi-pencil-outline"
            size="small"
            variant="text"
            color="primary"
            :aria-label="`编辑标签 ${tag.name}`"
            @click="startEditTag(tag)"
          ></v-btn>
          <v-btn
            icon="mdi-delete-outline"
            size="small"
            variant="text"
            color="error"
            :aria-label="`删除标签 ${tag.name}`"
            @click="askDeleteTag(tag)"
          ></v-btn>
        </div>
      </div>
      <div v-else class="tag-manage-empty">还没有标签，在上方创建第一个吧</div>

      <template #actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showTagManager = false">关闭</v-btn>
      </template>
    </AppDialog>

    <ConfirmDialog
      v-model="showTagDelete"
      title="删除标签"
      :subtitle="`删除标签「${tagDeleteTarget.name || ''}」后，所有文本分享上的该标签将一并移除，分享内容不受影响`"
      icon="mdi-tag-remove-outline"
      confirm-text="确认删除"
      :loading="deletingTag"
      @confirm="deleteTag"
    ></ConfirmDialog>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ snackbarText }}
    </v-snackbar>
  </div>
</template>

<script>
import ShareListCom from '@/components/share-list.vue'
import PageHeader from '@/components/ui/page-header.vue'
import EmptyState from '@/components/ui/empty-state.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import ConfirmDialog from '@/components/ui/confirm-dialog.vue'
import { hexToRgba } from '@/utils/format'

const TAG_PALETTE = ['#1976D2', '#2E7D32', '#EF6C00', '#D32F2F', '#673AB7', '#00897B', '#D81B60', '#546E7A']

export default {
  name: 'ShareListPage',
  components: { ShareListCom, PageHeader, EmptyState, AppDialog, ConfirmDialog },
  data () {
    return {
      shareList: [],
      page: 1,
      length: 0,
      size: 15,
      total: 0,
      auto: false,
      loading: true,
      interval: null,
      snackbar: false,
      snackbarText: '',
      snackbarColor: 'error',
      // 标签与筛选
      loggedIn: false,
      tags: [],
      tagFilter: [],
      quickFilter: '',
      tagFilterOpen: false,
      showTagManager: false,
      tagForm: { id: 0, name: '', color: TAG_PALETTE[0], private: false },
      tagPalette: TAG_PALETTE,
      tagError: '',
      tagSaving: false,
      showTagDelete: false,
      tagDeleteTarget: {},
      deletingTag: false
    }
  },
  computed: {
    hasTagFilter () {
      return this.tagFilter.length > 0 || !!this.quickFilter
    },
    activeTagFilterCount () {
      return this.tagFilter.length + (this.quickFilter ? 1 : 0)
    },
    headerChips () {
      const chips = [
        { icon: 'mdi-text-box-multiple-outline', text: `共 ${this.total} 条` }
      ]
      if (this.hasTagFilter) {
        chips.push({ icon: 'mdi-tag-multiple-outline', text: `已筛选 ${this.activeTagFilterCount} 项`, color: 'purple' })
      }
      if (this.length > 1) {
        chips.push({ icon: 'mdi-book-open-page-variant-outline', text: `第 ${this.page} / ${this.length} 页`, color: 'secondary' })
      }
      return chips
    },
    emptyTitle () {
      if (this.quickFilter === 'untagged') {
        return '所有文本分享都已添加标签'
      }
      if (this.tagFilter.length) {
        return '没有符合筛选条件的文本分享'
      }
      return '还没有创建过文本分享'
    },
    emptySubtitle () {
      if (this.hasTagFilter) {
        return '可以切换其他标签，或清除筛选条件查看全部文本分享。'
      }
      return '点击右上角「新建」，写下第一段想分享的内容。支持 Markdown、图片粘贴上传与访问密码。'
    }
  },
  created () {
    const page = parseInt(this.$route.query.page, 10)
    if (!Number.isNaN(page)) {
      this.page = page > 0 ? page : 1
    }
    this.checkLogin()
    this.loadTags()
    this.getShareList()
  },
  beforeUnmount () {
    this.stopAutoUpdate()
  },
  methods: {
    toast (text, color = 'error') {
      this.snackbarText = text
      this.snackbarColor = color
      this.snackbar = true
    },

    checkLogin () {
      this.httpGet('/login/check', (json) => {
        this.loggedIn = json.status === 200
      })
    },

    refreshAll () {
      this.checkLogin()
      this.loadTags()
      this.getShareList()
    },

    loadTags () {
      this.httpGet('/share/tags', (json) => {
        if (json.status === 200 && Array.isArray(json.data)) {
          this.tags = json.data
          // 标签被删除后同步清理已失效的筛选条件
          if (this.tagFilter.length) {
            const validIds = new Set(this.tags.map((t) => t.id))
            const next = this.tagFilter.filter((id) => validIds.has(id))
            if (next.length !== this.tagFilter.length) {
              this.tagFilter = next
              this.getShareList()
            }
          }
        }
      })
    },

    autoUpdate (value) {
      this.stopAutoUpdate()
      if (value) {
        this.interval = window.setInterval(() => {
          // 页面不可见时暂停轮询，减少无意义请求
          if (!document.hidden) {
            this.getShareList(false)
          }
        }, 10000)
      }
    },

    stopAutoUpdate () {
      if (this.interval) {
        window.clearInterval(this.interval)
        this.interval = null
      }
    },

    buildListParams () {
      const params = new URLSearchParams()
      params.set('page', String(this.page))
      params.set('size', String(this.size))
      if (this.tagFilter.length) {
        params.set('tagIds', this.tagFilter.join(','))
      }
      if (this.quickFilter === 'untagged') {
        params.set('untagged', 'true')
      }
      return params.toString()
    },

    getShareList (showLoading = true) {
      if (showLoading) {
        this.loading = true
      }
      this.httpGet(`/share/list?${this.buildListParams()}`, (json) => {
        this.loading = false

        if (json.status !== 200) {
          // 登录失效等异常：停止轮询并提示
          this.auto = false
          this.stopAutoUpdate()
          if (showLoading) {
            this.toast(json.message || '列表加载失败，请稍后重试')
          }
          return
        }

        const page = json.page || {}
        this.shareList = page.content || []
        this.total = page.page?.totalElements || 0
        this.length = page.page?.totalPages || 0
      })
    },

    pageChange (page) {
      this.page = page
      this.loading = true
      this.$router.push({ path: this.$route.path, query: { page } })
      this.getShareList()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },

    /* -------------------- 标签筛选 -------------------- */
    tagActiveStyle (tag) {
      const color = tag.color || '#1976D2'
      return {
        background: hexToRgba(color, 0.14),
        borderColor: hexToRgba(color, 0.45),
        color
      }
    },
    toggleTagFilter (id) {
      if (this.quickFilter) {
        this.quickFilter = ''
      }
      const idx = this.tagFilter.indexOf(id)
      if (idx >= 0) {
        this.tagFilter.splice(idx, 1)
      } else {
        this.tagFilter.push(id)
      }
      this.page = 1
      this.getShareList()
    },
    toggleQuickFilter (name) {
      this.tagFilter = []
      this.quickFilter = this.quickFilter === name ? '' : name
      this.page = 1
      this.getShareList()
    },
    clearTagFilters () {
      if (!this.hasTagFilter) {
        return
      }
      this.tagFilter = []
      this.quickFilter = ''
      this.page = 1
      this.getShareList()
    },

    /* -------------------- 标签管理 -------------------- */
    openTagManager () {
      if (!this.loggedIn) {
        this.toast('请先登录后再管理标签', 'warning')
        return
      }
      this.resetTagForm()
      this.showTagManager = true
    },
    resetTagForm () {
      this.tagForm = { id: 0, name: '', color: TAG_PALETTE[0], private: false }
      this.tagError = ''
    },
    startEditTag (tag) {
      this.tagForm = { id: tag.id, name: tag.name, color: tag.color || TAG_PALETTE[0], private: Boolean(tag.private) }
      this.tagError = ''
    },
    createShareTag (payload) {
      if (!this.loggedIn) {
        return Promise.resolve({ success: false, message: '请先登录后再管理标签' })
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
    submitTagForm () {
      if (!this.loggedIn) {
        this.tagError = '请先登录后再管理标签'
        return
      }
      const name = (this.tagForm.name || '').trim()
      if (!name) {
        this.tagError = '标签名称不能为空'
        return
      }
      if (this.tagSaving) {
        return
      }
      this.tagSaving = true
      this.tagError = ''
      const isEdit = !!this.tagForm.id
      const url = isEdit ? '/share/tags/update' : '/share/tags/create'
      const payload = isEdit
        ? { id: this.tagForm.id, name, color: this.tagForm.color }
        : { name, color: this.tagForm.color, private: Boolean(this.tagForm.private) }
      this.httpPost(url, payload, (json) => {
        this.tagSaving = false
        if (json.status === 200) {
          this.toast(isEdit ? '标签已更新' : '标签已创建', 'success')
          this.resetTagForm()
          this.loadTags()
          if (isEdit) {
            this.getShareList()
          }
        } else {
          this.tagError = json.message || '操作失败，请稍后重试'
        }
      })
    },
    askDeleteTag (tag) {
      this.tagDeleteTarget = tag
      this.showTagDelete = true
    },
    deleteTag () {
      if (this.deletingTag) {
        return
      }
      const id = this.tagDeleteTarget.id
      this.deletingTag = true
      this.$http.delete('/share/tags/delete', { id }, (json) => {
        this.deletingTag = false
        this.showTagDelete = false
        if (json.status === 200) {
          this.toast('标签已删除', 'success')
          this.tagFilter = this.tagFilter.filter((tid) => tid !== id)
          if (this.tagForm.id === id) {
            this.resetTagForm()
          }
          this.loadTags()
          this.getShareList()
        } else {
          this.toast(json.message || '删除标签失败', 'error')
        }
      })
    }
  }
}
</script>

<style scoped>
/* 顶栏操作区里的自动刷新开关：按内容收缩，与按钮垂直居中对齐 */
.share-auto-switch {
  flex: 0 0 auto;
}

.share-auto-switch :deep(.v-selection-control) {
  min-height: 34px;
}

.tag-filter-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px 8px 12px;
  background: rgba(var(--v-theme-surface), 0.85);
  backdrop-filter: blur(8px);
}

.tag-expand-enter-active,
.tag-expand-leave-active {
  transition: opacity 0.18s ease, transform 0.18s ease;
}

.tag-expand-enter-from,
.tag-expand-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

.tag-filter-bar__scroll {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid rgba(var(--v-border-color), 0.9);
  background: transparent;
  color: rgba(var(--v-theme-on-surface), 0.75);
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
  white-space: nowrap;
}

.filter-chip:hover {
  background: rgba(var(--v-theme-primary), 0.06);
  border-color: rgba(var(--v-theme-primary), 0.3);
}

.filter-chip--active {
  background: rgba(var(--v-theme-primary), 0.12);
  border-color: rgba(var(--v-theme-primary), 0.45);
  color: rgb(var(--v-theme-primary));
}

.filter-chip__dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  flex-shrink: 0;
}

.filter-chip__name {
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.filter-chip__count {
  font-size: 11.5px;
  opacity: 0.65;
  font-variant-numeric: tabular-nums;
}

.filter-divider {
  width: 1px;
  height: 18px;
  background: rgba(var(--v-border-color), 0.9);
  margin: 0 4px;
}

.filter-empty {
  font-size: 12.5px;
  color: rgba(var(--v-theme-on-surface), 0.5);
  padding: 0 4px;
}

.filter-clear {
  flex-shrink: 0;
}

/* 标签管理弹窗 */
.tag-form__title {
  font-size: 13px;
  font-weight: 600;
  color: rgba(var(--v-theme-on-surface), 0.7);
  margin-bottom: 8px;
}

.tag-form__row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.tag-form__row .v-text-field {
  flex: 1;
  min-width: 0;
}

.tag-form__row .v-btn {
  margin-top: 2px;
}

.tag-form__palette {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.color-dot {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  padding: 0;
  opacity: 0.85;
  transition: transform 0.12s ease, opacity 0.12s ease;
}

.color-dot:hover {
  opacity: 1;
  transform: scale(1.06);
}

.color-dot--active {
  border-color: rgba(var(--v-theme-on-surface), 0.75);
  opacity: 1;
  transform: scale(1.1);
}

.tag-manage-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 300px;
  overflow-y: auto;
}

.tag-manage-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 4px 6px 8px;
  border-radius: 10px;
  transition: background 0.15s ease;
}

.tag-manage-item:hover {
  background: rgba(var(--v-theme-primary), 0.05);
}

.tag-manage-item__dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}

.tag-manage-item__lock {
  color: rgba(var(--v-theme-on-surface), 0.45);
  flex-shrink: 0;
}

.tag-manage-item__name {
  flex: 1;
  min-width: 0;
  font-size: 14px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tag-manage-item__count {
  font-size: 12px;
  color: rgba(var(--v-theme-on-surface), 0.5);
  white-space: nowrap;
}

.tag-manage-empty {
  text-align: center;
  font-size: 13px;
  color: rgba(var(--v-theme-on-surface), 0.5);
  padding: 16px 0;
}

@media (max-width: 600px) {
  .tag-filter-bar {
    align-items: flex-start;
    flex-wrap: wrap;
  }

  .tag-filter-bar__scroll {
    flex-basis: 100%;
  }
}
</style>
