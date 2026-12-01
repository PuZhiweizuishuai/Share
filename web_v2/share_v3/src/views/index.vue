<template>
  <!-- 顶部导航 -->
  <v-app-bar class="app-bar" height="64" flat border="b" color="surface">
    <v-app-bar-nav-icon aria-label="打开导航" @click.stop="drawer = !drawer"></v-app-bar-nav-icon>

    <v-toolbar-title class="app-bar__brand">
      <router-link to="/" class="app-bar__brand-link">
        <v-avatar color="primary" size="32" rounded="lg" variant="flat">
          <v-icon icon="mdi-share-variant-outline" size="18" color="white"></v-icon>
        </v-avatar>
        <span class="text-subtitle-1 font-weight-bold text-high-emphasis">分享点啥</span>
      </router-link>
    </v-toolbar-title>

    <!-- 搜索框绝对居中，避免受左右两侧内容宽度影响 -->
    <div class="app-bar__center">
      <v-text-field
        v-model="searchText"
        class="app-bar__search"
        variant="solo-filled"
        density="compact"
        flat
        rounded="lg"
        bg-color="surface-light"
        placeholder="搜索分享、文件"
        prepend-inner-icon="mdi-magnify"
        aria-label="搜索"
        clearable
        hide-details
        @keydown.enter.prevent="search"
        @click:clear="searchText = ''"
      ></v-text-field>
    </div>

    <v-spacer></v-spacer>

    <v-btn
      class="d-md-none"
      icon="mdi-magnify"
      variant="text"
      aria-label="搜索"
      @click="goSearch"
    ></v-btn>

    <v-tooltip text="新建分享" location="bottom">
      <template #activator="{ props }">
        <v-btn
          v-bind="props"
          class="ml-2"
          color="primary"
          variant="flat"
          prepend-icon="mdi-plus"
          aria-label="新建分享"
          @click="openShare"
        >
          <span class="d-none d-sm-inline">新建</span>
        </v-btn>
      </template>
    </v-tooltip>
  </v-app-bar>

  <!-- 侧边导航 -->
  <v-navigation-drawer v-model="drawer" width="268" class="app-drawer">
    <div class="app-drawer__head">
      <v-avatar color="primary" variant="tonal" size="44" rounded="lg">
        <v-icon icon="mdi-share-variant-outline" size="22"></v-icon>
      </v-avatar>
      <div class="min-w-0">
        <div class="text-subtitle-2 font-weight-bold">分享点啥</div>
        <div class="text-caption text-medium-emphasis">简单、私密的分享工具</div>
      </div>
    </div>

    <v-divider></v-divider>

    <v-list nav class="py-2">
      <v-list-item
        v-for="item in items"
        :key="item.link"
        :to="item.link"
        :prepend-icon="item.icon"
        :title="item.text"
        color="primary"
        rounded="lg"
        exact
      ></v-list-item>
    </v-list>

    <v-divider class="my-2"></v-divider>

    <v-list nav class="py-0">
      <v-list-item
        v-if="logged"
        to="/shared"
        prepend-icon="mdi-share-all-outline"
        title="已共享管理"
        color="primary"
        rounded="lg"
        exact
      ></v-list-item>
      <v-list-item
        href="/unlock-music/index.html"
        target="_blank"
        rel="noopener noreferrer"
        prepend-icon="mdi-music-note-outline"
        title="音乐解密"
        rounded="lg"
      ></v-list-item>
    </v-list>

    <template #append>
      <v-divider></v-divider>
      <v-list nav class="py-2">
        <v-list-item
          to="/sysinfo"
          :prepend-icon="logged ? 'mdi-shield-account-outline' : 'mdi-login-variant'"
          :title="logged ? '系统管理' : '登录 / 系统管理'"
          color="primary"
          rounded="lg"
          exact
        ></v-list-item>
      </v-list>
    </template>
  </v-navigation-drawer>

  <!-- 主体内容 -->
  <v-main>
    <router-view v-slot="{ Component }">
      <component :is="Component" ref="child"></component>
    </router-view>
  </v-main>

  <!-- 页脚 -->
  <v-footer class="app-footer" border="t">
    <div class="app-footer__inner text-caption text-medium-emphasis">
      <span>© 2020 - {{ year }}</span>
      <span class="app-footer__dot">·</span>
      <a href="https://www.buguagaoshu.com" target="_blank" rel="noopener noreferrer">不挂高数</a>
      <span class="app-footer__dot">·</span>
      <span>Powered by Vuetify</span>
    </div>
  </v-footer>

  <!-- 新建分享：通栏底部面板，左右铺满 -->
  <v-bottom-sheet v-model="showShare" max-width="100%">
    <v-card class="share-sheet" flat rounded="0">
      <v-toolbar class="px-4" color="surface" density="comfortable" flat>
        <div class="text-subtitle-1 font-weight-bold mr-3 text-high-emphasis">新建分享</div>
        <v-chip size="small" variant="tonal">
          {{ editType === 1 ? '富文本' : 'Markdown' }}
        </v-chip>
        <v-spacer></v-spacer>
        <v-btn icon="mdi-close" variant="text" aria-label="关闭" @click="showShare = false"></v-btn>
      </v-toolbar>
      <v-divider></v-divider>

      <v-card-text class="share-sheet__body">
        <Vditor
          v-if="editType === 0"
          ref="childvditor"
          :placeholder="'写点什么分享吧，支持 Markdown 与图片粘贴上传'"
          :uploadurl="'/api/upload'"
          :markdown="shareData"
          :height="editorHeight"
          @vditor-input="getShareData"
        ></Vditor>
        <Editor
          v-else
          ref="wangeditor"
          :height="editorHeight - 44"
          @edit-value="getShareData"
        ></Editor>
      </v-card-text>

      <v-divider></v-divider>
      <v-card-actions class="px-4 py-3">
        <span class="text-caption text-medium-emphasis d-none d-sm-inline">
          分享后会生成一个公开链接，可设置访问密码
        </span>
        <v-spacer></v-spacer>
        <v-btn variant="text" @click="showShare = false">取消</v-btn>
        <v-btn color="primary" variant="flat" :loading="submitting" @click="submitShare">
          发布分享
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-bottom-sheet>

  <v-btn
    v-show="fab"
    class="back-to-top"
    icon="mdi-chevron-up"
    color="primary"
    elevation="4"
    aria-label="回到顶部"
    @click="toTop"
  ></v-btn>

  <v-snackbar v-model="snackbar" :color="color" :timeout="3000">
    {{ message }}
  </v-snackbar>
