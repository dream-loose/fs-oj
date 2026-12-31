<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import AppIcon from './AppIcon.vue'
import { teamApi } from '@/api/team'

const auth = useAuthStore()

// 侧栏不再铺开具体题单，题单统一从「题单广场」进
const sidebarTeams = ref<{ id: number; name: string }[]>([])
watch(
  () => auth.user?.id,
  async (uid) => {
    if (!uid) {
      sidebarTeams.value = []
      return
    }
    try {
      const list = await teamApi.list()
      sidebarTeams.value = list.slice(0, 3).map((t) => ({ id: t.id, name: t.name }))
    } catch {
      sidebarTeams.value = []
    }
  },
  { immediate: true }
)
const ui = useUiStore()
const route = useRoute()

interface NavItem {
  label: string
  icon: string
  to: string
  match?: string
  external?: boolean
}

interface NavGroup {
  title: string
  items: NavItem[]
}

const groups = computed<NavGroup[]>(() => {
  const main: NavItem[] = [
    { label: '主页', icon: 'home', to: '/', match: 'home' },
    { label: '题库', icon: 'book', to: '/problems', match: '/problems' },
    { label: '评测记录', icon: 'code', to: '/submissions', match: '/submissions' },
    { label: '学习中心', icon: 'book', to: '/learning', match: '/learning' },
    { label: '训练', icon: 'check', to: '/train', match: '/train' },
    { label: '讨论区', icon: 'chat', to: '/discuss', match: '/discuss' },
    { label: '比赛', icon: 'trophy', to: '/contests', match: '/contests' },
    { label: '等级分排行', icon: 'trending', to: '/rating', match: '/rating' }
  ]

  const training: NavItem[] = [{ label: '题单广场', icon: 'book', to: '/training', match: '/training' }]

  const teamGroup: NavItem[] = [
    { label: '我的团队', icon: 'team', to: '/teams', match: '/teams' },
    ...sidebarTeams.value.map((t) => ({
      label: t.name,
      icon: 'user',
      to: `/teams/${t.id}`,
      match: `/teams/${t.id}`
    }))
  ]

  const mine: NavItem[] = [
    { label: '我的题库', icon: 'book', to: '/my', match: '/my' },
    { label: '我的工单', icon: 'mail', to: '/tickets', match: '/tickets' },
    { label: '个人主页', icon: 'user', to: auth.user ? `/u/${auth.user.username}` : '/login', match: '/u/' },
    { label: '账号设置', icon: 'settings', to: '/settings', match: '/settings' }
  ]

  const more: NavItem[] = []
  if (auth.isAdmin) {
    more.push({ label: '管理后台', icon: 'shield', to: '/admin', match: '/admin' })
    more.push({ label: '评测机状态', icon: 'cpu', to: '/admin/judge', match: '/admin/judge' })
  }

  return [
    { title: '', items: main },
    { title: '训练题单', items: training },
    ...(auth.isLoggedIn ? [{ title: '团队', items: teamGroup }] : []),
    { title: '我的', items: mine },
    ...(more.length ? [{ title: '更多功能', items: more }] : [])
  ]
})

// 桌面侧栏：平时是 64px 图标条（一直看得见），鼠标移入或钉住就展开成 244px，
// 展开时外层跟着变宽把正文推开，不会压住内容
const hoverOpen = ref(false)
const expanded = computed(() => ui.sidebarPinned || hoverOpen.value)
const collapsed = computed(() => !expanded.value)
watch(
  () => route.fullPath,
  () => { hoverOpen.value = false }
)

function isActive(item: NavItem) {
  if (!item.match) return false
  if (item.match === 'home') return route.path === '/'
  if (item.match === '/u/') return route.path.startsWith('/u/')
  if (item.match === '/admin/judge') return route.path.startsWith('/admin/judge')
  if (item.match === '/admin') return route.path.startsWith('/admin') && !route.path.startsWith('/admin/judge')
  return route.path === item.match || route.path.startsWith(item.match + '/')
}
</script>

