import { createRouter, createWebHashHistory } from 'vue-router'
import IndexView from '../views/index.vue'

const APP_NAME = '分享点啥'

const routes = [
  {
    path: '/',
    name: 'home',
    component: IndexView,
    meta: { title: `${APP_NAME} - 首页` },
    children: [
      {
        path: '/',
        name: 'Home',
        component: () => import('@/views/share-list.vue'),
        meta: { title: `${APP_NAME} - 文本分享` }
      },
      {
        path: '/file',
        name: 'File',
        component: () => import('@/views/file-list.vue'),
        meta: { title: `${APP_NAME} - 文件列表` }
      },
      {
        path: '/qrcode',
        name: 'QrCode',
        component: () => import('@/views/qr-code.vue'),
        meta: { title: `${APP_NAME} - 二维码` }
      },
      {
        path: '/search',
        name: 'Search',
        component: () => import('@/views/search.vue'),
        meta: { title: `${APP_NAME} - 搜索` }
      },
      {
        path: '/aes',
        name: 'Aes',
        component: () => import('@/views/aes.vue'),
        meta: { title: `${APP_NAME} - 加密解密` }
      },
      {
        path: '/setting',
        name: 'Setting',
        component: () => import('@/views/setting.vue'),
        meta: { title: `${APP_NAME} - 偏好设置` }
      },
      {
        path: '/ai',
        name: 'ai',
        component: () => import('@/views/ai.vue'),
        meta: { title: `${APP_NAME} - AI 助手` }
      },
      {
        path: '/about',
        name: 'about',
        component: () => import('@/views/About.vue'),
        meta: { title: `${APP_NAME} - 关于` }
      },
      {
        path: '/sysinfo',
        name: 'SysInfo',
        component: () => import('@/views/sysinfo.vue'),
        meta: { title: `${APP_NAME} - 系统管理` }
      },
      {
        path: '/shared',
        name: 'SharedManage',
        component: () => import('@/views/shared-manage.vue'),
        meta: { title: `${APP_NAME} - 已共享管理` }
      },
      {
        path: '/share/share/:id',
        name: 'ShareText',
        component: () => import('@/views/share-text.vue'),
        meta: { title: `${APP_NAME} - 分享给你的内容` }
      },
      {
        path: '/share/file/:id',
        name: 'ShareFile',
        component: () => import('@/views/share-file.vue'),
        meta: { title: `${APP_NAME} - 分享给你的文件` }
      },
      {
        path: '/404',
        name: '404page',
        component: () => import('@/views/404.vue'),
        meta: { title: `${APP_NAME} - 页面不存在` }
      },
      // 未知路由重定向
      {
        path: '/:pathMatch(.*)',
        redirect: '/404',
        meta: { hidden: true }
      }
    ]
  }
]

const router = createRouter({
  // 使用 hash 模式，便于后端只做静态资源托管
  history: createWebHashHistory(),
  routes,
  scrollBehavior (to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    }
    if (to.hash) {
      return { el: to.hash, behavior: 'smooth' }
    }
    // 分页等只改 query 的场景，保持列表页自身的滚动逻辑
    if (to.path === from.path) {
      return false
    }
    return { top: 0 }
  }
})

router.beforeEach((to, from, next) => {
  if (to.meta.title) {
    document.title = to.meta.title
  }
  next()
})

export default router
