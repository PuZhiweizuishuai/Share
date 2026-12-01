<template>
  <div class="page-shell">
    <PageHeader
      title="AI 助手"
      subtitle="文本生成图片、多语言翻译与摘要提取"
      icon="mdi-robot-outline"
      color="accent"
      :chips="[{ icon: 'mdi-flask-outline', text: '内测功能' }, { icon: 'mdi-key-outline', text: '需要邀请码', color: 'warning' }]"
    ></PageHeader>

    <v-card class="mt-4">
      <v-tabs v-model="tab" color="primary" density="comfortable">
        <v-tab value="image">
          <v-icon icon="mdi-image-outline" start></v-icon>
          文本转图片
        </v-tab>
        <v-tab value="translate">
          <v-icon icon="mdi-translate" start></v-icon>
          翻译
        </v-tab>
        <v-tab value="summary">
          <v-icon icon="mdi-text-short" start></v-icon>
          摘要生成
        </v-tab>
      </v-tabs>

      <v-divider></v-divider>

      <v-window v-model="tab">
        <!-- 文本转图片 -->
        <v-window-item value="image">
          <v-card-text class="pa-4 pa-sm-6">
            <v-textarea
              v-model="inputData.prompt"
              label="提示词 prompt"
              prepend-inner-icon="mdi-text"
              rows="3"
              auto-grow
              placeholder="例如：夕阳下的海边小镇，水彩画风格"
            ></v-textarea>

            <v-expansion-panels class="mt-4" variant="accordion">
              <v-expansion-panel title="高级参数" subtitle="降噪强度与引导比例">
                <v-expansion-panel-text>
                  <div class="text-caption text-medium-emphasis mb-2">
                    降噪强度（strength）：0 ~ 1，越高图像变化越大
                  </div>
                  <v-slider v-model="inputData.strength" :max="1" :min="0" :step="0.05" thumb-label></v-slider>

                  <div class="text-caption text-medium-emphasis mb-2 mt-4">
                    引导比例（guidance）：越高越贴近提示词
                  </div>
                  <v-slider v-model="inputData.guidance" :max="10" :min="0" :step="0.5" thumb-label></v-slider>
                </v-expansion-panel-text>
              </v-expansion-panel>
            </v-expansion-panels>

            <div class="d-flex align-center mt-6">
              <v-spacer></v-spacer>
              <v-btn
                color="primary"
                variant="flat"
                prepend-icon="mdi-image-plus"
                :loading="loading.image"
                :disabled="!inputData.prompt"
                @click="text2Image"
              >
                生成图片
              </v-btn>
            </div>

            <v-alert v-if="error.image" type="error" variant="tonal" density="compact" class="mt-4">
              {{ error.image }}
            </v-alert>

            <div v-if="imgUrl" class="result-panel mt-6">
              <v-img :src="imgUrl" class="result-image" max-height="520" contain></v-img>
            </div>
          </v-card-text>
        </v-window-item>

        <!-- 翻译 -->
        <v-window-item value="translate">
          <v-card-text class="pa-4 pa-sm-6">
            <v-textarea
              v-model="inputData.text"
              label="原文"
              prepend-inner-icon="mdi-text"
              rows="4"
              auto-grow
            ></v-textarea>

            <v-row class="mt-2">
              <v-col cols="12" sm="6">
                <v-select
                  v-model="inputData.sourceLang"
                  :items="languages"
                  label="原语言"
                  prepend-inner-icon="mdi-languages"
                ></v-select>
              </v-col>
              <v-col cols="12" sm="6">
                <v-select
                  v-model="inputData.targetLang"
                  :items="languages"
                  label="目标语言"
                  prepend-inner-icon="mdi-languages"
                ></v-select>
              </v-col>
            </v-row>

            <div class="d-flex align-center mt-2">
              <v-btn variant="text" prepend-icon="mdi-swap-horizontal" @click="swapLang">交换语言</v-btn>
              <v-spacer></v-spacer>
              <v-btn
                color="primary"
                variant="flat"
                prepend-icon="mdi-translate"
                :loading="loading.translate"
                :disabled="!inputData.text"
                @click="fanyiFun"
              >
                翻译
              </v-btn>
            </div>

            <v-alert v-if="error.translate" type="error" variant="tonal" density="compact" class="mt-4">
              {{ error.translate }}
            </v-alert>

            <div v-if="fanyiRes" class="mt-6">
              <div class="d-flex align-center mb-2">
                <span class="text-subtitle-2 font-weight-bold">翻译结果</span>
                <v-spacer></v-spacer>
                <v-btn size="small" variant="text" prepend-icon="mdi-content-copy" @click="copy(fanyiRes)">
                  复制
                </v-btn>
              </div>
              <div class="result-panel">{{ fanyiRes }}</div>
            </div>
          </v-card-text>
        </v-window-item>

        <!-- 摘要 -->
        <v-window-item value="summary">
          <v-card-text class="pa-4 pa-sm-6">
            <v-textarea
              v-model="inputData.inputText"
              label="原文"
              prepend-inner-icon="mdi-text"
              rows="6"
              auto-grow
            ></v-textarea>

            <v-text-field
              v-model="inputData.maxLength"
              class="mt-2"
              type="number"
              label="摘要最大长度"
              prepend-inner-icon="mdi-format-letter-case"
              :max="300"
              :min="20"
              hint="建议 30 ~ 200 字"
              persistent-hint
            ></v-text-field>

            <div class="d-flex align-center mt-6">
              <v-spacer></v-spacer>
              <v-btn
                color="primary"
                variant="flat"
                prepend-icon="mdi-text-short"
                :loading="loading.summary"
                :disabled="!inputData.inputText"
                @click="bartFun"
              >
                生成摘要
              </v-btn>
            </div>

            <v-alert v-if="error.summary" type="error" variant="tonal" density="compact" class="mt-4">
              {{ error.summary }}
            </v-alert>

            <div v-if="bartRes" class="mt-6">
              <div class="d-flex align-center mb-2">
                <span class="text-subtitle-2 font-weight-bold">摘要</span>
                <v-spacer></v-spacer>
                <v-btn size="small" variant="text" prepend-icon="mdi-content-copy" @click="copy(bartRes)">
                  复制
                </v-btn>
              </div>
              <div class="result-panel">{{ bartRes }}</div>
            </div>
          </v-card-text>
        </v-window-item>
      </v-window>
    </v-card>

    <!-- 邀请码 -->
    <AppDialog
      v-model="showAiDialog"
      persistent
      title="请输入邀请码"
      subtitle="AI 功能处于内测阶段，需要邀请码才能使用"
      icon="mdi-ticket-confirmation-outline"
      :max-width="460"
    >
      <v-text-field
        v-model="invitationCode"
        label="邀请码"
        prepend-inner-icon="mdi-key-outline"
        placeholder="请输入邀请码"
        clearable
        :error-messages="inviteError"
        autofocus
        @keyup.enter="getConfigData"
      ></v-text-field>

      <template #actions>
        <v-btn variant="text" to="/">返回首页</v-btn>
        <v-spacer></v-spacer>
        <v-btn color="primary" variant="flat" :loading="loading.config" @click="getConfigData">
          确认
        </v-btn>
      </template>
    </AppDialog>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import PageHeader from '@/components/ui/page-header.vue'
