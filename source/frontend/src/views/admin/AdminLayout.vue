<script setup lang="ts">
import { useRoute } from 'vue-router'
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()

const navGroups = [
  {
    title: '内容管理',
    items: [
      { to: '/admin/problems', label: '题目', icon: 'book' },
      { to: '/admin/training', label: '题单', icon: 'link' },
      { to: '/admin/chapters', label: '训练', icon: 'check' },
      { to: '/admin/tags', label: '标签', icon: 'hash' },
      { to: '/admin/contests', label: '比赛', icon: 'trophy' }
    ]
  },
  {
    title: '社区与用户',
    items: [
      { to: '/admin/tickets', label: '工单大厅', icon: 'mail' },
      { to: '/admin/users', label: '用户', icon: 'user' },
      { to: '/admin/solutions', label: '题解审核', icon: 'chat' },
      { to: '/admin/plagiarism', label: '代码查重', icon: 'search' }
    ]
  },
  {
    title: '站点与系统',
    items: [
      { to: '/admin/learning', label: '学习中心', icon: 'book' },
      { to: '/admin/announcements', label: '公告', icon: 'bell' },
      { to: '/admin/judge', label: '评测机', icon: 'cpu' }
    ]
  }
]

function isActive(to: string) {
  return route.path.startsWith(to)
}
</script>

<template>
  <div class="px-4 lg:px-6 py-5">
    <header class="page-head">
      <div class="flex items-center gap-3 min-w-0">
        <span class="w-11 h-11 rounded-2xl bg-gradient-to-br from-brand-500 to-brand-800 text-white grid place-items-center shrink-0 shadow-[0_10px_22px_-10px_rgba(30,109,217,0.7)]">
          <AppIcon name="shield" size="w-[22px] h-[22px]" />
        </span>
        <h1 class="page-title truncate">管理后台</h1>
      </div>
      <router-link to="/problems" class="btn btn-ghost btn-sm">
        <AppIcon name="arrow-left" size="w-3.5 h-3.5" />
        返回前台
      </router-link>
    </header>

    <div class="grid lg:grid-cols-[216px_minmax(0,1fr)] gap-5 items-start">
      <aside class="card overflow-hidden lg:sticky lg:top-[72px]">
        <div class="px-4 h-10 flex items-center justify-between border-b border-ink-100 bg-ink-50/60">
          <span class="text-[12px] font-semibold text-ink-500 tracking-wide">管理菜单</span>
          <span class="w-1.5 h-1.5 rounded-full bg-brand-500"></span>
        </div>
        <nav class="py-1.5">
          <template v-for="g in navGroups" :key="g.title">
            <p class="side-group">{{ g.title }}</p>
            <router-link
              v-for="n in g.items"
              :key="n.to"
              :to="n.to"
              class="side-item"
              :class="isActive(n.to) ? 'side-item-active' : ''"
            >
              <AppIcon :name="n.icon" size="w-[16px] h-[16px]" class="shrink-0" />
              <span class="truncate">{{ n.label }}</span>
            </router-link>
          </template>
        </nav>
        <div class="border-t border-ink-100 px-4 py-2.5 text-[12px] text-ink-400">
          FS OJ · 管理后台
        </div>
      </aside>

      <div class="min-w-0">
        <router-view />
      </div>
    </div>
  </div>
</template>

