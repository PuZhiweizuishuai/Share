<template>
  <div class="page-shell share-page">
    <!-- 加载中 -->
    <div v-if="loadState === 'loading'">
      <v-skeleton-loader type="list-item-avatar-three-line" class="mb-4"></v-skeleton-loader>
      <v-skeleton-loader type="image"></v-skeleton-loader>
    </div>

    <!-- 加载失败 -->
    <EmptyState
      v-else-if="loadState === 'error'"
      icon="mdi-link-off"
      title="这个文件分享不存在或已失效"
      :subtitle="errorMessage"
    >
      <v-btn color="primary" variant="flat" prepend-icon="mdi-home-outline" to="/">返回首页</v-btn>
    </EmptyState>

    <template v-else>
      <PageHeader
        :title="item.uploadFilename"
        subtitle="好友分享给你的文件"
        :icon="fileMeta(item.uploadFilename).icon"
        :chips="chips"
      ></PageHeader>

      <v-card class="mt-4">
        <v-card-text class="pa-4 pa-sm-6">
          <!-- 图片 -->
          <v-img
            v-if="previewType === 'image'"
            class="preview-media"
            :src="previewUrl"
            max-height="640"
            contain
          >
            <template #placeholder>
              <div class="d-flex align-center justify-center fill-height">
                <v-progress-circular indeterminate color="primary"></v-progress-circular>
              </div>
            </template>
          </v-img>

          <!-- 视频 -->
          <div v-else-if="previewType === 'video'" class="preview-media">
            <VideoPlayer :video="item"></VideoPlayer>
          </div>

          <!-- 音乐 -->
          <div v-else-if="previewType === 'audio'" class="preview-media">
            <Voice :voice="item"></Voice>
          </div>

          <!-- 不支持预览 -->
          <div v-else class="no-preview">
            <v-avatar size="64" color="primary" variant="tonal">
              <v-icon :icon="fileMeta(item.uploadFilename).icon" size="32"></v-icon>
            </v-avatar>
            <p class="text-subtitle-1 font-weight-medium mt-4 mb-1">该文件类型暂不支持在线预览</p>
            <p class="text-body-2 text-medium-emphasis mb-0">
              点击下方下载按钮，保存到本地后查看
            </p>
          </div>
        </v-card-text>

        <v-divider></v-divider>

        <v-card-actions class="pa-4">
          <v-spacer></v-spacer>
          <v-btn
            color="primary"
            variant="flat"
            size="large"
            rounded="lg"
            prepend-icon="mdi-download"
            target="_blank"
            rel="noopener noreferrer"
            :href="attachmentUrl"
          >
            下载文件
          </v-btn>
          <v-spacer></v-spacer>
        </v-card-actions>
      </v-card>
    </template>

    <!-- 访问密码 -->
    <AppDialog
      v-model="showShareDialog"
      persistent
      title="这份分享设置了密码"
      subtitle="请输入访问密码后查看文件"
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
import VideoPlayer from '@/components/play/player.vue'
import Voice from '@/components/play/voice.vue'
import PageHeader from '@/components/ui/page-header.vue'
import EmptyState from '@/components/ui/empty-state.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import { formatDateTime, formatSize, fileMeta, fileType, friendlyError } from '@/utils/format'

export default {
  name: 'ShareFilePage',
  components: { VideoPlayer, Voice, PageHeader, EmptyState, AppDialog },
  data () {
    return {
      item: {
        path: '',
        uploadFilename: '',
        userSeeKey: ''
      },
      userSeeKey: '',
      showShareDialog: false,
      loadState: 'loading',
      errorMessage: '链接可能已过期，或分享者已取消分享。',
      passwordError: '',
      verifying: false
    }
  },
  computed: {
    previewType () {
      return fileType(this.item.uploadFilename || this.item.path)
    },
    previewUrl () {
      return `${this.item.path}?filename=${encodeURIComponent(this.item.uploadFilename)}&type=inline&key=${encodeURIComponent(this.item.userSeeKey || '')}`
    },
    attachmentUrl () {
      return `${this.item.path}?filename=${encodeURIComponent(this.item.uploadFilename)}&type=attachment&key=${encodeURIComponent(this.item.userSeeKey || '')}`
    },
    chips () {
      const result = []
      if (this.item.size) {
        result.push({ icon: 'mdi-database-outline', text: formatSize(this.item.size) })
      }
      if (this.item.createTime) {
        result.push({ icon: 'mdi-clock-outline', text: formatDateTime(this.item.createTime), color: 'secondary' })
      }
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
    fileMeta,

    goHome () {
      this.$router.push('/')
    },

    getShare () {
      this.loadState = 'loading'
      this.httpGet(`/public/file/check?id=${this.$route.params.id}`, (json) => {
        if (json.status !== 200) {
          this.loadState = 'error'
          this.errorMessage = friendlyError(json.message, '链接可能已过期，或分享者已取消分享。')
          return
        }

        if (json.data) {
          this.showShareDialog = true
        } else {
          this.getShareData()
        }
      })
    },

    getShareData () {
      this.verifying = true
      this.passwordError = ''
      this.httpPost('/public/file/get', {
        url: this.$route.params.id,
        userSeeKey: this.userSeeKey
      }, (json) => {
        this.verifying = false

        if (json.data) {
          this.item = json.data
          this.loadState = 'ready'
          this.showShareDialog = false
        } else if (this.showShareDialog) {
          this.passwordError = friendlyError(json.message, '密码不正确，请重新输入')
        } else {
          this.loadState = 'error'
          this.errorMessage = friendlyError(json.message, '文件加载失败，请稍后重试。')
        }
      })
    }
  }
}
</script>

<style scoped>
.share-page {
  max-width: 920px;
}

.preview-media {
  border-radius: 12px;
  overflow: hidden;
}

.no-preview {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 48px 16px;
}
</style>
