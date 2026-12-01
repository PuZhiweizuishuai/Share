<template>
  <div ref="host" class="voice-player" />
</template>

<script>
import APlayer from 'aplayer'
import 'aplayer/dist/APlayer.min.css'

export default {
  name: 'VoicePlayer',
  props: {
    voice: {
      type: Object,
      default: () => ({})
    }
  },
  data () {
    return {
      ap: null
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
      const data = this.voice || {}
      if (!this.$refs.host) {
        return
      }

      this.ap = new APlayer({
        container: this.$refs.host,
        audio: [
          {
            name: data.uploadFilename || '音频',
            artist: '',
            url: `${data.path}?filename=${encodeURIComponent(data.uploadFilename)}&type=inline&key=${encodeURIComponent(data.userSeeKey || '')}`
          }
        ]
      })
    },
    destroy () {
      if (this.ap) {
        this.ap.destroy()
        this.ap = null
      }
    }
  }
}
</script>

<style scoped>
.voice-player {
  width: 100%;
}
</style>
