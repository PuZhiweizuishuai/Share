<template>
  <div class="page-shell">
    <PageHeader
      :title="displayKey ? `“${displayKey}” 的搜索结果` : '搜索'"
      subtitle="支持按关键词搜索文本内容、标签名与文件名"
      icon="mdi-magnify"
      :chips="headerChips"
    ></PageHeader>

    <v-tabs v-model="tab" class="mt-4" color="primary" density="comfortable" align-tabs="start">
      <v-tab value="text" class="search-tab">
        <v-icon icon="mdi-text-box-outline" start></v-icon>
        文本分享
        <v-chip class="ml-2" size="x-small" variant="tonal">{{ total }}</v-chip>
      </v-tab>
      <v-tab value="file" class="search-tab">
        <v-icon icon="mdi-folder-outline" start></v-icon>
        文件分享
        <v-chip class="ml-2" size="x-small" variant="tonal">{{ fileTotal }}</v-chip>
      </v-tab>
    </v-tabs>

    <v-divider></v-divider>

    <v-window v-model="tab" class="mt-4">
      <!-- 文本结果 -->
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
          icon="mdi-text-search-variant"
          title="没有找到相关的文本分享"
          :subtitle="displayKey ? `没有找到与「${displayKey}」相关的文本，换个关键词试试。` : '在上方搜索框输入关键词开始搜索。'"
        >
          <v-btn
            v-if="fileTotal > 0"
            variant="tonal"
            color="primary"
            prepend-icon="mdi-folder-outline"
            @click="tab = 'file'"
          >
            查看 {{ fileTotal }} 条文件结果
          </v-btn>
        </EmptyState>
      </v-window-item>

      <!-- 文件结果 -->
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
  </div>
</template>

<script>
import ShareListCom from '@/components/share-list.vue'
import FileSearchListCom from '@/components/file-search-list.vue'
import PageHeader from '@/components/ui/page-header.vue'
import EmptyState from '@/components/ui/empty-state.vue'

export default {
  name: 'SearchPage',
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
      key: '',
      tab: 'text',
      loading: false,
      fileLoading: false,
      tabInitialized: false,
      tabTouched: false,
      textReady: false,
      fileReady: false,
      autoTabChecked: false
    }
  },
  computed: {
    displayKey () {
      if (!this.key) {
        return ''
      }
      try {
        return decodeURIComponent(this.key)
      } catch (e) {
        return this.key
      }
    },
    headerChips () {
      return [
        { icon: 'mdi-text-box-outline', text: `${this.total} 条文本` },
        { icon: 'mdi-folder-outline', text: `${this.fileTotal} 条文件`, color: 'secondary' }
      ]
    }
  },
  watch: {
    tab (value) {
      if (!this.tabInitialized) {
        return
      }
      this.tabTouched = true
      // 同步到 URL，刷新后仍停留在当前分类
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
    this.key = this.$route.query.key || ''
    this.getShareList()
    this.getFileList()
    this.$nextTick(() => {
      this.tabInitialized = true
    })
  },
  methods: {
    /** 供父级（顶栏搜索）调用，更新关键词并重新查询 */
    setKey (key) {
      this.page = 1
      this.filePage = 1
      this.key = key
      this.textReady = false
      this.fileReady = false
      this.autoTabChecked = false
    },

    checkAutoTab () {
      if (this.autoTabChecked || !this.textReady || !this.fileReady) {
        return
      }
      this.autoTabChecked = true
      // 文本无结果、文件有结果时自动切到文件标签（用户手动切换过则不干预）
      if (
        !this.tabTouched &&
        this.tab === 'text' &&
        this.total === 0 &&
        this.fileTotal > 0 &&
        this.$route.query.tab !== 'text'
      ) {
        this.tab = 'file'
      }
    },

    getShareList () {
      this.loading = true
      this.httpGet(
        `/share/list?page=${this.page}&size=${this.size}&key=${encodeURIComponent(this.key)}`,
        (json) => {
          this.loading = false
          if (json.status === 200 && json.page) {
            this.shareList = json.page.content || []
            this.total = json.page.page?.totalElements || 0
            this.length = json.page.page?.totalPages || 0
          } else {
            this.shareList = []
            this.total = 0
            this.length = 0
          }
          this.textReady = true
          this.checkAutoTab()
        }
      )
    },

    getFileList () {
      this.fileLoading = true
      this.httpGet(
        `/file/list?page=${this.filePage}&size=${this.fileSize}&key=${encodeURIComponent(this.key)}`,
        (json) => {
          this.fileLoading = false
          if (json.status === 200 && json.page) {
            this.fileList = json.page.content || []
            this.fileTotal = json.page.page?.totalElements || 0
            this.fileLength = json.page.page?.totalPages || 0
          } else {
            this.fileList = []
            this.fileTotal = 0
            this.fileLength = 0
          }
          this.fileReady = true
          this.checkAutoTab()
        }
      )
    },

    pageChange (page) {
      this.page = page
      this.$router.push({
        path: this.$route.path,
        query: { page, fpage: this.filePage, key: this.key, tab: this.tab }
      })
      this.getShareList()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },

    filePageChange (page) {
      this.filePage = page
      this.$router.push({
        path: this.$route.path,
        query: { page: this.page, fpage: page, key: this.key, tab: this.tab }
      })
      this.getFileList()
      window.scrollTo({ top: 0, behavior: 'smooth' })
    }
  }
}
</script>

<style scoped>
.search-tab {
  letter-spacing: 0.2px;
}
</style>
