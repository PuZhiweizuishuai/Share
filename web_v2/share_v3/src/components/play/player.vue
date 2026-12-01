<template>
  <div ref="artplayer" class="artplayer-box" />
</template>

<script>
import Artplayer from 'artplayer'

export default {
  name: 'VideoPlayer',
  props: {
    video: {
      type: Object,
      default: () => ({})
    }
  },
  data () {
    return {
      art: null
    }
  },
  mounted () {
    this.init()
  },
  beforeUnmount () {
    this.destroy()
  },
  methods: {
    init () {
      const data = this.video || {}
      if (!this.$refs.artplayer || !data.path) {
        return
      }

      this.art = new Artplayer({
        container: this.$refs.artplayer,
        lang: 'zh-cn',
        screenshot: true,
        setting: true,
        fullscreen: true,
        fullscreenWeb: true,
        pip: true,
        playsInline: true,
        url: `${data.path}?filename=${encodeURIComponent(data.uploadFilename)}&type=inline&key=${encodeURIComponent(data.userSeeKey || '')}`,
        contextmenu: [
          {
            html: '不挂高数出品',
            click: function (contextmenu) {
              window.open('https://www.buguagaoshu.com')
              contextmenu.show = false
            }
          }
        ]
      })
    },
    destroy () {
      if (this.art) {
        this.art.destroy(false)
        this.art = null
      }
    }
  }
}
</script>

<style scoped>
.artplayer-box {
  width: 100%;
  height: min(56vw, 480px);
  min-height: 220px;
  border-radius: 12px;
  overflow: hidden;
}
</style>
