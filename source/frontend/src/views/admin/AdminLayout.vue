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
    <div class="flex flex-wrap items-center justify-between gap-3 mb-5">
      <div class="flex items-center gap-3">
        <span class="w-10 h-10 rounded-[6px] bg-brand-50 border border-brand-100 text-brand-700 grid place-items-center shrink-0">
          <AppIcon name="shield" size="w-[20px] h-[20px]" />
        </span>
        <div>
          <h1 class="text-[18px] font-bold leading-6 text-ink-900">管理后台</h1>
          <p class="text-[12px] text-ink-500 mt-0.5">题目、测试数据、标签、比赛与用户管理</p>
        </div>
      </div>
      <router-link to="/problems" class="btn btn-ghost btn-sm">
        <AppIcon name="arrow-left" size="w-3.5 h-3.5" />
        返回前台
      </router-link>
    </div>

    <div class="grid lg:grid-cols-[212px_minmax(0,1fr)] gap-5 items-start">
      <aside class="card overflow-hidden lg:sticky lg:top-[72px]">
        <div class="px-4 h-10 flex items-center justify-between border-b border-ink-100 bg-ink-50/60">
          <span class="text-[12px] font-semibold text-ink-500 tracking-wide">管理菜单</span>
          <span class="w-1.5 h-1.5 rounded-full bg-brand-500"></span>
        </div>
        <nav class="py-2">
          <template v-for="g in navGroups" :key="g.title">
            <p class="px-4 pt-3 pb-1 text-[11px] font-medium text-ink-400 tracking-wide">{{ g.title }}</p>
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
        <div class="border-t border-ink-100 px-4 py-2.5 text-[11px] text-ink-400">
          FS OJ · 管理后台
        </div>
      </aside>

      <div class="min-w-0">
        <router-view />
      </div>
    </div>
  </div>
</template>
