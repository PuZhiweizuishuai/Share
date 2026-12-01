<template>
  <div class="view-log">
    <div class="view-log__head">
      <v-chip prepend-icon="mdi-eye-outline" color="primary" variant="tonal">
        共被查看 {{ total }} 次
      </v-chip>
      <v-spacer></v-spacer>
      <v-btn variant="text" size="small" prepend-icon="mdi-refresh" :loading="loading" @click="getViewList">
        刷新
      </v-btn>
    </div>

    <template v-if="loading">
      <v-skeleton-loader
        v-for="i in 4"
        :key="i"
        type="list-item-avatar-two-line"
        class="mb-2"
      ></v-skeleton-loader>
    </template>

    <template v-else>
      <v-alert v-if="error" type="error" variant="tonal" density="compact">
        {{ error }}
      </v-alert>

      <v-list v-else-if="viewList.length > 0" class="view-log__list" lines="two">
        <v-list-item v-for="(item, index) in viewList" :key="index">
          <template #prepend>
            <v-avatar color="primary" variant="tonal" size="36">
              <v-icon size="18" icon="mdi-earth"></v-icon>
            </v-avatar>
          </template>

          <v-list-item-title class="view-log__ip">
            {{ item.ip }}
            <v-chip v-if="item.city" size="x-small" variant="tonal" class="ml-2">
              {{ item.city }}
            </v-chip>
          </v-list-item-title>

          <v-list-item-subtitle>{{ parseUa(item.ua) }}</v-list-item-subtitle>

          <template #append>
            <span class="view-log__time">{{ formatShortDateTime(item.viewTime) }}</span>
          </template>
        </v-list-item>
      </v-list>

      <EmptyState
        v-else
        icon="mdi-eye-off-outline"
        title="还没有人查看过这份分享"
        subtitle="分享出去后，这里会显示访问记录。"
      ></EmptyState>

      <div v-if="pageCount > 1" class="d-flex justify-center mt-4">
        <v-pagination v-model="page" :length="pageCount" @update:model-value="pageChange"></v-pagination>
      </div>
    </template>
  </div>
</template>

<script>
import EmptyState from '@/components/ui/empty-state.vue'
import { formatShortDateTime } from '@/utils/format'

export default {
  name: 'ViewLogTable',
  components: { EmptyState },
  props: {
    types: {
      type: Number,
      default: 0
    },
    target: {
      type: Number,
      default: 0
    }
  },
  data () {
    return {
      viewList: [],
      page: 1,
      size: 15,
      total: 0,
      pageCount: 0,
      loading: true,
      error: ''
    }
  },
  created () {
    this.getViewList()
  },
  methods: {
    formatShortDateTime,

    pageChange (page) {
      this.page = page
      this.getViewList()
    },

    getViewList () {
      this.loading = true
      this.error = ''
      this.httpGet(
        `/admin/viewlog/list?type=${this.types}&targetId=${this.target}&page=${this.page}&size=${this.size}`,
        (json) => {
          this.loading = false

          if (json.status !== 200) {
            this.error = json.message || '查看记录加载失败'
            return
          }

          const data = json.data || {}
          this.viewList = data.content || []
          this.total = data.page?.totalElements || 0
          this.pageCount = data.page?.totalPages || 0
        }
      )
    },

    // 从 UA 中解析浏览器与操作系统
    parseUa (ua) {
      if (!ua) {
        return '未知设备'
      }

      let browser = ''
      if (ua.includes('MicroMessenger')) {
        browser = '微信'
      } else if (ua.includes('QQBrowser')) {
        browser = 'QQ 浏览器'
      } else if (ua.includes('Edg/')) {
        browser = 'Edge'
      } else if (ua.includes('OPR/') || ua.includes('Opera')) {
        browser = 'Opera'
      } else if (ua.includes('Firefox/')) {
        browser = 'Firefox'
      } else if (ua.includes('Chrome/')) {
        browser = 'Chrome'
      } else if (ua.includes('Safari/')) {
        browser = 'Safari'
      }

      let os = ''
      if (ua.includes('Windows')) {
        os = 'Windows'
      } else if (ua.includes('Android')) {
        os = 'Android'
      } else if (/iPhone|iPad|iPod/.test(ua)) {
        os = 'iOS'
      } else if (ua.includes('Mac OS X')) {
        os = 'macOS'
      } else if (ua.includes('Linux')) {
        os = 'Linux'
      }

      return [os, browser].filter(Boolean).join(' · ') || '未知设备'
    }
  }
}
</script>

<style scoped>
.view-log__head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.view-log__list {
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 12px;
  overflow: hidden;
}

.view-log__list :deep(.v-list-item) {
  border-bottom: 1px solid rgba(var(--v-border-color), 0.6);
}

.view-log__list :deep(.v-list-item:last-child) {
  border-bottom: none;
}

.view-log__ip {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 13.5px;
}

.view-log__time {
  font-size: 12px;
  color: rgba(var(--v-theme-on-surface), 0.55);
  white-space: nowrap;
}
</style>
