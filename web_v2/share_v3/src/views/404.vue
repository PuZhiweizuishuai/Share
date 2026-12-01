<template>
  <div class="page-shell not-found">
    <v-sheet class="not-found__card" border>
      <div class="not-found__code">404</div>
      <v-avatar color="primary" variant="tonal" size="72" class="mt-2">
        <v-icon icon="mdi-map-search-outline" size="36"></v-icon>
      </v-avatar>
      <h1 class="text-h6 font-weight-bold mt-4">页面走丢了</h1>
      <p class="text-body-2 text-medium-emphasis mt-2 mb-0">
        你访问的地址不存在，或者已经被移动到其他位置。
      </p>

      <div class="d-flex flex-wrap justify-center ga-3 mt-6">
        <v-btn color="primary" variant="flat" prepend-icon="mdi-home-outline" to="/">
          返回首页
        </v-btn>
        <v-btn variant="tonal" prepend-icon="mdi-arrow-left" @click="goBack">
          返回上一页
        </v-btn>
      </div>
    </v-sheet>
  </div>
</template>

<script>
export default {
  name: 'NotFoundPage',
  methods: {
    goBack () {
      if (window.history.length > 1) {
        this.$router.back()
      } else {
        this.$router.push('/')
      }
    }
  }
}
</script>

<style scoped>
.not-found {
  display: flex;
  justify-content: center;
}

.not-found__card {
  width: 100%;
  max-width: 620px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 48px 24px;
  position: relative;
  overflow: hidden;
  border-style: dashed !important;
}

.not-found__code {
  position: absolute;
  top: 8px;
  right: 20px;
  font-size: 96px;
  font-weight: 800;
  line-height: 1;
  color: rgba(var(--v-theme-primary), 0.08);
  user-select: none;
}
</style>
