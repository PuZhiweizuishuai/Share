// vite.config.mjs
import AutoImport from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/unplugin-auto-import/dist/vite.js";
import Components from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/unplugin-vue-components/dist/vite.js";
import Fonts from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/unplugin-fonts/dist/vite.mjs";
import Layouts from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/vite-plugin-vue-layouts/dist/index.mjs";
import Vue from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/@vitejs/plugin-vue/dist/index.mjs";
import VueRouter from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/unplugin-vue-router/dist/vite.mjs";
import Vuetify, { transformAssetUrls } from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/vite-plugin-vuetify/dist/index.mjs";
import { defineConfig } from "file:///E:/Spring/Share/web_v2/share_v3/node_modules/vite/dist/node/index.js";
import { fileURLToPath, URL } from "node:url";
var __vite_injected_original_import_meta_url = "file:///E:/Spring/Share/web_v2/share_v3/vite.config.mjs";
var API_TARGET = "https://192.168.0.100:8081";
var vite_config_default = defineConfig({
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
        configFile: "src/styles/settings.scss"
      }
    }),
    Components(),
    // 使用国内镜像加载 Google Fonts，避免 fonts.googleapis.com 无法访问
    Fonts({
      google: {
        families: [{
          name: "Roboto",
          styles: "wght@300;400;500;700"
        }],
        fontBaseUrl: "https://fonts.font.im/css2",
        preconnectUrl: "https://fonts.gstatic.font.im/",
        display: "swap",
        injectTo: "head"
      }
    }),
    AutoImport({
      imports: [
        "vue",
        "vue-router"
      ],
      eslintrc: {
        enabled: true
      },
      vueTemplate: true
    })
  ],
  define: { "process.env": {} },
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", __vite_injected_original_import_meta_url))
    },
    extensions: [
      ".js",
      ".json",
      ".jsx",
      ".mjs",
      ".ts",
      ".tsx",
      ".vue"
    ]
  },
  server: {
    https: false,
    host: true,
    proxy: {
      // 把 /api/** 代理到后端，前端代码统一使用 /api 前缀
      "/api": {
        target: API_TARGET,
        changeOrigin: true,
        secure: false,
        // 后端使用自签名证书时忽略证书校验
        ws: true
      }
    },
    port: 3e3
  },
  preview: {
    port: 4173,
    proxy: {
      "/api": {
        target: API_TARGET,
        changeOrigin: true,
        secure: false
      }
    }
  },
  build: {
    chunkSizeWarningLimit: 1400,
    rollupOptions: {
      output: {
        manualChunks: {
          // 编辑器体积较大，单独拆包，首屏只在需要时加载
          vditor: ["vditor"],
          wangeditor: ["@wangeditor/editor", "@wangeditor/editor-for-vue"],
          vuetify: ["vuetify"],
          vendor: ["vue", "vue-router", "pinia", "vue-cookies", "crypto-js", "qrcode"]
        }
      }
    }
  }
});
export {
  vite_config_default as default
};
//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJzaW9uIjogMywKICAic291cmNlcyI6IFsidml0ZS5jb25maWcubWpzIl0sCiAgInNvdXJjZXNDb250ZW50IjogWyJjb25zdCBfX3ZpdGVfaW5qZWN0ZWRfb3JpZ2luYWxfZGlybmFtZSA9IFwiRTpcXFxcU3ByaW5nXFxcXFNoYXJlXFxcXHdlYl92MlxcXFxzaGFyZV92M1wiO2NvbnN0IF9fdml0ZV9pbmplY3RlZF9vcmlnaW5hbF9maWxlbmFtZSA9IFwiRTpcXFxcU3ByaW5nXFxcXFNoYXJlXFxcXHdlYl92MlxcXFxzaGFyZV92M1xcXFx2aXRlLmNvbmZpZy5tanNcIjtjb25zdCBfX3ZpdGVfaW5qZWN0ZWRfb3JpZ2luYWxfaW1wb3J0X21ldGFfdXJsID0gXCJmaWxlOi8vL0U6L1NwcmluZy9TaGFyZS93ZWJfdjIvc2hhcmVfdjMvdml0ZS5jb25maWcubWpzXCI7Ly8gUGx1Z2luc1xuaW1wb3J0IEF1dG9JbXBvcnQgZnJvbSAndW5wbHVnaW4tYXV0by1pbXBvcnQvdml0ZSdcbmltcG9ydCBDb21wb25lbnRzIGZyb20gJ3VucGx1Z2luLXZ1ZS1jb21wb25lbnRzL3ZpdGUnXG5pbXBvcnQgRm9udHMgZnJvbSAndW5wbHVnaW4tZm9udHMvdml0ZSdcbmltcG9ydCBMYXlvdXRzIGZyb20gJ3ZpdGUtcGx1Z2luLXZ1ZS1sYXlvdXRzJ1xuaW1wb3J0IFZ1ZSBmcm9tICdAdml0ZWpzL3BsdWdpbi12dWUnXG5pbXBvcnQgVnVlUm91dGVyIGZyb20gJ3VucGx1Z2luLXZ1ZS1yb3V0ZXIvdml0ZSdcbmltcG9ydCBWdWV0aWZ5LCB7IHRyYW5zZm9ybUFzc2V0VXJscyB9IGZyb20gJ3ZpdGUtcGx1Z2luLXZ1ZXRpZnknXG5cbi8vIFV0aWxpdGllc1xuaW1wb3J0IHsgZGVmaW5lQ29uZmlnIH0gZnJvbSAndml0ZSdcbmltcG9ydCB7IGZpbGVVUkxUb1BhdGgsIFVSTCB9IGZyb20gJ25vZGU6dXJsJ1xuXG4vLyBcdTU0MEVcdTdBRUZcdTU3MzBcdTU3NDBcdUZGMUFcdTVGMDBcdTUzRDFcdTczQUZcdTU4ODNcdTkwMUFcdThGQzdcdTRFRTNcdTc0MDZcdThGNkNcdTUzRDFcdUZGMENcdTkwN0ZcdTUxNERcdTZENEZcdTg5QzhcdTU2NjhcdThERThcdTU3REZcdTRFMEVcdTgxRUFcdTdCN0VcdTU0MERcdThCQzFcdTRFNjZcdTk1RUVcdTk4OThcbmNvbnN0IEFQSV9UQVJHRVQgPSAnaHR0cHM6Ly8xOTIuMTY4LjAuMTAwOjgwODEnXG5cbi8vIGh0dHBzOi8vdml0ZWpzLmRldi9jb25maWcvXG5leHBvcnQgZGVmYXVsdCBkZWZpbmVDb25maWcoe1xuICBwbHVnaW5zOiBbXG4gICAgVnVlUm91dGVyKCksXG4gICAgTGF5b3V0cygpLFxuICAgIFZ1ZSh7XG4gICAgICB0ZW1wbGF0ZTogeyB0cmFuc2Zvcm1Bc3NldFVybHMgfVxuICAgIH0pLFxuICAgIC8vIGh0dHBzOi8vZ2l0aHViLmNvbS92dWV0aWZ5anMvdnVldGlmeS1sb2FkZXIvdHJlZS9tYXN0ZXIvcGFja2FnZXMvdml0ZS1wbHVnaW4jcmVhZG1lXG4gICAgVnVldGlmeSh7XG4gICAgICBhdXRvSW1wb3J0OiB0cnVlLFxuICAgICAgc3R5bGVzOiB7XG4gICAgICAgIGNvbmZpZ0ZpbGU6ICdzcmMvc3R5bGVzL3NldHRpbmdzLnNjc3MnLFxuICAgICAgfSxcbiAgICB9KSxcbiAgICBDb21wb25lbnRzKCksXG4gICAgLy8gXHU0RjdGXHU3NTI4XHU1NkZEXHU1MTg1XHU5NTVDXHU1MENGXHU1MkEwXHU4RjdEIEdvb2dsZSBGb250c1x1RkYwQ1x1OTA3Rlx1NTE0RCBmb250cy5nb29nbGVhcGlzLmNvbSBcdTY1RTBcdTZDRDVcdThCQkZcdTk1RUVcbiAgICBGb250cyh7XG4gICAgICBnb29nbGU6IHtcbiAgICAgICAgZmFtaWxpZXM6IFt7XG4gICAgICAgICAgbmFtZTogJ1JvYm90bycsXG4gICAgICAgICAgc3R5bGVzOiAnd2dodEAzMDA7NDAwOzUwMDs3MDAnLFxuICAgICAgICB9XSxcbiAgICAgICAgZm9udEJhc2VVcmw6ICdodHRwczovL2ZvbnRzLmZvbnQuaW0vY3NzMicsXG4gICAgICAgIHByZWNvbm5lY3RVcmw6ICdodHRwczovL2ZvbnRzLmdzdGF0aWMuZm9udC5pbS8nLFxuICAgICAgICBkaXNwbGF5OiAnc3dhcCcsXG4gICAgICAgIGluamVjdFRvOiAnaGVhZCcsXG4gICAgICB9LFxuICAgIH0pLFxuICAgIEF1dG9JbXBvcnQoe1xuICAgICAgaW1wb3J0czogW1xuICAgICAgICAndnVlJyxcbiAgICAgICAgJ3Z1ZS1yb3V0ZXInLFxuICAgICAgXSxcbiAgICAgIGVzbGludHJjOiB7XG4gICAgICAgIGVuYWJsZWQ6IHRydWUsXG4gICAgICB9LFxuICAgICAgdnVlVGVtcGxhdGU6IHRydWUsXG4gICAgfSksXG4gIF0sXG4gIGRlZmluZTogeyAncHJvY2Vzcy5lbnYnOiB7fSB9LFxuICByZXNvbHZlOiB7XG4gICAgYWxpYXM6IHtcbiAgICAgICdAJzogZmlsZVVSTFRvUGF0aChuZXcgVVJMKCcuL3NyYycsIGltcG9ydC5tZXRhLnVybCkpXG4gICAgfSxcbiAgICBleHRlbnNpb25zOiBbXG4gICAgICAnLmpzJyxcbiAgICAgICcuanNvbicsXG4gICAgICAnLmpzeCcsXG4gICAgICAnLm1qcycsXG4gICAgICAnLnRzJyxcbiAgICAgICcudHN4JyxcbiAgICAgICcudnVlJyxcbiAgICBdLFxuICB9LFxuICBzZXJ2ZXI6IHtcbiAgICBodHRwczogZmFsc2UsXG4gICAgaG9zdDogdHJ1ZSxcbiAgICBwcm94eToge1xuICAgICAgLy8gXHU2MjhBIC9hcGkvKiogXHU0RUUzXHU3NDA2XHU1MjMwXHU1NDBFXHU3QUVGXHVGRjBDXHU1MjREXHU3QUVGXHU0RUUzXHU3ODAxXHU3RURGXHU0RTAwXHU0RjdGXHU3NTI4IC9hcGkgXHU1MjREXHU3RjAwXG4gICAgICAnL2FwaSc6IHtcbiAgICAgICAgdGFyZ2V0OiBBUElfVEFSR0VULFxuICAgICAgICBjaGFuZ2VPcmlnaW46IHRydWUsXG4gICAgICAgIHNlY3VyZTogZmFsc2UsIC8vIFx1NTQwRVx1N0FFRlx1NEY3Rlx1NzUyOFx1ODFFQVx1N0I3RVx1NTQwRFx1OEJDMVx1NEU2Nlx1NjVGNlx1NUZGRFx1NzU2NVx1OEJDMVx1NEU2Nlx1NjgyMVx1OUE4Q1xuICAgICAgICB3czogdHJ1ZSxcbiAgICAgIH1cbiAgICB9LFxuICAgIHBvcnQ6IDMwMDBcbiAgfSxcbiAgcHJldmlldzoge1xuICAgIHBvcnQ6IDQxNzMsXG4gICAgcHJveHk6IHtcbiAgICAgICcvYXBpJzoge1xuICAgICAgICB0YXJnZXQ6IEFQSV9UQVJHRVQsXG4gICAgICAgIGNoYW5nZU9yaWdpbjogdHJ1ZSxcbiAgICAgICAgc2VjdXJlOiBmYWxzZSxcbiAgICAgIH1cbiAgICB9XG4gIH0sXG4gIGJ1aWxkOiB7XG4gICAgY2h1bmtTaXplV2FybmluZ0xpbWl0OiAxNDAwLFxuICAgIHJvbGx1cE9wdGlvbnM6IHtcbiAgICAgIG91dHB1dDoge1xuICAgICAgICBtYW51YWxDaHVua3M6IHtcbiAgICAgICAgICAvLyBcdTdGMTZcdThGOTFcdTU2NjhcdTRGNTNcdTc5RUZcdThGODNcdTU5MjdcdUZGMENcdTUzNTVcdTcyRUNcdTYyQzZcdTUzMDVcdUZGMENcdTk5OTZcdTVDNEZcdTUzRUFcdTU3MjhcdTk3MDBcdTg5ODFcdTY1RjZcdTUyQTBcdThGN0RcbiAgICAgICAgICB2ZGl0b3I6IFsndmRpdG9yJ10sXG4gICAgICAgICAgd2FuZ2VkaXRvcjogWydAd2FuZ2VkaXRvci9lZGl0b3InLCAnQHdhbmdlZGl0b3IvZWRpdG9yLWZvci12dWUnXSxcbiAgICAgICAgICB2dWV0aWZ5OiBbJ3Z1ZXRpZnknXSxcbiAgICAgICAgICB2ZW5kb3I6IFsndnVlJywgJ3Z1ZS1yb3V0ZXInLCAncGluaWEnLCAndnVlLWNvb2tpZXMnLCAnY3J5cHRvLWpzJywgJ3FyY29kZSddLFxuICAgICAgICB9XG4gICAgICB9XG4gICAgfVxuICB9XG59KVxuIl0sCiAgIm1hcHBpbmdzIjogIjtBQUNBLE9BQU8sZ0JBQWdCO0FBQ3ZCLE9BQU8sZ0JBQWdCO0FBQ3ZCLE9BQU8sV0FBVztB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
