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
    padding: 14px;
    gap: 12px;
  }

  .page-header__icon {
    width: 44px !important;
    height: 44px !important;
  }

  .page-header__actions {
    width: 100%;
    justify-content: flex-end;
  }
}
</style>