<template>
  <!-- 桌面端：64px 图标条常驻，鼠标移入或钉住时展开为 244px 并把正文推开 -->
  <div
    class="hidden lg:block shrink-0 relative z-30 transition-[width] duration-200 ease-out"
    :style="{ width: expanded ? '244px' : '64px' }"
    @mouseenter="hoverOpen = true"
    @mouseleave="hoverOpen = false"
  >
    <aside
      class="fixed left-0 bottom-0 z-30 bg-white/80 backdrop-blur-[12px] border-r border-ink-200 flex flex-col overflow-hidden transition-[width] duration-200 ease-out"
      :style="{ top: 'var(--header-h)', width: expanded ? '244px' : '64px' }"
    >
      <nav class="flex-1 overflow-y-auto overflow-x-hidden py-2">
        <template v-for="g in groups" :key="g.title">
          <p v-if="g.title && !collapsed" class="side-group">{{ g.title }}</p>
          <div v-else-if="g.title && collapsed" class="mx-3 my-2.5 border-t border-ink-100"></div>

          <template v-for="item in g.items" :key="g.title + item.label">
            <router-link
              v-if="!item.external"
              :to="item.to"
              class="side-item group"
              :class="[isActive(item) ? 'side-item-active' : '', collapsed ? '!justify-center !px-0' : '']"
              :title="item.label"
            >
              <AppIcon :name="item.icon" size="w-[17px] h-[17px]" class="shrink-0" />
              <span v-if="!collapsed" class="truncate">{{ item.label }}</span>
              <span v-else class="side-tip">{{ item.label }}</span>
            </router-link>
            <a
              v-else
              :href="item.to"
              target="_blank"
              rel="noreferrer"
              class="side-item group"
              :class="collapsed ? '!justify-center !px-0' : ''"
              :title="item.label"
            >
              <AppIcon :name="item.icon" size="w-[17px] h-[17px]" class="shrink-0" />
              <span v-if="!collapsed" class="truncate">{{ item.label }}</span>
              <span v-else class="side-tip">{{ item.label }}</span>
            </a>
          </template>
        </template>
      </nav>

      <div class="border-t border-ink-100 px-4 py-3 text-[12px] text-ink-400" :class="collapsed ? '!px-0 text-center' : ''">
        <template v-if="collapsed">FS</template>
        <template v-else>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-1.5 h-1.5 rounded-full bg-brand-500 shrink-0"></span>
            FS OJ · 本地自用
          </span>
        </template>
      </div>
    </aside>
  </div>

  <!-- 移动端抽屉 -->
  <div v-if="ui.drawerOpen" class="lg:hidden fixed inset-0 z-40">
    <div class="absolute inset-0 bg-ink-900/40 backdrop-blur-[2px]" @click="ui.closeDrawer()"></div>
    <aside class="absolute left-0 top-0 bottom-0 w-[244px] bg-white border-r border-ink-200 flex flex-col shadow-pop">
      <div class="h-[var(--header-h)] shrink-0 flex items-center gap-2 px-4 border-b border-ink-100">
        <img src="/logo.png" alt="FS OJ" class="w-7 h-7 object-contain" />
        <span class="text-[15px] font-bold bg-gradient-to-br from-brand-600 to-brand-800 bg-clip-text text-transparent">FS OJ</span>
      </div>
      <nav class="flex-1 overflow-y-auto py-2" @click="ui.closeDrawer()">
        <template v-for="g in groups" :key="g.title">
          <p v-if="g.title" class="side-group">{{ g.title }}</p>
          <template v-for="item in g.items" :key="'m' + g.title + item.label">
            <router-link
              v-if="!item.external"
              :to="item.to"
              class="side-item"
              :class="isActive(item) ? 'side-item-active' : ''"
            >
              <AppIcon :name="item.icon" size="w-[17px] h-[17px]" class="shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </router-link>
            <a v-else :href="item.to" target="_blank" rel="noreferrer" class="side-item">
              <AppIcon :name="item.icon" size="w-[17px] h-[17px]" class="shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </a>
          </template>
        </template>
      </nav>
    </aside>
  </div>
</template>

<style scoped>
/* 折叠态 tooltip：hover 时在图标右侧浮出 */
.side-tip {
  position: absolute;
  left: calc(100% + 8px);
  top: 50%;
  transform: translateY(-50%) translateX(-4px);
  padding: 4px 10px;
  border-radius: 8px;
  background: #16202e;
  color: #fff;
  font-size: 12px;
  line-height: 18px;
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transition: opacity 150ms cubic-bezier(0.2, 0, 0, 1), transform 150ms cubic-bezier(0.2, 0, 0, 1);
  z-index: 50;
  box-shadow: 0 8px 20px -8px rgba(16, 24, 40, 0.4);
}
.side-item:hover .side-tip {
  opacity: 1;
  transform: translateY(-50%) translateX(0);
}
</style>
