<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import { useAuthStore } from '@/stores/auth'
import type { NotificationItem } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'

const auth = useAuthStore()
const router = useRouter()

const open = ref(false)
const unread = ref(0)
const list = ref<NotificationItem[]>([])
const loading = ref(false)
let timer: number | undefined
let closeTimer: number | undefined

// 鼠标移开一会儿再收，避免从按钮滑到面板时闪断
function closeSoon() {
  window.clearTimeout(closeTimer)
  closeTimer = window.setTimeout(() => (open.value = false), 200)
}
function cancelClose() {
  window.clearTimeout(closeTimer)
}

const typeLabel: Record<string, string> = {
  comment: '评论',
  reply: '回复',
  like: '点赞',
  solution: '题解',
  credit: '咕值',
  rating: '等级分',
  system: '系统'
}
const typeCls: Record<string, string> = {
  like: '!bg-rose-50 !text-rose-600',
  solution: '!bg-brand-50 !text-brand-700',
  credit: '!bg-amber-50 !text-amber-700',
  rating: '!bg-sky-50 !text-sky-700',
  system: '!bg-ink-100 !text-ink-600'
}

async function refresh() {
  if (!auth.isLoggedIn) return
  // 后台标签页不轮询；收起面板时只查未读数，列表等点开再拉
  if (document.hidden) return
  try {
    if (open.value) {
      const [u, n] = await Promise.all([socialApi.unreadCount(), socialApi.notifications({ pageSize: 6 })])
      unread.value = u.count
      list.value = n.list
    } else {
      const u = await socialApi.unreadCount()
      unread.value = u.count
    }
  } catch {
    /* 静默失败，通知不该打扰主流程 */
  }
}

async function toggle() {
  open.value = !open.value
  cancelClose()
  if (open.value) {
    loading.value = true
    try {
      const n = await socialApi.notifications({ pageSize: 8 })
      list.value = n.list
      unread.value = n.unread
    } finally {
      loading.value = false
    }
  }
}

async function openItem(n: NotificationItem) {
  if (!n.isRead) {
    n.isRead = true
    unread.value = Math.max(0, unread.value - 1)
    socialApi.markRead({ ids: [n.id] }).catch(() => {})
  }
  open.value = false
  router.push(`/notifications/${n.id}`)
}

async function readAll() {
  await socialApi.markRead({ all: true })
  list.value.forEach((n) => (n.isRead = true))
  unread.value = 0
}

function ago(iso: string) {
  const diff = Date.now() - new Date(iso).getTime()
  const m = Math.floor(diff / 60000)
  if (m < 1) return '刚刚'
  if (m < 60) return `${m} 分钟前`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} 小时前`
  return `${Math.floor(h / 24)} 天前`
}

function onFocus() {
  if (document.visibilityState === 'visible') refresh()
}

onMounted(() => {
  refresh()
  timer = window.setInterval(refresh, 15000)
  window.addEventListener('focus', onFocus)
  document.addEventListener('visibilitychange', onFocus)
})
onUnmounted(() => {
  timer && clearInterval(timer)
  window.clearTimeout(closeTimer)
  window.removeEventListener('focus', onFocus)
  document.removeEventListener('visibilitychange', onFocus)
})
</script>

<template>
  <div v-if="auth.isLoggedIn" class="relative" @mouseenter="cancelClose" @mouseleave="closeSoon">
    <button
      class="relative w-9 h-9 grid place-items-center rounded-xl border border-transparent text-ink-500 hover:bg-ink-100 hover:text-ink-900 transition-all duration-200"
      title="通知"
      @click="toggle"
    >
      <AppIcon name="bell" size="w-[17px] h-[17px]" />
      <span
        v-if="unread > 0"
        class="absolute -top-0.5 -right-0.5 min-w-[18px] h-[18px] px-1 rounded-full bg-err-600 text-white text-[12px] font-semibold leading-[18px] text-center ring-2 ring-white"
      >
        {{ unread > 99 ? '99+' : unread }}
      </span>
    </button>

    <div v-if="open" class="absolute right-0 mt-2 w-[340px] dropdown-menu z-40 overflow-hidden !p-0">
      <div class="px-4 py-3 border-b border-ink-100 flex items-center justify-between bg-white rounded-t-xl">
        <span class="text-[13px] font-semibold text-ink-800">通知</span>
        <button v-if="unread > 0" class="text-[12px] text-brand-700 hover:underline" @click="readAll">全部已读</button>
      </div>
      <div v-if="loading" class="py-8 text-center text-[12px] text-ink-400">加载中…</div>
      <div v-else-if="!list.length" class="py-8 text-center text-[12px] text-ink-400">还没有通知</div>
      <ul v-else class="max-h-[360px] overflow-auto divide-y divide-ink-100">
        <li
          v-for="n in list"
          :key="n.id"
          class="px-4 py-3 hover:bg-ink-50 cursor-pointer transition-colors"
          :class="n.isRead ? '' : 'bg-brand-50/30'"
          @click="openItem(n)"
        >
          <div class="flex items-center gap-1.5">
            <span class="chip !h-6 !px-2 !text-[12px]" :class="typeCls[n.type] || '!bg-brand-50 !text-brand-700'">
              {{ typeLabel[n.type] || n.type }}
            </span>
            <span class="text-[12.5px] font-medium text-ink-800 truncate">{{ n.title }}</span>
            <span class="ml-auto text-[12px] text-ink-400 shrink-0">{{ ago(n.createdAt) }}</span>
          </div>
          <p class="mt-1 text-[12px] text-ink-500 line-clamp-2">
            <span v-if="n.actorName" class="text-ink-600">{{ n.actorName }}：</span>{{ n.content }}
          </p>
        </li>
      </ul>
      <router-link
        to="/notifications"
        class="block px-4 py-3 text-center text-[12px] font-medium text-brand-700 hover:bg-brand-50 border-t border-ink-100 transition-colors"
        @click="open = false"
      >
        查看全部
      </router-link>
    </div>
  </div>
</template>
