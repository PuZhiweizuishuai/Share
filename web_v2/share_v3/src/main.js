/**
 * main.js
 *
 * 应用入口：注册插件、请求能力与全局样式，然后挂载 App。
 */

// Styles
import '@/styles/main.scss'

// Plugins
import { registerPlugins } from '@/plugins'

// Utils
import { installRequest } from '@/utils/request'

// Components
import App from './App.vue'

// Composables
import { createApp } from 'vue'

const app = createApp(App)

registerPlugins(app)

// 统一请求封装，兼容 this.httpGet / this.httpPost / this.httpDelete / this.uploadFiles
installRequest(app)

app.mount('#app')
