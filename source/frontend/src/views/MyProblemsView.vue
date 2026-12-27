<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { meApi } from '@/api/me'
import { problemApi } from '@/api/problem'
import { useUiStore } from '@/stores/ui'
import type { Problem } from '@/types'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

const ui = useUiStore()

const list = ref<Problem[]>([])
const loading = ref(true)
const showCopy = ref(false)
const keyword = ref('')
const pool = ref<Problem[]>([])
const searching = ref(false)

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
    <div class="page-head">
      <div>
        <h1 class="page-title">我的题库</h1>
        <p class="page-subtitle">自己出的题可以公开、设成赛时题，或者只留给自己</p>
      </div>
      <div class="flex items-center gap-2">
        <button class="btn btn-ghost" @click="showCopy = !showCopy; if (showCopy && !pool.length) search()">
          <AppIcon name="download" size="w-[15px] h-[15px]" class="shrink-0" />
          {{ showCopy ? '收起复制面板' : '从公共题库复制' }}
        </button>
        <router-link to="/my/problem/new" class="btn btn-primary">
          <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
          新建题目
        </router-link>
      </div>
    </div>

    <div class="mt-4 grid grid-cols-2 sm:grid-cols-4 gap-2.5">
      <div class="stat-tile">
        <p class="stat-label">全部</p>
        <p class="stat-value !text-[18px]">{{ counts.all }}</p>
      </div>
      <div class="stat-tile">
        <p class="stat-label">公开</p>
        <p class="stat-value !text-[18px] text-brand-700">{{ counts.pub }}</p>
      </div>
      <div class="stat-tile">
        <p class="stat-label">仅自己</p>
        <p class="stat-value !text-[18px]">{{ counts.priv }}</p>
      </div>
      <div class="stat-tile">
        <p class="stat-label">赛时</p>
        <p class="stat-value !text-[18px] text-amber-700">{{ counts.ct }}</p>
      </div>
    </div>

    <div v-if="showCopy" class="card card-pad mt-3 space-y-2">
      <div class="flex gap-2">
        <div class="relative flex-1">
          <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
          <input
            v-model="keyword"
            class="input !pl-8 w-full"
            placeholder="搜一道公共题，题面、标签、测试点会一起复制过来"
            @keyup.enter="search"
          />
        </div>
        <button class="btn btn-ghost" :disabled="searching" @click="search">{{ searching ? '搜索中…' : '搜索' }}</button>
      </div>
      <div v-if="pool.length" class="max-h-60 overflow-y-auto inner-panel divide-y divide-ink-100">
        <div v-for="p in pool" :key="p.id" class="px-2.5 py-2 flex items-center gap-2">
          <span class="font-mono text-[12px] text-ink-400 w-16 shrink-0">{{ p.displayId }}</span>
          <span class="text-[13px] text-ink-800 truncate">{{ p.title }}</span>
          <DifficultyBadge :value="p.difficulty" compact class="shrink-0" />
          <span class="text-[12px] text-ink-400 tabular-nums shrink-0">{{ p.caseCount }} 点</span>
          <button class="btn btn-ghost btn-xs ml-auto shrink-0" @click="copy(p.id)">复制</button>
        </div>
      </div>
      <p v-else class="text-[12px] text-ink-400">回车搜一下，比如「A+B」</p>
    </div>

    <div class="card mt-3 overflow-hidden">
      <div class="panel-head">
        <span class="panel-title">题目列表</span>
        <span class="panel-extra tabular-nums">共 {{ list.length }} 题</span>
      </div>

      <table v-if="list.length" class="table-base">
        <thead>
          <tr>
            <th class="w-24">编号</th>
            <th>标题</th>
            <th class="w-40">难度</th>
            <th class="w-28">可见性</th>
            <th class="w-24 text-center">测试点</th>
            <th class="w-52 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.id">
            <td>
              <router-link :to="`/problems/${p.displayId}`" class="font-mono text-[12px] text-ink-500 hover:text-brand-700">{{ p.displayId }}</router-link>
            </td>
            <td>
              <router-link :to="`/problems/${p.displayId}`" class="text-[13px] text-ink-800 hover:text-brand-700">{{ p.title }}</router-link>
            </td>
            <td><DifficultyBadge :value="p.difficulty" compact /></td>
            <td><span class="badge" :class="visMeta(p.visibility).cls">{{ visMeta(p.visibility).text }}</span></td>
            <td class="table-num text-[12px]" :class="p.caseCount ? 'text-ink-600' : 'text-rose-500'">
              {{ p.caseCount || '未上传' }}
            </td>
            <td>
              <div class="action-group justify-end">
                <router-link :to="`/my/problem/${p.id}/edit`" class="action-btn">编辑</router-link>
                <router-link :to="`/my/problem/${p.id}/testdata`" class="action-btn">测试点</router-link>
                <button class="action-btn action-btn-danger" @click="remove(p)">删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <EmptyState
        v-else-if="!loading"
        icon="book"
        title="还没有自己的题"
        desc="新建一道，或者从公共题库复制一道来改"
      >
        <router-link to="/my/problem/new" class="btn btn-primary btn-sm">新建题目</router-link>
        <button class="btn btn-ghost btn-sm" @click="showCopy = true; if (!pool.length) search()">从公共题库复制</button>
      </EmptyState>

      <p v-else class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
    </div>
  </div>
</template>
