# 项目长期备忘

前端：`web_v2/share_v3`（Vue 3 + Vuetify 3 + Vite），文件管理页是 `src/views/file-list.vue`。

## 约定
- 文件管理页的边框颜色统一用页面令牌 `--fm-border` / `--fm-border-strong` / `--fm-hover`（定义在 `.file-manager-page`），不要再写 `rgba(var(--v-border-color), x)`，那是纯黑。
- 页面及弹窗里的描边控件浅色描边规则在 `src/styles/main.scss`（`.file-manager-page` 与 `.fm-dialog`）；弹窗通过 `content-class="fm-dialog"` 标记才会命中。
- 视觉改动后用无头浏览器截图核对：本机 `playwright-cli` 缺依赖，改用 npx 缓存里的 `playwright-core` + 系统 Edge（`channel: 'msedge'`）。

## 构建
- 不要直接 `npm run build`（清空 `dist` 会被删除保护拦截，且留下不完整的 `dist`）。用 `npx vite build --outDir <临时目录> --emptyOutDir false` 构建，再复制回 `dist`。
- 开发服务器：`NODE_OPTIONS="" npm run dev -- --port 3000`，接口代理到 `https://192.168.0.100:8081`。
