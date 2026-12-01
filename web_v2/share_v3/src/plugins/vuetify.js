/**
 * plugins/vuetify.js
 *
 * 全站唯一的 Vuetify 配置入口：主题色、组件默认值、图标集。
 * 页面上不再重复声明 variant / rounded / density 等通用属性，
 * 需要局部覆盖时在模板里显式传 props 即可。
 *
 * Framework documentation: https://vuetifyjs.com
 */

// Styles
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles'

// Composables
import { createVuetify } from 'vuetify'

const lightTheme = {
  dark: false,
  colors: {
    background: '#F4F6FA',
    surface: '#FFFFFF',
    'surface-bright': '#FFFFFF',
    'surface-light': '#EEF2F7',
    'surface-variant': '#E7EDF5',
    'on-surface-variant': '#475569',
    primary: '#1976D2',
    'primary-darken-1': '#1565C0',
    secondary: '#5C6BC0',
    accent: '#7C4DFF',
    success: '#2E7D32',
    info: '#0277BD',
    warning: '#EF6C00',
    error: '#D32F2F',
    purple: '#673AB7',
  },
  variables: {
    'high-emphasis-opacity': 0.87,
    'medium-emphasis-opacity': 0.6,
  },
}

export default createVuetify({
  theme: {
    defaultTheme: 'light',
    themes: {
      light: lightTheme,
    },
  },
  icons: {
    defaultSet: 'mdi',
  },
  display: {
    mobileBreakpoint: 'sm',
    thresholds: {
      xs: 0,
      sm: 600,
      md: 960,
      lg: 1280,
      xl: 1920,
    },
  },
  defaults: {
    VCard: {
      rounded: 'lg',
      elevation: 0,
      border: true,
    },
    VSheet: {
      rounded: 'lg',
    },
    VBtn: {
      rounded: 'lg',
      class: 'text-none',
    },
    VTextField: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VTextarea: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VSelect: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VAutocomplete: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VFileInput: {
      variant: 'outlined',
      density: 'comfortable',
      color: 'primary',
      hideDetails: 'auto',
    },
    VSwitch: {
      color: 'primary',
      inset: true,
      hideDetails: 'auto',
    },
    VCheckbox: {
      color: 'primary',
      hideDetails: 'auto',
    },
    VSlider: {
      color: 'primary',
      hideDetails: 'auto',
    },
    VDialog: {
      maxWidth: 520,
    },
    VSnackbar: {
      location: 'top',
      timeout: 3000,
      rounded: 'lg',
    },
    VList: {
      density: 'compact',
    },
    VChip: {
      variant: 'tonal',
      size: 'small',
    },
    VAlert: {
      variant: 'tonal',
      density: 'comfortable',
      rounded: 'lg',
    },
    VSkeletonLoader: {
      rounded: 'lg',
      elevation: 0,
    },
    VPagination: {
      color: 'primary',
      rounded: 'circle',
      totalVisible: 5,
      density: 'comfortable',
    },
    VTooltip: {
      location: 'top',
    },
    VTab: {
      class: 'text-none',
    },
    VProgressLinear: {
      color: 'primary',
      rounded: true,
    },
    VExpansionPanel: {
      rounded: 'lg',
    },
  },
})
