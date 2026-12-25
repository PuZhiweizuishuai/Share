<template>
  <div class="page-shell">
    <PageHeader
      title="关于分享点啥"
      subtitle="一个轻量的文本与文件分享工具"
      icon="mdi-information-outline"
      :chips="[{ icon: 'mdi-code-tags', text: '开源项目' }]"
    >
        <v-img
          src="/favicon.png"
          alt="发起分享示意图"
          max-height="150"
          contain
        ></v-img>
  
    </PageHeader>

    <v-card class="mt-4">
      <v-card-item>
        <template #prepend>
          <v-avatar color="primary" variant="tonal" rounded="lg" size="40">
            <v-icon icon="mdi-source-repository"></v-icon>
          </v-avatar>
        </template>
        <v-card-title class="text-subtitle-1 font-weight-bold">源码获取</v-card-title>
        <v-card-subtitle class="text-body-2">欢迎提交 Issue 或 PR</v-card-subtitle>
      </v-card-item>

      <v-list>
        <v-list-item
          href="https://github.com/PuZhiweizuishuai/Share"
          target="_blank"
          rel="noopener noreferrer"
          prepend-icon="mdi-github"
        >
          <v-list-item-title>GitHub</v-list-item-title>
          <v-list-item-subtitle>PuZhiweizuishuai / Share</v-list-item-subtitle>
        </v-list-item>
        <v-list-item
          href="https://gitee.com/puzhiweizuishuai/Share"
          target="_blank"
          rel="noopener noreferrer"
          prepend-icon="mdi-git"
        >
          <v-list-item-title>Gitee</v-list-item-title>
          <v-list-item-subtitle>puzhiweizuishuai / Share</v-list-item-subtitle>
        </v-list-item>
      </v-list>
    </v-card>

    <v-card class="mt-4">
      <v-card-item>
        <template #prepend>
          <v-avatar color="secondary" variant="tonal" rounded="lg" size="40">
            <v-icon icon="mdi-help-circle-outline"></v-icon>
          </v-avatar>
        </template>
        <v-card-title class="text-subtitle-1 font-weight-bold">使用说明</v-card-title>
      </v-card-item>

      <v-card-text class="text-body-2">
        <v-alert type="info" variant="tonal" density="compact" class="mb-4">
          如果在文件管理中点击文件后出现乱码，说明该文件不支持在线预览，请点击下载后再查看。
        </v-alert>

        <p class="mb-2">发起分享：</p>
        <v-img
          src="/help.jpg"
          alt="发起分享示意图"
          class="help-image"
          max-height="360"
          contain
        ></v-img>
      </v-card-text>
    </v-card>

    <v-card class="mt-4">
      <v-card-item>
        <template #prepend>
          <v-avatar color="warning" variant="tonal" rounded="lg" size="40">
            <v-icon icon="mdi-history"></v-icon>
          </v-avatar>
        </template>
        <v-card-title class="text-subtitle-1 font-weight-bold">历史版本</v-card-title>
        <v-card-subtitle class="text-body-2">旧版本仅保留查阅，不再维护</v-card-subtitle>
      </v-card-item>

      <v-list>
        <v-list-item href="/v2/index.html" target="_blank" rel="noopener noreferrer">
          <v-list-item-title>V2 · 基于 Vue2 + Vuetify2</v-list-item-title>
          <v-list-item-subtitle>2024-05-09 因 Vue2 停止维护而弃用</v-list-item-subtitle>
        </v-list-item>
        <v-list-item href="/v1/index.html" target="_blank" rel="noopener noreferrer">
          <v-list-item-title>V1 · 基于 Ant Design Vue</v-list-item-title>
          <v-list-item-subtitle>移动端支持不佳，已弃用</v-list-item-subtitle>
        </v-list-item>
      </v-list>
    </v-card>
  </div>
</template>

<script>
import PageHeader from '@/components/ui/page-header.vue'

export default {
  name: 'AboutPage',
  components: { PageHeader }
}
</script>

<style scoped>
.help-image {
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
}
</style>
