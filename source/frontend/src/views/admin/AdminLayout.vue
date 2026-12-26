<script setup lang="ts">
import { useRoute } from 'vue-router'
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()

const navs = [
  { to: '/admin/problems', label: '题目管理', icon: 'book' },
  { to: '/admin/training', label: '题单管理', icon: 'book' },
  { to: '/admin/chapters', label: '训练管理', icon: 'check' },
  { to: '/admin/tags', label: '标签管理', icon: 'link' },
  { to: '/admin/contests', label: '比赛管理', icon: 'trophy' },
  { to: '/admin/tickets', label: '工单大厅', icon: 'mail' },
  { to: '/admin/contest-requests', label: '比赛审核', icon: 'shield' },
  { to: '/admin/users', label: '用户管理', icon: 'user' },
  { to: '/admin/solutions', label: '题解审核', icon: 'chat' },
  { to: '/admin/plagiarism', label: '代码查重', icon: 'search' },
  { to: '/admin/learning', label: '学习中心', icon: 'book' },
  { to: '/admin/announcements', label: '公告管理', icon: 'bell' },
  { to: '/admin/judge', label: '评测机', icon: 'cpu' }
]

function isActive(to: string) {
  return route.path.startsWith(to)
}
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="flex items-center justify-between mb-4">
      <div>
        <h1 class="text-lg font-semibold text-slate-900">管理后台</h1>
        <p class="text-xs text-slate-400 mt-1">题目、测试数据、标签、比赛与用户管理</p>
      </div>
      <router-link to="/problems" class="btn btn-ghost btn-sm">返回前台</router-link>
    </div>

    <div class="grid lg:grid-cols-[200px_minmax(0,1fr)] gap-5 items-start">
      <aside class="bg-white border border-ink-200 rounded overflow-hidden lg:sticky lg:top-[72px]">
        <p class="px-3 py-2 text-[11px] text-ink-400 border-b border-ink-100">管理菜单</p>
        <router-link
          v-for="n in navs"
          :key="n.to"
          :to="n.to"
          class="side-item"
          :class="isActive(n.to) ? 'side-item-active' : ''"
        >
          <AppIcon :name="n.icon" size="w-[17px] h-[17px]" class="shrink-0" />
          <span class="truncate">{{ n.label }}</span>
        </router-link>
      </aside>

      <div class="min-w-0">
        <router-view />
      </div>
    </div>
  </div>
</template>
