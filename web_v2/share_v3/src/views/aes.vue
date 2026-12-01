<template>
  <div class="page-shell">
    <PageHeader
      title="AES 加密 / 解密"
      subtitle="使用同一密钥加密文本，或解密此前生成的密文"
      icon="mdi-lock-outline"
      :chips="[{ icon: 'mdi-shield-check-outline', text: 'AES 对称加密' }]"
    ></PageHeader>

    <v-card class="mt-4">
      <v-card-item>
        <v-card-title class="text-subtitle-1 font-weight-bold">文本</v-card-title>
        <v-card-subtitle class="text-body-2">输入原文进行加密，或粘贴密文进行解密</v-card-subtitle>
      </v-card-item>

      <v-card-text>
        <v-textarea
          v-model="text"
          label="原文或密文"
          prepend-inner-icon="mdi-text"
          rows="4"
          auto-grow
          clearable
          counter
          :maxlength="20000"
        ></v-textarea>

        <v-row class="mt-2">
          <v-col cols="12" md="6">
            <v-text-field
              v-model="password"
              label="密钥"
              prepend-inner-icon="mdi-key"
              :type="showPassword ? 'text' : 'password'"
              :append-inner-icon="showPassword ? 'mdi-eye-off-outline' : 'mdi-eye-outline'"
              clearable
              @click:append-inner="showPassword = !showPassword"
            ></v-text-field>
          </v-col>
        </v-row>

        <v-alert v-if="errorMessage" type="error" variant="tonal" density="compact" class="mt-4">
          {{ errorMessage }}
        </v-alert>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="pa-4">
        <v-btn
          variant="tonal"
          color="secondary"
          prepend-icon="mdi-lock-open-variant-outline"
          :disabled="!canRun"
          @click="decode"
        >
          解密
        </v-btn>
        <v-btn
          color="primary"
          variant="flat"
          prepend-icon="mdi-lock"
          :disabled="!canRun"
          @click="encode"
        >
          加密
        </v-btn>
        <v-spacer></v-spacer>
        <v-btn variant="text" prepend-icon="mdi-broom" @click="reset">清空</v-btn>
      </v-card-actions>
    </v-card>

    <v-card v-if="resultText" class="mt-4">
      <v-card-item>
        <template #prepend>
          <v-avatar color="success" variant="tonal" rounded="lg" size="40">
            <v-icon icon="mdi-text-box-check-outline"></v-icon>
          </v-avatar>
        </template>
        <v-card-title class="text-subtitle-1 font-weight-bold">结果</v-card-title>
        <v-card-subtitle class="text-body-2">{{ resultMode === 'encode' ? '加密后的密文' : '解密后的原文' }}</v-card-subtitle>
      </v-card-item>

      <v-card-text>
        <div class="result-text">{{ resultText }}</div>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="pa-4">
        <v-spacer></v-spacer>
        <v-btn variant="tonal" color="primary" prepend-icon="mdi-content-copy" @click="copyResult">
          复制结果
        </v-btn>
      </v-card-actions>
    </v-card>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import CryptoJS from 'crypto-js'
import PageHeader from '@/components/ui/page-header.vue'
import { copyText } from '@/utils/clipboard'

export default {
  name: 'AesPage',
  components: { PageHeader },
  data () {
    return {
      text: '',
      password: '',
      resultText: '',
      resultMode: 'encode',
      showPassword: false,
      errorMessage: '',
      snackbar: false,
      snackbarColor: 'success',
      message: ''
    }
  },
  computed: {
    canRun () {
      return Boolean(this.text && this.password)
    }
  },
  methods: {
    toast (message, color = 'success') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    encode () {
      this.errorMessage = ''
      if (!this.canRun) {
        this.errorMessage = '请填写需要加密的文本和密钥'
        return
      }

      try {
        this.resultText = CryptoJS.AES.encrypt(this.text, this.password).toString()
        this.resultMode = 'encode'
        this.toast('加密完成')
      } catch (e) {
        this.errorMessage = '加密失败，请检查输入内容'
      }
    },

    decode () {
      this.errorMessage = ''
      if (!this.canRun) {
        this.errorMessage = '请填写需要解密的密文和密钥'
        return
      }

      try {
        const bytes = CryptoJS.AES.decrypt(this.text, this.password)
        const original = bytes.toString(CryptoJS.enc.Utf8)

        if (!original) {
          this.resultText = ''
          this.errorMessage = '解密失败：密钥不正确，或内容不是有效的密文'
          return
        }

        this.resultText = original
        this.resultMode = 'decode'
        this.toast('解密完成')
      } catch (e) {
        this.resultText = ''
        this.errorMessage = '解密失败：密钥不正确，或内容不是有效的密文'
      }
    },

    async copyResult () {
      const ok = await copyText(this.resultText)
      this.toast(ok ? '已复制到剪贴板' : '复制失败，请手动选择复制', ok ? 'success' : 'error')
    },

    reset () {
      this.text = ''
      this.password = ''
      this.resultText = ''
      this.errorMessage = ''
    }
  }
}
</script>

<style scoped>
.result-text {
  padding: 14px;
  border-radius: 12px;
  background: rgba(var(--v-theme-surface-variant), 0.6);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 13px;
  line-height: 1.8;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 320px;
  overflow-y: auto;
}
</style>
