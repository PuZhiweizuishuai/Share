// Plugins
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import Fonts from 'unplugin-fonts/vite'
import Layouts from 'vite-plugin-vue-layouts'
import Vue from '@vitejs/plugin-vue'
import VueRouter from 'unplugin-vue-router/vite'
import Vuetify, { transformAssetUrls } from 'vite-plugin-vuetify'

// Utilities
import { defineConfig } from 'vite'
import { fileURLToPath, URL } from 'node:url'

// 后端地址：开发环境通过代理转发，避免浏览器跨域与自签名证书问题
const API_TARGET = 'https://192.168.0.100:8081'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    VueRouter(),
    Layouts(),
    Vue({
      template: { transformAssetUrls }
    }),
    // https://github.com/vuetifyjs/vuetify-loader/tree/master/packages/vite-plugin#readme
    Vuetify({
      autoImport: true,
      styles: {
        configFile: 'src/styles/settings.scss',
      },
    }),
    Components(),
    // 使用国内镜像加载 Google Fonts，避免 fonts.googleapis.com 无法访问
    Fonts({
      google: {
        families: [{
          name: 'Roboto',
          styles: 'wght@300;400;500;700',
        }],
        fontBaseUrl: 'https://fonts.font.im/css2',
        preconnectUrl: 'https://fonts.gstatic.font.im/',
        display: 'swap',
        injectTo: 'head',
      },
    }),
    AutoImport({
      imports: [
        'vue',
        'vue-router',
      ],
      eslintrc: {
        enabled: true,
      },
      vueTemplate: true,
    }),
  ],
  define: { 'process.env': {} },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
    extensions: [
      '.js',
      '.json',
      '.jsx',
      '.mjs',
      '.ts',
      '.tsx',
      '.vue',
    ],
  },
  server: {
    https: false,
    host: true,
    proxy: {
      // 把 /api/** 代理到后端，前端代码统一使用 /api 前缀
      '/api': {
        target: API_TARGET,
        changeOrigin: true,
        secure: false, // 后端使用自签名证书时忽略证书校验
        ws: true,
      }
    },
    port: 3000
  },
  preview: {
    port: 4173,
    proxy: {
      '/api': {
        target: API_TARGET,
        changeOrigin: true,
        secure: false,
      }
    }
  },
  build: {
    chunkSizeWarningLimit: 1400,
    rollupOptions: {
      output: {
        manualChunks: {
          // 编辑器体积较大，单独拆包，首屏只在需要时加载
          vditor: ['vditor'],
          wangeditor: ['@wangeditor/editor', '@wangeditor/editor-for-vue'],
          vuetify: ['vuetify'],
          vendor: ['vue', 'vue-router', 'pinia', 'vue-cookies', 'crypto-js', 'qrcode'],
        }
      }
    }
  }
})
