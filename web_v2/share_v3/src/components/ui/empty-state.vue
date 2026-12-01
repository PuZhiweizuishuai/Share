<template>
  <v-sheet class="empty-state" border>
    <v-avatar :color="color" variant="tonal" size="64">
      <v-icon :icon="icon" size="32"></v-icon>
    </v-avatar>

    <p class="text-subtitle-1 font-weight-medium mt-4 mb-1">{{ title }}</p>
    <p v-if="subtitle" class="text-body-2 text-medium-emphasis mb-0 empty-state__subtitle">
      {{ subtitle }}
    </p>

    <div v-if="$slots.default" class="mt-4">
      <slot></slot>
    </div>
  </v-sheet>
</template>

<script>
export default {
  name: 'EmptyState',
  props: {
    title: {
      type: String,
      default: '暂无数据'
    },
    subtitle: {
      type: String,
      default: ''
    },
    icon: {
      type: String,
      default: 'mdi-inbox-outline'
    },
    color: {
      type: String,
      default: 'primary'
    }
  }
}
</script>

<style scoped>
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 56px 24px;
  border-style: dashed !important;
  border-color: rgba(0, 0, 0, 0.12) !important;
  background: rgba(var(--v-theme-surface), 0.6) !important;
}

.empty-state__subtitle {
  max-width: 460px;
  line-height: 1.7;
}

@media (max-width: 600px) {
  .empty-state {
    padding: 40px 16px;
  }
}
</style>
