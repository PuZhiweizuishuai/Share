<template>
  <v-dialog
    :model-value="modelValue"
    :max-width="maxWidth"
    :persistent="persistent"
    scrollable
    @update:model-value="emitModel"
  >
    <v-card>
      <v-card-item class="pt-4 pb-2">
        <template v-if="icon" #prepend>
          <v-avatar :color="tone" variant="tonal" rounded="lg" size="44" class="mr-1">
            <v-icon :icon="icon"></v-icon>
          </v-avatar>
        </template>

        <v-card-title class="text-subtitle-1 font-weight-bold">
          {{ title }}
        </v-card-title>
        <v-card-subtitle v-if="subtitle" class="text-body-2 text-medium-emphasis">
          {{ subtitle }}
        </v-card-subtitle>
      </v-card-item>

      <v-card-text>
        <slot></slot>
      </v-card-text>

      <v-card-actions v-if="$slots.actions" class="px-4 pb-4 pt-0">
        <slot name="actions"></slot>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script>
export default {
  name: 'AppDialog',
  props: {
    modelValue: {
      type: Boolean,
      default: false
    },
    title: {
      type: String,
      default: ''
    },
    subtitle: {
      type: String,
      default: ''
    },
    icon: {
      type: String,
      default: ''
    },
    tone: {
      type: String,
      default: 'primary'
    },
    maxWidth: {
      type: [String, Number],
      default: 460
    },
    persistent: {
      type: Boolean,
      default: false
    }
  },
  emits: ['update:modelValue'],
  methods: {
    emitModel (value) {
      this.$emit('update:modelValue', value)
    }
  }
}
</script>
