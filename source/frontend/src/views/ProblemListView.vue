<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { problemApi } from '@/api/problem'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import TagChip from '@/components/common/TagChip.vue'
import Pagination from '@/components/common/Pagination.vue'
import { DIFFICULTIES } from '@/utils/difficulty'
import { percent } from '@/utils/format'
import { aggregateSelected, type TagUnit } from '@/utils/tagGroup'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import EmptyState from '@/components/common/EmptyState.vue'
import DataTable from '@/components/common/DataTable.vue'
import FilterBar from '@/components/common/FilterBar.vue'
import TagPickerModal from '@/components/common/TagPickerModal.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import type { Problem, Tag } from '@/types'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const tags = ref<Tag[]>([])
// 标签上百个，不再在筛选区铺开，改成一个按钮弹窗里分类选
const tagPickerOpen = ref(false)
const pickedUnits = computed(() => aggregateSelected(tags.value, filters.tagIds))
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

const columns = [
  { key: 'status', label: '', width: '40px' },
  { key: 'fav', label: '', width: '44px' },
  { key: 'displayId', label: '编号', width: '96px', mono: true },
  { key: 'title', label: '题目' },
  { key: 'difficulty', label: '难度', width: '104px' },
  { key: 'tags', label: '标签', width: '236px' },
  { key: 'acceptRate', label: '通过率', width: '88px', align: 'right' as const, mono: true },
  { key: 'submitCount', label: '提交', width: '76px', align: 'right' as const, mono: true }
]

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

function applyTags(ids: number[]) {
  pushQuery({ tagIds: ids, page: 1 })
}

/** 点掉一个已选项：来源大类会连同组内所有标签一起去掉 */
function removeUnit(u: TagUnit) {
  applyTags(filters.tagIds.filter((id) => !u.tagIds.includes(id)))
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
  if (p.myStatus === 'solved') return { cls: 'bg-ok-600', title: '已通过' }
  if (p.myStatus === 'attempted') return { cls: 'bg-accent-500', title: '尝试过' }
  return { cls: 'bg-ink-300', title: '未做' }
}
</script>

<template>
  <div class="page-wrap">
    <PageHeader title="题库">
      <template #title-extra>
        <span class="chip chip-outline num">共 {{ total }} 题</span>
      </template>
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="reset">
          <AppIcon name="refresh" size="w-3.5 h-3.5" class="shrink-0" />
          重置筛选
        </button>
      </template>
    </PageHeader>

    <div class="card p-3.5">
      <FilterBar :count="total ? `共 ${total} 道题` : ''" reset-label="重置">
        <div class="relative">
          <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-3 top-1/2 -translate-y-1/2 text-ink-400" />
          <input
            v-model="filters.keyword"
            class="filter-field !pl-9 w-64"
            placeholder="题号或名称"
            @keyup.enter="pushQuery({ keyword: filters.keyword, page: 1 })"
          />
        </div>
        <select v-model="filters.difficulty" class="filter-field w-36" @change="pushQuery({ difficulty: filters.difficulty, page: 1 })">
          <option value="">全部难度</option>
          <option v-for="d in DIFFICULTIES" :key="d.value" :value="d.value">{{ d.name }}</option>
        </select>
        <select
          v-if="auth.isLoggedIn"
          v-model="filters.status"
          class="filter-field w-32"
          @change="pushQuery({ status: filters.status, page: 1 })"
        >
          <option value="all">全部状态</option>
          <option value="todo">未做</option>
          <option value="attempted">尝试过</option>
          <option value="solved">已通过</option>
        </select>
        <button
          class="filter-field w-40 flex items-center justify-between gap-2 text-left"
          :class="filters.tagIds.length ? '!border-brand-300 !text-brand-700' : ''"
          @click="tagPickerOpen = true"
        >
          <span class="flex items-center gap-1.5 truncate">
            <AppIcon name="filter" size="w-3.5 h-3.5 shrink-0" class="text-ink-400" />
            <span class="truncate">{{ pickedUnits.length ? `已选 ${pickedUnits.length} 项` : '筛选标签' }}</span>
          </span>
          <AppIcon name="chevron-down" size="w-3.5 h-3.5 shrink-0" class="text-ink-400" />
        </button>
        <template #extra>
          <button class="btn btn-primary btn-sm" @click="pushQuery({ keyword: filters.keyword, page: 1 })">搜索</button>
        </template>
      </FilterBar>

      <div v-if="filters.tagIds.length" class="flex flex-wrap items-center gap-1.5 mt-3 pt-3 border-t border-ink-100">
        <span class="text-[12px] text-ink-500">已选标签</span>
        <TagChip
          v-for="u in pickedUnits"
          :key="u.key"
          :name="u.label"
          active
          clickable
          @click="removeUnit(u)"
        />
        <button class="text-[12px] text-brand-700 hover:underline px-1" @click="applyTags([])">清空</button>
      </div>
    </div>

    <TagPickerModal
      v-model:open="tagPickerOpen"
      :tags="tags"
      :selected="filters.tagIds"
      @confirm="applyTags"
    />

    <div class="card mt-3 overflow-hidden">
      <DataTable :columns="columns" :rows="list" :row-to="(r: any) => '/problems/' + r.displayId">
        <template #cell-status="{ row }">
          <span class="inline-block w-2 h-2 rounded-full shrink-0" :class="statusDot(row).cls" :title="statusDot(row).title"></span>
        </template>
        <template #cell-fav="{ row }">
          <button
            class="text-[15px] leading-none transition-colors"
            :class="row.myFavorite ? 'text-accent-500' : 'text-ink-300 hover:text-accent-500'"
            :title="row.myFavorite ? '取消收藏' : '收藏这道题'"
            @click.stop="toggleFavorite(row)"
          >
            {{ row.myFavorite ? '★' : '☆' }}
          </button>
        </template>
        <template #cell-displayId="{ row }">
          <span class="text-[12px] text-ink-400">{{ row.displayId }}</span>
        </template>
        <template #cell-title="{ row }">
          <router-link :to="`/problems/${row.displayId}`" class="block text-[13px] font-medium text-ink-800 hover:text-brand-700 truncate">
            {{ row.title }}
          </router-link>
        </template>
        <template #cell-difficulty="{ row }">
          <DifficultyBadge :value="row.difficulty" compact />
        </template>
        <template #cell-tags="{ row }">
          <div class="flex flex-nowrap items-center gap-1 overflow-hidden">
            <TagChip v-for="t in row.tags.slice(0, 2)" :key="t.id" :name="t.name" class="shrink-0" />
            <span v-if="row.tags.length > 2" class="text-[11px] text-ink-400 shrink-0">+{{ row.tags.length - 2 }}</span>
          </div>
        </template>
        <template #cell-acceptRate="{ row }">
          <span class="text-[12px] text-ink-500">{{ percent(row.acceptCount, row.submitCount) }}</span>
        </template>
        <template #cell-submitCount="{ row }">
          <span class="text-[12px] text-ink-400">{{ row.submitCount }}</span>
        </template>
        <template #empty>
          <EmptyState v-if="!loading && !list.length" icon="search" title="没有符合条件的题目">
            <button class="btn btn-primary btn-sm" @click="reset">重置筛选</button>
          </EmptyState>
          <p v-else-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
        </template>
      </DataTable>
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
