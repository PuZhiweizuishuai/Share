<template>
  <AppDialog
    :model-value="modelValue"
    :title="title"
    :subtitle="subtitle"
    :icon="icon"
    :tone="tone"
    :max-width="maxWidth"
    :persistent="loading"
    @update:model-value="emitModel"
  >
    <p v-if="message" class="text-body-2 text-medium-emphasis mb-0">
      {{ message }}
    </p>
    <slot></slot>

    <template #actions>
      <v-spacer></v-spacer>
      <v-btn variant="text" :disabled="loading" @click="cancel">
        {{ cancelText }}
      </v-btn>
      <v-btn :color="tone" variant="flat" :loading="loading" @click="$emit('confirm')">
        {{ confirmText }}
      </v-btn>
    </template>
  </AppDialog>
</template>

<script>
import AppDialog from './app-dialog.vue'

export default {
  name: 'ConfirmDialog',
  components: { AppDialog },
  props: {
    modelValue: {
      type: Boolean,
      default: false
    },
    title: {
      type: String,
      default: '确认操作'
    },
    subtitle: {
      type: String,
      default: ''
    },
    message: {
      type: String,
      default: ''
    },
    icon: {
      type: String,
      default: 'mdi-alert-circle-outline'
    },
    tone: {
      type: String,
      default: 'error'
    },
    confirmText: {
      type: String,
      default: '确认'
    },
    cancelText: {
      type: String,
      default: '取消'
    },
    loading: {
      type: Boolean,
      default: false
    },
    maxWidth: {
      type: [String, Number],
      default: 440
    }
  },
  emits: ['update:modelValue', 'confirm', 'cancel'],
  methods: {
    emitModel (value) {
      this.$emit('update:modelValue', value)
    },
    cancel () {
      this.$emit('cancel')
      this.$emit('update:modelValue', false)
    }
  }
}
</script>
