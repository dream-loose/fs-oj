<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { USE_MOCK } from '@/api/http'
import AppIcon from '@/components/layout/AppIcon.vue'
import NotificationBell from '@/components/common/NotificationBell.vue'
import UserTag from '@/components/common/UserTag.vue'
import { assetUrl } from '@/api/social'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const keyword = ref('')
const menuOpen = ref(false)
const searchOpen = ref(false)

// 鼠标移开就收起菜单，但留 180ms 缓冲：从按钮斜着移进菜单时不会闪掉
let menuTimer: ReturnType<typeof setTimeout> | undefined
function closeMenuSoon() {
  if (menuTimer) clearTimeout(menuTimer)
  menuTimer = setTimeout(() => (menuOpen.value = false), 180)
}
function cancelMenuClose() {
  if (menuTimer) clearTimeout(menuTimer)
}

watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
    searchOpen.value = false
  }
)

function search() {
  const kw = keyword.value.trim()
  if (!kw) return
  searchOpen.value = false
  router.push({ path: '/search', query: { q: kw } })
}

async function logout() {
  await auth.logout()
  router.push('/')
}
</script>

<template>
  <header class="sticky top-0 z-30 h-14 bg-white border-b border-ink-200 shadow-[0_1px_2px_rgba(16,24,40,0.03)]">
    <div class="h-full px-3 lg:px-5 flex items-center gap-2.5">
      <!-- 侧栏开关：宽屏收起成图标条，窄屏拉出抽屉 -->
      <button
        class="w-8 h-8 grid place-items-center rounded-[4px] border border-transparent text-ink-500 hover:bg-ink-100 hover:text-ink-900 transition-colors"
        :title="ui.sidebarPinned ? '取消钉住侧栏（恢复鼠标移入才显示）' : '钉住侧栏'"
        @click="ui.toggleSidebar()"
      >
        <AppIcon name="menu" size="w-[18px] h-[18px]" />
      </button>

      <router-link to="/" class="flex items-center gap-2 shrink-0 rounded-[4px] py-1 pl-1 pr-2 hover:bg-ink-50 transition-colors">
        <img src="/logo.png" alt="FS OJ" class="w-8 h-8 object-contain" />
        <span class="hidden sm:flex flex-col leading-none">
          <span class="text-[16px] font-bold tracking-[-0.01em] text-brand-700">FS OJ</span>
          <span class="mt-1 text-[9.5px] font-medium tracking-[0.14em] text-ink-400">LOCAL JUDGE</span>
        </span>
      </router-link>

      <span
        v-if="USE_MOCK"
        class="hidden md:inline-flex items-center h-5 px-1.5 rounded-[3px] text-[10px] font-medium bg-amber-50 text-amber-700 border border-amber-200"
        title="当前使用内置 mock 数据，未连接后端"
      >
        MOCK
      </span>

      <div class="flex-1"></div>

      <!-- 搜索：窄屏收成图标 -->
      <div class="hidden md:block relative">
        <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
        <input
          v-model="keyword"
          class="input w-60 !h-8 !pl-8 !pr-3 !text-[12.5px] !bg-ink-50 !border-transparent hover:!border-ink-200 focus:!bg-white"
          placeholder="搜索题目 / 讨论 / 用户"
          @keyup.enter="search"
        />
      </div>
      <button
        class="md:hidden w-8 h-8 grid place-items-center rounded-[4px] border border-transparent text-ink-500 hover:bg-ink-100 hover:text-ink-900 transition-colors"
        title="搜索"
        @click="searchOpen = !searchOpen"
      >
        <AppIcon name="search" size="w-[17px] h-[17px]" />
      </button>

      <template v-if="auth.isLoggedIn">
        <NotificationBell />

        <div class="hidden sm:block h-5 w-px bg-ink-200"></div>

        <div class="relative" @mouseleave="closeMenuSoon" @mouseenter="cancelMenuClose">
          <button
            class="flex items-center gap-1.5 h-9 pl-1 pr-2 rounded-[4px] border border-transparent hover:bg-ink-50 hover:border-ink-200 transition-colors"
            @click="menuOpen = !menuOpen"
          >
            <span class="w-7 h-7 rounded-full bg-brand-600 text-white grid place-items-center text-[12px] font-semibold overflow-hidden ring-1 ring-ink-200 shrink-0">
              <img v-if="auth.user?.avatarUrl" :src="assetUrl(auth.user.avatarUrl)" alt="" class="w-full h-full object-cover" />
              <template v-else>{{ (auth.user?.nickname || 'U').slice(0, 1) }}</template>
            </span>
            <span class="text-[13px] font-medium hidden sm:inline max-w-[96px] truncate" :class="auth.user?.cheatMark ? 'text-amber-800' : 'text-ink-800'">{{ auth.user?.nickname }}</span>
            <UserTag :role="auth.user?.role" :cheat="auth.user?.cheatMark" />
            <AppIcon name="chevron-down" size="w-3 h-3" class="hidden sm:block text-ink-400" />
          </button>
          <div v-if="menuOpen" class="absolute right-0 top-full pt-1.5 z-40" @mouseenter="cancelMenuClose" @mouseleave="closeMenuSoon">
            <div class="w-48 card py-1.5 shadow-pop">
              <div class="px-3 py-2 mb-1 border-b border-ink-100">
                <p class="text-[12.5px] font-medium text-ink-800 truncate">{{ auth.user?.nickname }}</p>
                <p class="mt-0.5 text-[11px] text-ink-400 font-mono truncate">@{{ auth.user?.username }}</p>
              </div>
              <router-link :to="`/u/${auth.user?.username}`" class="flex items-center gap-2 mx-1 px-2.5 h-8 rounded-[3px] text-[13px] text-ink-700 hover:bg-ink-50">个人主页</router-link>
              <router-link to="/settings" class="flex items-center gap-2 mx-1 px-2.5 h-8 rounded-[3px] text-[13px] text-ink-700 hover:bg-ink-50">账号设置</router-link>
              <router-link v-if="auth.isAdmin" to="/admin" class="flex items-center gap-2 mx-1 px-2.5 h-8 rounded-[3px] text-[13px] text-ink-700 hover:bg-ink-50">管理后台</router-link>
              <div class="h-px bg-ink-100 my-1.5"></div>
              <button class="flex items-center gap-2 w-[calc(100%_-_8px)] mx-1 px-2.5 h-8 rounded-[3px] text-left text-[13px] text-rose-600 hover:bg-rose-50" @click="logout">退出登录</button>
            </div>
          </div>
        </div>
      </template>
      <template v-else>
        <router-link to="/login" class="btn btn-ghost btn-sm">登录</router-link>
        <router-link to="/register" class="btn btn-primary btn-sm">注册</router-link>
      </template>
    </div>

    <div v-if="searchOpen" class="md:hidden px-3 py-2 bg-white border-t border-ink-100">
      <input
        v-model="keyword"
        class="input w-full"
        placeholder="搜索题目 / 讨论 / 用户，回车"
        autofocus
        @keyup.enter="search"
      />
    </div>
  </header>
</template>
