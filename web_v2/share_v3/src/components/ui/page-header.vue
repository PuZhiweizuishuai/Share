<template>
  <v-card class="page-header" variant="flat" border>
    <div class="page-header__inner">
      <v-avatar
        v-if="icon"
        :color="color"
        variant="tonal"
        rounded="lg"
        size="52"
        class="page-header__icon"
      >
        <v-icon :icon="icon" size="26"></v-icon>
      </v-avatar>

      <div class="page-header__body">
        <div class="d-flex align-center flex-wrap ga-2">
          <h1 class="text-h6 font-weight-bold text-high-emphasis page-header__title">
            {{ title }}
          </h1>
          <slot name="badges"></slot>
        </div>

        <p v-if="subtitle" class="text-body-2 text-medium-emphasis mt-1 mb-0">
          {{ subtitle }}
        </p>

        <div v-if="chips.length > 0 || $slots.meta" class="page-header__meta">
          <v-chip
            v-for="chip in chips"
            :key="chip.text"
            :prepend-icon="chip.icon"
            :color="chip.color || 'primary'"
            size="small"
            variant="tonal"
          >
            {{ chip.text }}
          </v-chip>
          <slot name="meta"></slot>
        </div>
      </div>

      <div v-if="$slots.actions" class="page-header__actions">
        <slot name="actions"></slot>
      </div>
    </div>

    <slot></slot>
  </v-card>
</template>

<script>
export default {
  name: 'PageHeader',
  props: {
    title: {
      type: String,
      required: true
    },
    subtitle: {
      type: String,
      default: ''
    },
    icon: {
      type: String,
      default: ''
    },
    color: {
      type: String,
      default: 'primary'
    },
    chips: {
      type: Array,
      default: () => []
    }
  }
}
</script>

<style scoped>
.page-header__inner {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  padding: 16px;
  flex-wrap: wrap;
}

.page-header__icon {
  flex-shrink: 0;
}

.page-header__body {
  flex: 1 1 260px;
  min-width: 0;
}

.page-header__title {
  line-height: 1.4;
  word-break: break-word;
}

.page-header__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.page-header__actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

@media (max-width: 600px) {
  .page-header__inner {
    padding: 12px;
    gap: 10px;
  }

  .page-header__icon {
    width: 40px !important;
    height: 40px !important;
  }

  .page-header__icon :deep(.v-icon) {
    font-size: 20px;
  }

  .page-header__body {
    flex-basis: 180px;
  }

  .page-header__title {
    font-size: 1.05rem;
  }

  .page-header__meta {
    gap: 6px;
    margin-top: 8px;
  }

  /* 操作区独占一行：允许换行、左对齐，避免与标题区互相挤压 */
  .page-header__actions {
    width: 100%;
    flex-wrap: wrap;
    justify-content: flex-start;
    gap: 8px;
    padding-top: 10px;
    /* 主题蓝的低透明度浅 tint，替代生硬的黑色分隔线 */
    border-top: 1px solid rgba(var(--v-theme-primary), 0.16);
  }

  /* v-switch 根节点默认 flex:1 会撑满剩余空间挤走按钮，这里改为按内容收缩 */
  .page-header__actions :deep(.v-input) {
    flex: 0 0 auto;
  }

  .page-header__actions :deep(.v-btn) {
    height: 34px;
    padding-inline: 10px;
  }

  .page-header__actions :deep(.v-label) {
    font-size: 0.8125rem;
  }
}
</style>
