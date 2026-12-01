<template>
  <div class="page-shell">
    <PageHeader
      title="已共享管理"
      subtitle="查看并管理当前公开分享出去的文本与文件"
      icon="mdi-share-all-outline"
      color="purple"
      :chips="headerChips"
    ></PageHeader>

    <v-alert v-if="noLogin" type="warning" class="mt-4" variant="tonal">
      该页面仅登录用户可用，请先前往
      <router-link to="/sysinfo" class="text-primary font-weight-medium">系统登录</router-link>
      后再查看。
    </v-alert>

    <template v-else>
      <v-tabs v-model="tab" class="mt-4" color="purple" density="comfortable" align-tabs="start">
        <v-tab value="text">
          <v-icon icon="mdi-text-box-outline" start></v-icon>
          已共享文本
          <v-chip class="ml-2" size="x-small" variant="tonal">{{ total }}</v-chip>
        </v-tab>
        <v-tab value="file">
          <v-icon icon="mdi-folder-outline" start></v-icon>
          已共享文件
          <v-chip class="ml-2" size="x-small" variant="tonal">{{ fileTotal }}</v-chip>
        </v-tab>
      </v-tabs>

      <v-divider></v-divider>

      <v-window v-model="tab" class="mt-4">
        <!-- 已共享文本 -->
        <v-window-item value="text">
          <div v-if="loading">
            <v-skeleton-loader v-for="i in 3" :key="i" type="article, actions" class="mb-3"></v-skeleton-loader>
          </div>

          <template v-else-if="shareList.length > 0">
            <ShareListCom :share-list="shareList" @refresh="getShareList"></ShareListCom>

            <div v-if="length > 1" class="d-flex justify-center mt-6">
              <v-pagination v-model="page" :length="length" @update:model-value="pageChange"></v-pagination>
            </div>
          </template>

          <EmptyState
            v-else
            icon="mdi-text-box-remove-outline"
            color="purple"
            title="暂无已共享的文本"
            subtitle="在分享列表中将文本公开分享后，会显示在这里。"
          >
            <v-btn
              v-if="fileTotal > 0"
              variant="tonal"
              color="purple"
              prepend-icon="mdi-folder-outline"
              @click="tab = 'file'"
            >
              查看 {{ fileTotal }} 条已共享文件
            </v-btn>
          </EmptyState>
        </v-window-item>

        <!-- 已共享文件 -->
        <v-window-item value="file">
          <div v-if="fileLoading">
            <v-skeleton-loader
              v-for="i in 4"
              :key="i"
              type="list-item-avatar-two-line"
              class="mb-2"
            ></v-skeleton-loader>
          </div>

          <template v-else>
            <FileSearchListCom :file-list="fileList" @refresh="getFileList"></FileSearchListCom>

            <div v-if="fileLength > 1" class="d-flex justify-center mt-6">
              <v-pagination
                v-model="filePage"
                :length="fileLength"
                @update:model-value="filePageChange"
              ></v-pagination>
            </div>
          </template>
        </v-window-item>
      </v-window>
    </template>
  </div>
</template>

<script>
import ShareListCom from '@/components/share-list.vue'
import FileSearchListCom from '@/components/file-search-list.vue'
import PageHeader from '@/components/ui/page-header.vue'
import EmptyState from '@/components/ui/empty-state.vue'

export default {
  name: 'SharedManagePage',
  components: { ShareListCom, FileSearchListCom, PageHeader, EmptyState },
  data () {
    return {
      shareList: [],
      fileList: [],
      page: 1,
      filePage: 1,
      length: 0,
      fileLength: 0,
      size: 15,
      fileSize: 15,
      total: 0,
      fileTotal: 0,
      tab: 'text',
      loading: false,
      fileLoading: false,
      noLogin: false,
      tabInitialized: false
    }
  },
  computed: {
    headerChips () {
      return [
        { icon: 'mdi-text-box-outline', text: `${this.total} 条文本` },
        { icon: 'mdi-folder-outline', text: `${this.fileTotal} 条文件`, color: 'purple' }
      ]
    }
  },
  watch: {
    tab (value) {
      if (!this.tabInitialized) {
        return
      }
      this.$router.replace({ path: this.$route.path, query: { ...this.$route.query, tab: value } })
      window.scrollTo({ top: 0, behavior: 'smooth' })
    }
  },
  created () {
    const page = parseInt(this.$route.query.page, 10)
    if (!Number.isNaN(page)) {
      this.page = page > 0 ? page : 1
    }
    const filePage = parseInt(this.$route.query.fpage, 10)
    if (!Number.isNaN(filePage)) {
      this.filePage = filePage > 0 ? filePage : 1
    }
    if (this.$route.query.tab === 'file') {
      this.tab = 'file'
    }
    this.getShareList()
    this.getFileList()
    this.$nextTick(() => {
      this.tabInitialized = true
    })
  },
  methods: {
    getShareList () {
      this.loading = true
      this.httpGet(`/shared/share/list?page=${this.page}&size=${this.size}`, (json) => {
        this.loading = false

        if (json.status === 0) {
          this.noLogin = true
          return
        }
        if (json.status === 200 && json.page) {
          this.shareList = json.page.content || []
          this.total = json.page.page?.totalElements || 0
          this.length = json.page.page?.totalPages || 0
        } else {
          this.shareList = []
          this.total = 0
          this.length = 0
        }
      })
    },

    getFileList () {
      this.fileLoading = true
      this.httpGet(`/shared/file/list?page=${this.filePage}&size=${this.fileSize}`, (json) => {
        this.fileLoading = false

        if (json.status === 0) {
          this.noLogin = true
          return
        }
        if (json.status === 200 && json.page) {
          this.fileList = json.page.content || []
          this.fileTotal = json.page.page?.totalElements || 0
          this.fileLength = json.page.page?.totalPages || 0
        } else {
          this.fileList = []
          this.fileTotal = 0
          this.fileLength = 0
        }
      })
    },

    pageChange (page) {
      this.page = page
      this.$router.push({
        path: this.$route.path,
        query: { page, fpage: this.filePage, tab: this.tab }
      })
      this.getShareList()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },

    filePageChange (page) {
      this.filePage = page
      this.$router.push({
        path: this.$route.path,
        query: { page: this.page, fpage: page, tab: this.tab }
      })
      this.getFileList()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    }
  }
}
</script>
