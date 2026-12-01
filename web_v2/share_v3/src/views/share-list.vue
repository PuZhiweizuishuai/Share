<template>
  <div class="page-shell">
    <PageHeader
      title="我的文本分享"
      subtitle="记录、查看并管理你发布过的所有文本分享"
      icon="mdi-text-box-multiple-outline"
      :chips="headerChips"
    >
      <template #actions>
        <v-switch
          v-model="auto"
          label="自动刷新"
          density="compact"
          color="primary"
          hide-details
          @update:model-value="autoUpdate"
        ></v-switch>
        <v-btn
          variant="tonal"
          color="primary"
          prepend-icon="mdi-refresh"
          :loading="loading"
          @click="getShareList()"
        >
          刷新
        </v-btn>
      </template>
    </PageHeader>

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
        <ShareListCom :share-list="shareList" @refresh="getShareList"></ShareListCom>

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
        icon="mdi-text-box-plus-outline"
        title="还没有创建过文本分享"
        :subtitle="`点击右上角「新建」，写下第一段想分享的内容。支持 Markdown、图片粘贴上传与访问密码。`"
      ></EmptyState>
    </template>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ snackbarText }}
    </v-snackbar>
  </div>
</template>

<script>
import ShareListCom from '@/components/share-list.vue'
import PageHeader from '@/components/ui/page-header.vue'
import EmptyState from '@/components/ui/empty-state.vue'

export default {
  name: 'ShareListPage',
  components: { ShareListCom, PageHeader, EmptyState },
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
      snackbarColor: 'error'
    }
  },
  computed: {
    headerChips () {
      const chips = [
        { icon: 'mdi-text-box-multiple-outline', text: `共 ${this.total} 条` }
      ]
      if (this.length > 1) {
        chips.push({ icon: 'mdi-book-open-page-variant-outline', text: `第 ${this.page} / ${this.length} 页`, color: 'secondary' })
      }
      return chips
    }
  },
  created () {
    const page = parseInt(this.$route.query.page, 10)
    if (!Number.isNaN(page)) {
      this.page = page > 0 ? page : 1
    }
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

    getShareList (showLoading = true) {
      if (showLoading) {
        this.loading = true
      }
      this.httpGet(`/share/list?page=${this.page}&size=${this.size}`, (json) => {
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
    }
  }
}
</script>
