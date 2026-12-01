<template>
  <div class="page-shell share-page">
    <!-- 加载中 -->
    <div v-if="loadState === 'loading'">
      <v-skeleton-loader type="heading, article" class="mb-4"></v-skeleton-loader>
      <v-skeleton-loader type="paragraph, paragraph, text"></v-skeleton-loader>
    </div>

    <!-- 加载失败 / 分享不存在 -->
    <EmptyState
      v-else-if="loadState === 'error'"
      icon="mdi-link-off"
      title="这份分享不存在或已失效"
      :subtitle="errorMessage"
    >
      <v-btn color="primary" variant="flat" prepend-icon="mdi-home-outline" to="/">返回首页</v-btn>
    </EmptyState>

    <!-- 正文 -->
    <template v-else>
      <PageHeader
        title="文本分享"
        subtitle="好友分享给你的一段内容"
        icon="mdi-text-box-outline"
        :chips="chips"
      >
        <template #actions>
          <v-tooltip text="为保护媒体资源，如视频或图片不显示，可点击此按钮重新加载" location="bottom">
            <template #activator="{ props }">
              <v-btn
                v-bind="props"
                variant="tonal"
                color="primary"
                prepend-icon="mdi-refresh"
                @click="addLinkKey"
              >
                重新加载媒体
              </v-btn>
            </template>
          </v-tooltip>
        </template>
      </PageHeader>

      <v-card class="mt-4">
        <v-card-text class="pa-4 pa-sm-6">
          <ShowHtml v-if="item.editType == 1" :key="`html-${editKey}`" :text="item.data"></ShowHtml>
          <ShowMarkdown
            v-else
            :key="`md-${editKey}`"
            :markdown="item.data"
            :speech="false"
          ></ShowMarkdown>
        </v-card-text>
      </v-card>
    </template>

    <!-- 访问密码 -->
    <AppDialog
      v-model="showShareDialog"
      persistent
      title="这份分享设置了密码"
      subtitle="请输入访问密码后查看内容"
      icon="mdi-lock-outline"
      :max-width="440"
    >
      <v-text-field
        v-model="userSeeKey"
        label="访问密码"
        prepend-inner-icon="mdi-key-variant"
        :error-messages="passwordError"
        clearable
        autofocus
        @keyup.enter="getShareData"
      ></v-text-field>

      <template #actions>
        <v-btn variant="text" @click="goHome">返回首页</v-btn>
        <v-spacer></v-spacer>
        <v-btn color="primary" variant="flat" :loading="verifying" @click="getShareData">确认</v-btn>
      </template>
    </AppDialog>
  </div>
</template>

<script>
import { defineAsyncComponent } from 'vue'
import ShowMarkdown from '@/components/vditor/show-markdown.vue'
import PageHeader from '@/components/ui/page-header.vue'
import EmptyState from '@/components/ui/empty-state.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import { formatDateTime, friendlyError } from '@/utils/format'

// 富文本展示依赖体积较大的 wangEditor，按需加载
const ShowHtml = defineAsyncComponent(() => import('@/components/wangeditor/show-html.vue'))

export default {
  name: 'ShareTextPage',
  components: { ShowMarkdown, ShowHtml, PageHeader, EmptyState, AppDialog },
  data () {
    return {
      item: {
        data: '',
        editType: 0
      },
      userSeeKey: '',
      showShareDialog: false,
      loadState: 'loading',
      errorMessage: '链接可能已过期，或分享者已取消分享。',
      passwordError: '',
      verifying: false,
      editKey: 0
    }
  },
  computed: {
    chips () {
      const result = []
      if (this.item.createTime) {
        result.push({ icon: 'mdi-clock-outline', text: formatDateTime(this.item.createTime) })
      }
      result.push({
        icon: this.item.editType == 1 ? 'mdi-format-text' : 'mdi-language-markdown',
        text: this.item.editType == 1 ? '富文本' : 'Markdown',
        color: 'secondary'
      })
      if (this.item.haveUserSeeKey) {
        result.push({ icon: 'mdi-lock-outline', text: '已加密', color: 'warning' })
      }
      return result
    }
  },
  created () {
    this.getShare()
  },
  methods: {
    goHome () {
      this.$router.push('/')
    },

    getShare () {
      this.loadState = 'loading'
      this.httpGet(`/public/share/check?id=${this.$route.params.id}`, (json) => {
        if (json.status !== 200 || !json.data) {
          // 无法访问的分享（不存在 / 已被取消）
          this.loadState = 'error'
          this.errorMessage = friendlyError(json.message, '链接可能已过期，或分享者已取消分享。')
          return
        }

        if (json.data) {
          // 需要密码：保持骨架屏，弹窗输入后加载正文
          this.showShareDialog = true
          this.loadState = 'loading'
        } else {
          this.getShareData()
        }
      })
    },

    getShareData () {
      this.verifying = true
      this.passwordError = ''
      this.httpPost('/public/share/get', {
        url: this.$route.params.id,
        userSeeKey: this.userSeeKey
      }, (json) => {
        this.verifying = false

        if (json.data) {
          this.item = json.data
          this.editKey++
          this.loadState = 'ready'
          this.showShareDialog = false
          // 等正文渲染完成后再为媒体补上访问口令
          this.$nextTick(() => this.addLinkKey())
        } else {
          if (this.showShareDialog) {
            this.passwordError = friendlyError(json.message, '密码不正确，请重新输入')
          } else {
            this.loadState = 'error'
            this.errorMessage = friendlyError(json.message, '内容加载失败，请稍后重试。')
          }
        }
      })
    },

    /** 为受保护的媒体 / 链接追加访问口令 */
    addLinkKey () {
      const key = encodeURIComponent(this.item.userSeeKey || '')
      const prefix = `${location.origin}/api/upload/file/`
      const append = (element, attribute) => {
        const value = element[attribute]
        if (typeof value === 'string' && value.includes(prefix) && !value.includes('type=inline&key=')) {
          element[attribute] = `${value}?type=inline&key=${key}`
        }
      }

      document.querySelectorAll('video').forEach((el) => append(el, 'src'))
      document.querySelectorAll('img').forEach((el) => append(el, 'src'))
      document.querySelectorAll('a').forEach((el) => append(el, 'href'))
      document.querySelectorAll('source').forEach((el) => append(el, 'src'))
    }
  }
}
</script>

<style scoped>
.share-page {
  max-width: 920px;
}
</style>
