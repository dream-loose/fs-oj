<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { meApi } from '@/api/me'
import { problemApi } from '@/api/problem'
import { useUiStore } from '@/stores/ui'
import type { Problem } from '@/types'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'
import DataTable from '@/components/common/DataTable.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

type Column = {
  key: string
  label: string
  width?: string
  align?: 'left' | 'right' | 'center'
  mono?: boolean
  nowrap?: boolean
}

const ui = useUiStore()

const list = ref<Problem[]>([])
const loading = ref(true)
const showCopy = ref(false)
const keyword = ref('')
const pool = ref<Problem[]>([])
const searching = ref(false)

const problemColumns: Column[] = [
  { key: 'displayId', label: '编号', width: '110px', mono: true },
  { key: 'title', label: '标题' },
  { key: 'difficulty', label: '难度', width: '110px' },
  { key: 'visibility', label: '可见性', width: '110px' },
  { key: 'caseCount', label: '测试点', width: '100px', align: 'right', mono: true },
  { key: 'ops', label: '操作', width: '220px', align: 'right' }
]

const counts = computed(() => ({
  all: list.value.length,
  pub: list.value.filter((p) => p.visibility === 'public').length,
  priv: list.value.filter((p) => p.visibility === 'private').length,
  ct: list.value.filter((p) => p.visibility === 'contest').length
}))

function visMeta(v?: string) {
  if (v === 'private') return { text: '仅自己', cls: 'badge-gray' }
  if (v === 'contest') return { text: '赛时可见', cls: 'badge-amber' }
  return { text: '公开', cls: 'badge-green' }
}

async function load() {
  loading.value = true
  try {
    list.value = await meApi.problems()
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}

async function search() {
  searching.value = true
  try {
    const res = await problemApi.list({ keyword: keyword.value.trim(), pageSize: 30 })
    pool.value = res.list
  } finally {
    searching.value = false
  }
}

async function copy(pid: number) {
  try {
    const p = await meApi.copyProblem(pid)
    ui.toast(`已复制成 ${p.displayId}，可以去改题面、配测试点`, 'success')
    showCopy.value = false
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '复制失败', 'error')
  }
}

async function remove(p: Problem) {
  if (!window.confirm(`删除 ${p.displayId}「${p.title}」？测试点会一起删掉。`)) return
  try {
    await meApi.deleteProblem(p.id)
    ui.toast('已删除', 'success')
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

onMounted(load)
</script>

<template>
  <div class="page-wrap">
    <PageHeader title="我的题库">
      <template #actions>
        <button class="btn btn-ghost" @click="showCopy = !showCopy; if (showCopy && !pool.length) search()">
          <AppIcon name="download" size="w-[15px] h-[15px]" class="shrink-0" />
          {{ showCopy ? '收起复制面板' : '从公共题库复制' }}
        </button>
        <router-link to="/my/problem/new" class="btn btn-primary">
          <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
          新建题目
        </router-link>
      </template>
    </PageHeader>

    <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
      <StatTile label="全部" :value="counts.all" unit="题" icon="book" />
      <StatTile label="公开" :value="counts.pub" unit="题" tone="brand" icon="eye" />
      <StatTile label="仅自己" :value="counts.priv" unit="题" icon="lock" />
      <StatTile label="赛时" :value="counts.ct" unit="题" tone="accent" icon="trophy" />
    </div>

    <SectionCard v-if="showCopy" title="从公共题库复制" icon="download" class="mt-4">
      <div class="flex gap-2">
        <div class="relative flex-1">
          <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
          <input
            v-model="keyword"
            class="input w-full !pl-9"
            placeholder="搜一道公共题，题面、标签、测试点会一起复制过来"
            @keyup.enter="search"
          />
        </div>
        <button class="btn btn-ghost" :disabled="searching" @click="search">{{ searching ? '搜索中…' : '搜索' }}</button>
      </div>

      <div v-if="pool.length" class="inner-panel mt-3 max-h-60 divide-y divide-ink-100 overflow-y-auto">
        <div v-for="p in pool" :key="p.id" class="flex items-center gap-2 px-3 py-2.5">
          <span class="num w-16 shrink-0 text-[12px] text-ink-400">{{ p.displayId }}</span>
          <span class="truncate text-[13px] text-ink-800">{{ p.title }}</span>
          <DifficultyBadge :value="p.difficulty" compact class="shrink-0" />
          <span class="num shrink-0 text-[12px] text-ink-400">{{ p.caseCount }} 点</span>
          <button class="btn btn-ghost btn-xs ml-auto shrink-0" @click="copy(p.id)">复制</button>
        </div>
      </div>
      <EmptyState v-else icon="search" title="搜索公共题库" compact />
    </SectionCard>

    <SectionCard title="题目列表" icon="book" class="mt-4" flush>
      <template #extra>
        <span class="num text-[12px] text-ink-400">{{ list.length }} 题</span>
      </template>

      <DataTable v-if="list.length" :columns="problemColumns" :rows="list" :row-to="(r: any) => '/problems/' + r.displayId">
        <template #cell-displayId="{ row }">
          <router-link :to="`/problems/${row.displayId}`" class="num text-ink-500 hover:text-brand-700">{{ row.displayId }}</router-link>
        </template>
        <template #cell-title="{ row }">
          <router-link :to="`/problems/${row.displayId}`" class="text-[13px] text-ink-800 hover:text-brand-700">{{ row.title }}</router-link>
        </template>
        <template #cell-difficulty="{ row }">
          <DifficultyBadge :value="row.difficulty" compact />
        </template>
        <template #cell-visibility="{ row }">
          <span class="badge" :class="visMeta(row.visibility).cls">{{ visMeta(row.visibility).text }}</span>
        </template>
        <template #cell-caseCount="{ row }">
          <span :class="row.caseCount ? 'text-ink-600' : 'text-rose-500'">{{ row.caseCount || '未上传' }}</span>
        </template>
        <template #cell-ops="{ row }">
          <div class="action-group justify-end">
            <router-link :to="`/my/problem/${row.id}/edit`" class="action-btn">编辑</router-link>
            <router-link :to="`/my/problem/${row.id}/testdata`" class="action-btn">测试点</router-link>
            <button class="action-btn action-btn-danger" @click="remove(row)">删除</button>
          </div>
        </template>
      </DataTable>

      <EmptyState v-else-if="!loading" icon="book" title="还没有自己的题">
        <router-link to="/my/problem/new" class="btn btn-primary btn-sm">新建题目</router-link>
        <button class="btn btn-ghost btn-sm" @click="showCopy = true; if (!pool.length) search()">从公共题库复制</button>
      </EmptyState>

      <p v-else class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
    </SectionCard>
  </div>
</template>
