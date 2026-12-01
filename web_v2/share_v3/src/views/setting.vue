<template>
  <div class="page-shell">
    <PageHeader
      title="偏好设置"
      subtitle="选择默认的编辑方式，设置完成后刷新页面生效"
      icon="mdi-cog-outline"
    ></PageHeader>

    <v-card class="mt-4">
      <v-card-item>
        <template #prepend>
          <v-avatar color="primary" variant="tonal" rounded="lg" size="40">
            <v-icon icon="mdi-file-edit-outline"></v-icon>
          </v-avatar>
        </template>
        <v-card-title class="text-subtitle-1 font-weight-bold">默认编辑器</v-card-title>
        <v-card-subtitle class="text-body-2">新建分享时使用的编辑方式</v-card-subtitle>
      </v-card-item>

      <v-card-text>
        <v-alert type="warning" variant="tonal" density="compact" class="mb-4">
          wangEditor（HTML）编辑器的上传功能目前还不够完善，建议优先使用 Vditor（Markdown）。
        </v-alert>

        <v-row>
          <v-col cols="12" md="6">
            <v-select
              v-model="editType"
              :items="items"
              item-title="text"
              item-value="value"
              label="编辑器"
              prepend-inner-icon="mdi-file-edit-outline"
            ></v-select>
          </v-col>
        </v-row>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="pa-4">
        <v-spacer></v-spacer>
        <v-btn
          color="primary"
          variant="flat"
          prepend-icon="mdi-content-save-outline"
          :loading="saving"
          @click="saveSetting"
        >
          保存设置
        </v-btn>
      </v-card-actions>
    </v-card>

    <v-snackbar v-model="snackbar" :color="snackbarColor">
      {{ message }}
    </v-snackbar>
  </div>
</template>

<script>
import PageHeader from '@/components/ui/page-header.vue'

export default {
  name: 'SettingPage',
  components: { PageHeader },
  data () {
    return {
      editType: 0,
      fileMax: 0,
      saving: false,
      snackbar: false,
      snackbarColor: 'success',
      message: '',
      items: [
        { text: 'Vditor（Markdown）', value: 0 },
        { text: 'wangEditor（HTML）', value: 1 }
      ]
    }
  },
  created () {
    this.getConfig()
  },
  methods: {
    toast (message, color = 'success') {
      this.message = message
      this.snackbarColor = color
      this.snackbar = true
    },

    getConfig () {
      this.httpGet('/upload/disk', (json) => {
        if (json.status !== 200 || !json.data) {
          this.toast(json.message || '设置加载失败', 'error')
          return
        }
        this.fileMax = json.data.uploadFileMax
        this.editType = json.data.editType === 1 ? 1 : 0
      })
    },

    saveSetting () {
      this.saving = true
      this.httpPost('/upload/setting/filemax?type=setting', {
        uploadFileMax: this.fileMax,
        editType: this.editType
      }, (json) => {
        this.saving = false
        this.toast(
          json.status === 200 ? '设置已保存，刷新页面后生效' : (json.message || '保存失败'),
          json.status === 200 ? 'success' : 'error'
        )
      })
    }
  }
}
</script>
