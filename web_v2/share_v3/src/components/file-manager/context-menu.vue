<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="ctx-overlay"
      @click="close"
      @contextmenu.prevent="close"
    >
      <div
        ref="menuEl"
        class="ctx-menu"
        :class="{ 'ctx-menu--ready': ready }"
        :style="{ left: `${pos.left}px`, top: `${pos.top}px` }"
        role="menu"
        @click.stop
        @contextmenu.prevent.stop
      >
        <v-list density="compact" min-width="200" class="py-1">
          <template v-for="(item, i) in items" :key="i">
            <v-divider v-if="item.divider" class="my-1"></v-divider>
            <v-list-item
              v-else
              :prepend-icon="item.icon"
              :base-color="item.color"
              :title="item.title"
              density="compact"
              role="menuitem"
              @click="onSelect(item)"
            ></v-list-item>
          </template>
        </v-list>
      </div>
    </div>
  </Teleport>
</template>

<script>
/**
 * 通用右键上下文菜单：
 * - position 为鼠标视口坐标 [clientX, clientY]，自动夹取到视口内，避免贴边溢出
 * - 点击空白处 / 再次右键 / Esc / 滚动 / 窗口缩放时自动关闭
 * - items: [{ key, title, icon, color }] 或 { divider: true }
 */
export default {
  name: 'ContextMenu',
  props: {
    modelValue: {
      type: Boolean,
      default: false
    },
    position: {
      type: Array,
      default: () => [0, 0]
    },
    items: {
      type: Array,
      default: () => []
    }
  },
  emits: ['update:modelValue', 'select'],
  data () {
    return {
      pos: { left: 0, top: 0 },
      ready: false
    }
  },
  watch: {
    modelValue (val) {
      if (val) {
        this.ready = false
        this.pos = {
          left: Number(this.position[0]) || 0,
          top: Number(this.position[1]) || 0
        }
        this.$nextTick(this.clampPosition)
        window.addEventListener('keydown', this.onKeydown, true)
        window.addEventListener('scroll', this.close, true)
        window.addEventListener('resize', this.close)
        window.addEventListener('blur', this.close)
      } else {
        window.removeEventListener('keydown', this.onKeydown, true)
        window.removeEventListener('scroll', this.close, true)
        window.removeEventListener('resize', this.close)
        window.removeEventListener('blur', this.close)
      }
    }
  },
  beforeUnmount () {
    window.removeEventListener('keydown', this.onKeydown, true)
    window.removeEventListener('scroll', this.close, true)
    window.removeEventListener('resize', this.close)
    window.removeEventListener('blur', this.close)
  },
  methods: {
    clampPosition () {
      const el = this.$refs.menuEl
      if (!el) {
        return
      }
      const margin = 8
      const w = el.offsetWidth
      const h = el.offsetHeight
      let left = this.pos.left
      let top = this.pos.top
      if (left + w + margin > window.innerWidth) {
        left = Math.max(margin, window.innerWidth - w - margin)
      }
      if (top + h + margin > window.innerHeight) {
        top = Math.max(margin, window.innerHeight - h - margin)
      }
      this.pos = { left, top }
      this.ready = true
    },
    onKeydown (e) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        this.close()
      }
    },
    close () {
      this.$emit('update:modelValue', false)
    },
    onSelect (item) {
      this.$emit('select', item.key)
      this.close()
    }
  }
}
</script>

<style scoped>
.ctx-overlay {
  position: fixed;
  inset: 0;
  z-index: 3000;
}

.ctx-menu {
  position: fixed;
  min-width: 200px;
  border-radius: 12px;
  background: rgb(var(--v-theme-surface));
  color: rgba(var(--v-theme-on-surface), 0.87);
  box-shadow: 0 8px 28px rgba(15, 23, 42, 0.18), 0 2px 8px rgba(15, 23, 42, 0.1);
  border: 1px solid rgba(15, 23, 42, 0.08);
  opacity: 0;
  overflow: hidden;
}

.ctx-menu--ready {
  opacity: 1;
  transition: opacity 0.08s ease;
}
</style>