</template>

<script>
import Vditor from '@/components/vditor/vditor.vue'
import Editor from '@/components/wangeditor/wang-editor.vue'

export default {
  name: 'AppLayout',
  components: { Vditor, Editor },
  data: () => ({
    fab: false,
    drawer: false,
    items: [
      { icon: 'mdi-text-box-multiple-outline', text: '分享列表', link: '/' },
      { icon: 'mdi-folder-outline', text: '文件列表', link: '/file' },
      { icon: 'mdi-qrcode', text: '二维码分享', link: '/qrcode' },
      { icon: 'mdi-robot-outline', text: 'AI 助手', link: '/ai' },
      { icon: 'mdi-lock-outline', text: '加密解密', link: '/aes' },
      { icon: 'mdi-cog-outline', text: '偏好设置', link: '/setting' },
      { icon: 'mdi-information-outline', text: '关于', link: '/about' }
    ],
    showShare: false,
    shareData: '',
    submitting: false,
    snackbar: false,
    searchText: '',
    color: 'success',
    message: '',
    editType: 0,
    editorHeight: 420,
    logged: false,
    year: new Date().getFullYear()
  }),

  watch: {
    $route () {
      if (this.$vuetify.display.mobile) {
        this.drawer = false
      }
    }
  },

  mounted () {
    window.addEventListener('scroll', this.onScroll, { passive: true })
  },

  beforeUnmount () {
    window.removeEventListener('scroll', this.onScroll)
  },

  created () {
    this.checkLogin()
    this.setEditType()
  },

  methods: {
    onScroll () {
      this.fab = window.scrollY > 280
    },

    toTop () {
      window.scrollTo({ top: 0, behavior: 'smooth' })
    },

    toast (message, color = 'success') {
      this.message = message
      this.color = color
      this.snackbar = true
    },

    checkLogin () {
      this.httpGet('/login/check', (json) => {
        this.logged = json.status === 200
      })
    },

    setEditType () {
      this.httpGet('/upload/disk', (json) => {
        if (json.status === 200 && json.data) {
          this.editType = json.data.editType === 1 ? 1 : 0
        }
      })
    },

    openShare () {
      // 面板通栏铺满，编辑器高度按面板高度减去工具栏与底部操作区，避免出现空档
      const isMobile = window.innerWidth < 600
      const sheetHeight = isMobile
        ? Math.round(window.innerHeight * 0.94)
        : Math.min(720, Math.round(window.innerHeight * 0.92))
      this.editorHeight = Math.max(260, sheetHeight - 152)
      this.showShare = true
    },

    getShareData (value) {
      this.shareData = value
    },

    /** 刷新当前列表页（只有列表页才实现 getShareList） */
    refreshChild () {
      const child = this.$refs.child
      if (child && typeof child.getShareList === 'function') {
        child.getShareList()
      }
    },

    submitShare () {
      const content = (this.shareData || '').trim()
      if (!content) {
        this.toast('内容不能为空', 'warning')
        return
      }

      this.submitting = true
      this.httpPost('/share/save', { data: this.shareData, editType: this.editType }, (json) => {
        this.submitting = false

        if (json.status === 200) {
          this.toast('分享成功')
          this.showShare = false
          this.shareData = ''
          if (this.editType === 0) {
            this.$refs.childvditor?.clean()
          } else {
            this.$refs.wangeditor?.clean()
          }
          this.refreshChild()
        } else {
          this.toast(`分享失败：${json.message || '请稍后重试'}`, 'error')
        }
      })
    },

    goSearch () {
      if (this.$route.path !== '/search') {
        this.$router.push('/search')
      }
    },

    search () {
      const keyword = (this.searchText || '').trim()
      if (!keyword) {
        return
      }

      const child = this.$refs.child
      if (this.$route.path === '/search') {
        this.$router.push({ path: '/search', query: { key: keyword } })
        if (child && typeof child.setKey === 'function') {
          child.setKey(keyword)
          child.getShareList()
          child.getFileList()
        }
      } else {
        this.$router.push({ path: '/search', query: { key: keyword } })
      }

      this.searchText = ''
    }
  }
}
</script>

