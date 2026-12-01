<template>
  <div class="page-shell page-narrow">
    <PageHeader
      title="二维码生成"
      subtitle="把链接或一段文字生成二维码，方便扫码分享"
      icon="mdi-qrcode"
      :chips="[{ icon: 'mdi-cellphone-link', text: '扫码即可查看' }]"
    ></PageHeader>

    <v-row class="mt-1">
      <v-col cols="12" md="6">
        <v-card class="fill-height">
          <v-card-item>
            <v-card-title class="text-subtitle-1 font-weight-bold">内容</v-card-title>
            <v-card-subtitle class="text-body-2">支持网址、文本、密码等</v-card-subtitle>
          </v-card-item>

          <v-card-text>
            <v-textarea
              v-model="text"
              label="请输入文字内容"
              prepend-inner-icon="mdi-text"
              rows="5"
              auto-grow
              counter
              :maxlength="1000"
              @keydown.ctrl.enter="createCode"
            ></v-textarea>

            <v-select
              v-model="size"
              class="mt-3"
              :items="sizeOptions"
              label="二维码尺寸"
              prepend-inner-icon="mdi-resize"
            ></v-select>
          </v-card-text>

          <v-divider></v-divider>

          <v-card-actions class="pa-4">
            <v-btn
              color="primary"
              variant="flat"
              prepend-icon="mdi-qrcode-scan"
              :loading="generating"
              :disabled="!text.trim()"
              @click="createCode"
            >
              生成二维码
            </v-btn>
            <v-spacer></v-spacer>
            <v-btn variant="text" prepend-icon="mdi-broom" @click="reset">清空</v-btn>
          </v-card-actions>
        </v-card>
      </v-col>

      <v-col cols="12" md="6">
        <v-card class="fill-height">
          <v-card-item>
            <v-card-title class="text-subtitle-1 font-weight-bold">二维码</v-card-title>
            <v-card-subtitle class="text-body-2">用手机相机或微信扫一扫</v-card-subtitle>
          </v-card-item>

          <v-card-text>
            <div v-if="qrUrl" class="qr-box">
              <img :src="qrUrl" alt="二维码" class="qr-image" />
            </div>
            <div v-else class="qr-empty">
              <v-icon icon="mdi-qrcode-remove" size="56" class="text-medium-emphasis"></v-icon>
              <p class="text-body-2 text-medium-emphasis mt-3 mb-0">
                输入内容后点击「生成二维码」
              </p>
            </div>
          </v-card-text>

          <v-divider v-if="qrUrl"></v-divider>

          <v-card-actions v-if="qrUrl" class="pa-4">
            <v-spacer></v-spacer>
            <v-btn
              variant="tonal"
              color="primary"
              prepend-icon="mdi-download"
              :href="qrUrl"
              :download="`qrcode-${Date.now()}.png`"
            >
              下载图片
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-col>
    </v-row>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import QRCode from 'qrcode'
import PageHeader from '@/components/ui/page-header.vue'

export default {
  name: 'QrCodePage',
  components: { PageHeader },
  data () {
    return {
      text: '',
      size: 320,
      sizeOptions: [
        { title: '小（240px）', value: 240 },
        { title: '中（320px）', value: 320 },
        { title: '大（480px）', value: 480 }
      ],
      qrUrl: '',
      generating: false,
      snackbar: false,
      snackbarColor: 'error',
      message: ''
    }
  },
  methods: {
    toast (message, color = 'error') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    async createCode () {
      const content = this.text.trim()
      if (!content) {
        this.toast('请输入需要生成二维码的内容', 'warning')
        return
      }

      this.generating = true
      try {
        this.qrUrl = await QRCode.toDataURL(content, {
          errorCorrectionLevel: 'H',
          width: this.size,
          margin: 2,
          color: {
            dark: '#1A1A1A',
            light: '#FFFFFF'
          }
        })
      } catch (e) {
        this.toast('生成失败，内容可能过长')
      } finally {
        this.generating = false
      }
    },

    reset () {
      this.text = ''
      this.qrUrl = ''
    }
  }
}
</script>

<style scoped>
.page-narrow {
  max-width: 1000px;
}

.qr-box {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
}

.qr-image {
  width: 100%;
  max-width: 320px;
  height: auto;
  image-rendering: pixelated;
}

.qr-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 48px 16px;
  border: 1.5px dashed rgba(var(--v-border-color), var(--v-border-opacity));
  border-radius: 12px;
  background: rgba(var(--v-theme-surface-variant), 0.4);
}
</style>
