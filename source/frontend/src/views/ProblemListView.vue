<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { problemApi } from '@/api/problem'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import TagChip from '@/components/common/TagChip.vue'
import Pagination from '@/components/common/Pagination.vue'
import { DIFFICULTIES } from '@/utils/difficulty'
import { percent } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import type { Problem, Tag } from '@/types'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const tags = ref<Tag[]>([])
const list = ref<Problem[]>([])
const total = ref(0)
const loading = ref(true)

const filters = reactive({
  keyword: '',
  difficulty: '',
  tagIds: [] as number[],
  status: 'all',
  page: 1,
  pageSize: 20
})

async function toggleFavorite(p: Problem) {
  if (!auth.isLoggedIn) {
    ui.toast('登录后才能收藏题目', 'info')
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  try {
    const res = await problemApi.toggleFavorite(p.displayId)
    p.myFavorite = res.favorited
    ui.toast(res.favorited ? `已收藏 ${p.displayId}` : `已取消收藏 ${p.displayId}`, 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

function readQuery() {
  filters.keyword = (route.query.keyword as string) || ''
  filters.difficulty = (route.query.difficulty as string) || ''
  filters.status = (route.query.status as string) || 'all'
  filters.tagIds = route.query.tagIds ? String(route.query.tagIds).split(',').map(Number) : []
  filters.page = Number(route.query.page) || 1
}

function pushQuery(patch: Record<string, any> = {}) {
  const query: Record<string, any> = {}
  const merged = { ...filters, ...patch }
  if (merged.keyword) query.keyword = merged.keyword
  if (merged.difficulty) query.difficulty = merged.difficulty
  if (merged.status && merged.status !== 'all') query.status = merged.status
  if (merged.tagIds?.length) query.tagIds = merged.tagIds.join(',')
  if (merged.page && merged.page > 1) query.page = merged.page
  router.replace({ path: '/problems', query })
}

async function fetchList() {
  loading.value = true
  try {
    const res = await problemApi.list({
      keyword: filters.keyword || undefined,
      difficulty: filters.difficulty || undefined,
      tagIds: filters.tagIds.length ? filters.tagIds.join(',') : undefined,
      status: filters.status,
      page: filters.page,
      pageSize: filters.pageSize
    })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

function toggleTag(id: number) {
  const next = filters.tagIds.includes(id) ? filters.tagIds.filter((t) => t !== id) : [...filters.tagIds, id]
  pushQuery({ tagIds: next, page: 1 })
}

function reset() {
  router.replace({ path: '/problems' })
}

onMounted(async () => {
  tags.value = await problemApi.tags()
})

watch(
  () => route.query,
  () => {
    readQuery()
    fetchList()
  },
  { immediate: true }
)

function statusDot(p: Problem) {
  if (p.myStatus === 'solved') return { cls: 'bg-brand-500', title: '已通过' }
  if (p.myStatus === 'attempted') return { cls: 'bg-amber-400', title: '尝试过' }
  return { cls: 'bg-ink-300', title: '未做' }
}
</script>

<template>
  <div class="page-wrap">
    <div class="page-head">
      <div>
        <h1 class="page-title">题库</h1>
        <p class="page-subtitle">共 {{ total }} 道题 · 关键词、标签、难度与通过状态都能筛</p>
      </div>
      <button class="btn btn-ghost btn-sm" @click="reset">
        <AppIcon name="refresh" size="w-3.5 h-3.5" class="shrink-0" />
        重置筛选
      </button>
    </div>

    <div class="card mt-4">
      <div class="p-3 space-y-3">
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative">
            <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
            <input
              v-model="filters.keyword"
              class="input !pl-8 w-64"
              placeholder="题目编号或名称，回车搜索"
              @keyup.enter="pushQuery({ keyword: filters.keyword, page: 1 })"
            />
          </div>
          <select v-model="filters.difficulty" class="select w-36" @change="pushQuery({ difficulty: filters.difficulty, page: 1 })">
            <option value="">全部难度</option>
            <option v-for="d in DIFFICULTIES" :key="d.value" :value="d.value">{{ d.name }}</option>
          </select>
          <select
            v-if="auth.isLoggedIn"
            v-model="filters.status"
            class="select w-32"
            @change="pushQuery({ status: filters.status, page: 1 })"
          >
            <option value="all">全部状态</option>
            <option value="todo">未做</option>
            <option value="attempted">尝试过</option>
            <option value="solved">已通过</option>
          </select>
          <button class="btn btn-primary btn-sm" @click="pushQuery({ keyword: filters.keyword, page: 1 })">搜索</button>
        </div>

        <div class="flex flex-wrap items-center gap-1.5 pt-2.5 border-t border-ink-100">
          <span class="text-[12px] text-ink-400 mr-1">标签</span>
          <TagChip
            v-for="t in tags"
            :key="t.id"
            :name="t.name"
            :active="filters.tagIds.includes(t.id)"
            clickable
            @click="toggleTag(t.id)"
          />
        </div>
      </div>
    </div>

    <div class="card mt-3 overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="!w-8"></th>
            <th class="!w-8"></th>
            <th class="!w-20">编号</th>
            <th>题目</th>
            <th class="!w-[104px]">难度</th>
            <th class="!w-[220px]">标签</th>
            <th class="!w-20 text-right">通过率</th>
            <th class="!w-16 text-right">提交</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.id">
            <td>
              <span class="inline-block w-2 h-2 rounded-full shrink-0" :class="statusDot(p).cls" :title="statusDot(p).title"></span>
            </td>
            <td>
              <button
                class="text-[15px] leading-none transition-colors"
                :class="p.myFavorite ? 'text-amber-500' : 'text-ink-300 hover:text-amber-500'"
                :title="p.myFavorite ? '取消收藏' : '收藏这道题'"
                @click.stop="toggleFavorite(p)"
              >
                {{ p.myFavorite ? '★' : '☆' }}
              </button>
            </td>
            <td class="font-mono text-[12px] text-ink-400">{{ p.displayId }}</td>
            <td class="max-w-0">
              <router-link :to="`/problems/${p.displayId}`" class="block text-[13px] text-ink-800 hover:text-brand-700 truncate">
                {{ p.title }}
              </router-link>
            </td>
            <td><DifficultyBadge :value="p.difficulty" compact /></td>
            <td>
              <div class="flex flex-wrap gap-1">
                <TagChip v-for="t in p.tags" :key="t.id" :name="t.name" />
              </div>
            </td>
            <td class="table-num text-[12px] text-ink-500">{{ percent(p.acceptCount, p.submitCount) }}</td>
            <td class="table-num text-[12px] text-ink-400">{{ p.submitCount }}</td>
          </tr>
        </tbody>
      </table>

      <EmptyState
        v-if="!loading && !list.length"
        icon="search"
        title="没有符合条件的题目"
        desc="换个关键词，或者放宽筛选条件"
      >
        <button class="btn btn-ghost btn-sm" @click="reset">重置筛选</button>
      </EmptyState>

      <p v-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
    </div>

    <div class="mt-3">
      <Pagination
        :page="filters.page"
        :page-size="filters.pageSize"
        :total="total"
        @update:page="(p) => pushQuery({ page: p })"
      />
    </div>
  </div>
</template>
