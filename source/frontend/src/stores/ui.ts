import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'

export interface Toast {
  id: number
  message: string
  type: 'success' | 'error' | 'info'
}

const COLLAPSE_KEY = 'oj_sidebar_collapsed'
const PIN_KEY = 'oj_sidebar_pinned'

export const useUiStore = defineStore('ui', () => {
  const toasts = ref<Toast[]>([])
  let seq = 0

  function toast(message: string, type: Toast['type'] = 'info', duration = 2600) {
    const id = ++seq
    toasts.value.push({ id, message, type })
    window.setTimeout(() => dismiss(id), duration)
  }

  function dismiss(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  // ---- 侧边栏：桌面端在「展开 / 收起成图标条」之间切换，移动端是抽屉 ----
  const sidebarCollapsed = ref(localStorage.getItem(COLLAPSE_KEY) === '1')
  // 桌面端侧栏默认是「鼠标移到左边缘才滑出」的悬浮抽屉；pinned 为手动钉住常显
  const sidebarPinned = ref(localStorage.getItem(PIN_KEY) === '1')
  // 鼠标悬停滑出时的临时展开态：App.vue 靠它给正文让位，避免侧栏压住内容
  const sidebarHover = ref(false)
  const drawerOpen = ref(false)

  watch(sidebarCollapsed, (v) => localStorage.setItem(COLLAPSE_KEY, v ? '1' : '0'))
  watch(sidebarPinned, (v) => localStorage.setItem(PIN_KEY, v ? '1' : '0'))

  function toggleSidebar() {
    // 窄屏点同一颗按钮是开关抽屉；宽屏是把悬浮侧栏钉住 / 取消钉住
    if (window.matchMedia('(max-width: 1023px)').matches) drawerOpen.value = !drawerOpen.value
    else sidebarPinned.value = !sidebarPinned.value
  }

  function closeDrawer() {
    drawerOpen.value = false
  }

  const sidebarWidth = computed(() => (sidebarCollapsed.value ? '56px' : '196px'))

  return {
    toasts,
    toast,
    dismiss,
    sidebarCollapsed,
    sidebarPinned,
    sidebarHover,
    drawerOpen,
    toggleSidebar,
    closeDrawer,
    sidebarWidth
  }
})
