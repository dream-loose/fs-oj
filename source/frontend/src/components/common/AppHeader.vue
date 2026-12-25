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
  <header class="sticky top-0 z-30 h-14 bg-white border-b border-ink-200">
    <div class="h-full px-3 lg:px-4 flex items-center gap-3">
      <!-- 侧栏开关：宽屏收起成图标条，窄屏拉出抽屉 -->
      <button
        class="w-8 h-8 grid place-items-center rounded text-ink-500 hover:bg-ink-50 hover:text-brand-700"
        :title="ui.sidebarPinned ? '取消钉住侧栏（恢复鼠标移入才显示）' : '钉住侧栏'"
        @click="ui.toggleSidebar()"
      >
        <AppIcon name="menu" size="w-[18px] h-[18px]" />
      </button>

      <router-link to="/" class="flex items-center gap-2 shrink-0">
        <img src="/logo.png" alt="FS OJ" class="w-8 h-8 object-contain" />
        <span class="font-semibold text-[15px] text-brand-700 tracking-tight">FS OJ</span>
      </router-link>


      <span
        v-if="USE_MOCK"
        class="hidden md:inline-flex items-center h-5 px-1.5 rounded-sm text-[10px] bg-amber-50 text-amber-600 border border-amber-200"
        title="当前使用内置 mock 数据，未连接后端"
      >
        MOCK
      </span>

      <div class="flex-1"></div>

      <!-- 搜索：窄屏收成图标 -->
      <div class="hidden md:block relative">
        <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2 top-1/2 -translate-y-1/2 text-ink-400" />
        <input
          v-model="keyword"
          class="input w-56 !h-8 !pl-7 text-xs"
          placeholder="搜索题目 / 讨论 / 用户"
          @keyup.enter="search"
        />
      </div>
      <button class="md:hidden w-8 h-8 grid place-items-center rounded text-ink-500 hover:bg-ink-50" @click="searchOpen = !searchOpen">
        <AppIcon name="search" size="w-[17px] h-[17px]" />
      </button>

      <template v-if="auth.isLoggedIn">
        <NotificationBell />

        <div class="relative" @mouseleave="closeMenuSoon" @mouseenter="cancelMenuClose">
          <button class="flex items-center gap-1.5 pl-1 pr-1.5 py-1 rounded hover:bg-ink-50" @click="menuOpen = !menuOpen">
            <span class="w-7 h-7 rounded-full bg-brand-600 text-white grid place-items-center text-xs font-semibold overflow-hidden">
              <img v-if="auth.user?.avatarUrl" :src="assetUrl(auth.user.avatarUrl)" alt="" class="w-full h-full object-cover" />
              <template v-else>{{ (auth.user?.nickname || 'U').slice(0, 1) }}</template>
            </span>
            <span class="text-[13px] hidden sm:inline max-w-[88px] truncate" :class="auth.user?.cheatMark ? 'text-amber-800 font-medium' : 'text-ink-700'">{{ auth.user?.nickname }}</span>
            <UserTag :role="auth.user?.role" :cheat="auth.user?.cheatMark" />
          </button>
          <div v-if="menuOpen" class="absolute right-0 top-full pt-1 z-40" @mouseenter="cancelMenuClose" @mouseleave="closeMenuSoon">
            <div class="w-44 card py-1 shadow-pop">
            <router-link :to="`/u/${auth.user?.username}`" class="block px-3 py-2 text-[13px] hover:bg-ink-50">个人主页</router-link>
            <router-link to="/settings" class="block px-3 py-2 text-[13px] hover:bg-ink-50">账号设置</router-link>
            <router-link v-if="auth.isAdmin" to="/admin" class="block px-3 py-2 text-[13px] hover:bg-ink-50">管理后台</router-link>
            <div class="h-px bg-ink-100 my-1"></div>
            <button class="w-full text-left px-3 py-2 text-[13px] text-rose-600 hover:bg-rose-50" @click="logout">退出登录</button>
            </div>
          </div>
        </div>
      </template>
      <template v-else>
        <router-link to="/login" class="btn btn-ghost btn-sm">登录</router-link>
        <router-link to="/register" class="btn btn-primary btn-sm">注册</router-link>
      </template>
    </div>

    <div v-if="searchOpen" class="md:hidden px-3 pb-2 bg-white border-b border-ink-100">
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