<style scoped>
.app-bar {
  backdrop-filter: blur(8px);
}

.app-bar__brand {
  flex: 0 1 auto;
}

.app-bar__brand-link {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  color: inherit;
}

.app-bar__center {
  position: absolute;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  width: min(420px, 34vw);
  z-index: 1;
  display: none;
}

.app-bar__search {
  width: 100%;
}

@media (min-width: 960px) {
  .app-bar__center {
    display: block;
  }
}

.app-drawer__head {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 18px 16px;
}

.app-footer {
  background: transparent;
}

.app-footer__inner {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 6px 0;
}

.app-footer__inner a {
  color: rgb(var(--v-theme-primary));
  text-decoration: none;
}

.app-footer__inner a:hover {
  color: rgb(var(--v-theme-primary-darken-1));
}

.app-footer__dot {
  opacity: 0.4;
}

.share-sheet {
  /* v-dialog 会给直接子级 .v-card 设置 flex: 1 1 100%，会覆盖这里的 height，需要显式还原 */
  flex: 0 0 auto !important;
  width: 100%;
  height: min(720px, 92vh);
  display: flex;
  flex-direction: column;
}

.share-sheet__body {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  padding: 16px;
}

.share-sheet__body :deep(.vditor) {
  border-radius: 12px;
  border-color: rgba(var(--v-border-color), var(--v-border-opacity));
}

.back-to-top {
  position: fixed;
  right: 24px;
  bottom: 24px;
  z-index: 1000;
}

.min-w-0 {
  min-width: 0;
}

@media (max-width: 600px) {
  .share-sheet {
    height: 94vh;
  }

  .share-sheet__body {
    padding: 12px;
  }

  .back-to-top {
    right: 16px;
    bottom: 16px;
  }
}
</style>