import AppDialog from '@/components/ui/app-dialog.vue'
import { languages } from '@/utils/languages'
import { copyText } from '@/utils/clipboard'

export default {
  name: 'AiPage',
  components: { PageHeader, AppDialog },
  data () {
    return {
      invitationCode: '',
      inviteError: '',
      showAiDialog: false,
      tab: 'image',
      languages,
      inputData: {
        prompt: '',
        strength: 1,
        guidance: 7.5,
        text: '',
        sourceLang: 'auto',
        targetLang: 'zh',
        inputText: '',
        maxLength: 50,
        secretKey: ''
      },
      serverApi: {
        text2Image: '',
        fanyi: '',
        bart: '',
        secretKey: ''
      },
      imgUrl: '',
      fanyiRes: '',
      bartRes: '',
      loading: {
        config: false,
        image: false,
        translate: false,
        summary: false
      },
      error: {
        image: '',
        translate: '',
        summary: ''
      },
      snackbar: false,
      snackbarColor: 'success',
      message: ''
    }
  },
  created () {
    this.checkPower()
  },
  beforeUnmount () {
    if (this.imgUrl) {
      URL.revokeObjectURL(this.imgUrl)
    }
  },
  methods: {
    toast (message, color = 'success') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    async copy (text) {
      const ok = await copyText(text)
      this.toast(ok ? '已复制到剪贴板' : '复制失败，请手动选择复制', ok ? 'success' : 'error')
    },

    checkPower () {
      this.httpGet('/ai/check', (json) => {
        if (json.data) {
          this.getConfigData()
        } else {
          this.showAiDialog = true
        }
      })
    },

    getConfigData () {
      this.loading.config = true
      this.inviteError = ''
      this.httpPost('/ai/config', { invitationCode: this.invitationCode }, (json) => {
        this.loading.config = false

        if (json.status !== 200 || !json.data) {
          this.inviteError = json.message || '邀请码无效，请检查后重试'
          return
        }

        try {
          this.serverApi = JSON.parse(json.data.configMessage || '{}')
        } catch (e) {
          this.inviteError = 'AI 配置解析失败，请联系管理员'
          return
        }

        this.inputData.secretKey = this.serverApi.secretKey || ''
        this.showAiDialog = false
        this.toast('AI 功能已解锁')
      })
    },

    serviceUrl (key, name) {
      const url = (this.serverApi[key] || '').trim()
      if (!url) {
        this.error[this.tab === 'image' ? 'image' : (this.tab === 'translate' ? 'translate' : 'summary')] = `${name}服务未配置，请联系管理员`
        return ''
      }
      return url
    },

    async postJSON (url, payload) {
      const response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=UTF-8' },
        body: JSON.stringify(payload)
      })
      if (!response.ok) {
        throw new Error(`服务响应异常（HTTP ${response.status}）`)
      }
      return response
    },

    async text2Image () {
      this.error.image = ''
      const url = this.serviceUrl('text2Image', '图片生成')
      if (!url) {
        return
      }

      this.loading.image = true
      try {
        const response = await this.postJSON(url, this.inputData)
        const blob = await response.blob()

        if (this.imgUrl) {
          URL.revokeObjectURL(this.imgUrl)
        }
        this.imgUrl = URL.createObjectURL(blob)
      } catch (e) {
        this.error.image = e.message || '生成失败，请稍后重试'
      } finally {
        this.loading.image = false
      }
    },

    async fanyiFun () {
      this.error.translate = ''
      const url = this.serviceUrl('fanyi', '翻译')
      if (!url) {
        return
      }

      this.loading.translate = true
      try {
        const response = await this.postJSON(url, this.inputData)
        const json = await response.json()
        this.fanyiRes = json?.response?.translated_text || ''
        if (!this.fanyiRes) {
          this.error.translate = '翻译服务未返回结果'
        }
      } catch (e) {
        this.error.translate = e.message || '翻译失败，请稍后重试'
      } finally {
        this.loading.translate = false
      }
    },

    async bartFun () {
      this.error.summary = ''
      const url = this.serviceUrl('bart', '摘要')
      if (!url) {
        return
      }

      this.loading.summary = true
      try {
        const response = await this.postJSON(url, this.inputData)
        const json = await response.json()
        this.bartRes = json?.summary || ''
        if (!this.bartRes) {
          this.error.summary = '摘要服务未返回结果'
        }
      } catch (e) {
        this.error.summary = e.message || '生成失败，请稍后重试'
      } finally {
        this.loading.summary = false
      }
    },

    swapLang () {
      if (this.inputData.sourceLang === 'auto') {
        this.toast('原语言为自动识别时无法交换', 'warning')
        return
      }
      const source = this.inputData.sourceLang
      this.inputData.sourceLang = this.inputData.targetLang
      this.inputData.targetLang = source
    }
  }
}
</script>

<style scoped>
.result-panel {
  padding: 16px;
  border-radius: 12px;
  background: rgba(var(--v-theme-surface-variant), 0.5);
  font-size: 14px;
  line-height: 1.85;
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 420px;
  overflow-y: auto;
}

.result-image {
  border-radius: 12px;
  overflow: hidden;
}
</style>
