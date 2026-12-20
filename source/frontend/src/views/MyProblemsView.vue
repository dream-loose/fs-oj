<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { meApi } from '@/api/me'
import { problemApi } from '@/api/problem'
import { useUiStore } from '@/stores/ui'
import type { Problem } from '@/types'
import { DIFFICULTIES } from '@/utils/difficulty'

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

function diffName(v: number) {
  return DIFFICULTIES.find((d) => d.value === v)?.name || '—'
}

function visMeta(v?: string) {
  if (v === 'private') return { text: '仅自己可见', cls: '!bg-slate-100 !text-slate-600' }
  if (v === 'contest') return { text: '赛时可见', cls: '!bg-amber-50 !text-amber-700' }
  return { text: '公开', cls: '!bg-brand-50 !text-brand-700' }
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
  <div class="px-4 lg:px-6 py-4 max-w-[1180px]">
    <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">我的题库</h1>
        <p class="text-xs text-ink-400 mt-1">
          自己攒的题：可以公开、只给自己看，或者设成「赛时可见」——平时谁也看不到，比赛时才放出来
        </p>
      </div>
      <div class="flex gap-2">
        <button class="btn btn-ghost btn-sm" @click="showCopy = !showCopy; if (showCopy && !pool.length) search()">
          {{ showCopy ? '收起' : '从公共题库复制' }}
        </button>
        <router-link to="/my/problem/new" class="btn btn-primary btn-sm">新建题目</router-link>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2 mb-3 text-[12px] text-ink-500">
      <span class="chip">共 {{ counts.all }} 题</span>
      <span class="chip !bg-brand-50 !text-brand-700">公开 {{ counts.pub }}</span>
      <span class="chip !bg-slate-100 !text-slate-600">仅自己 {{ counts.priv }}</span>
      <span class="chip !bg-amber-50 !text-amber-700">赛时 {{ counts.ct }}</span>
    </div>

    <div v-if="showCopy" class="card card-pad space-y-2 mb-3">
      <div class="flex gap-2">
        <input
          v-model="keyword"
          class="input flex-1"
          placeholder="搜一道公共题复制过来（题面、标签、测试点一起带过来）"
          @keyup.enter="search"
        />
        <button class="btn btn-ghost btn-sm" :disabled="searching" @click="search">搜索</button>
      </div>
      <div v-if="pool.length" class="max-h-60 overflow-y-auto border border-ink-100 rounded-sm divide-y divide-ink-50 bg-white">
        <div v-for="p in pool" :key="p.id" class="px-2.5 py-1.5 flex items-center gap-2 text-[12px]">
          <span class="font-mono text-ink-400">{{ p.displayId }}</span>
          <span class="text-ink-800 truncate">{{ p.title }}</span>
          <span class="text-[10.5px] text-ink-400">{{ diffName(p.difficulty) }} · {{ p.caseCount }} 点</span>
          <button class="btn btn-ghost btn-sm !h-7 !px-2 ml-auto" @click="copy(p.id)">复制</button>
        </div>
      </div>
      <p v-else class="text-[11.5px] text-ink-400">回车搜一下，比如搜「A+B」</p>
    </div>

    <div class="card overflow-hidden">
      <table v-if="list.length" class="table-base">
        <thead>
          <tr>
            <th class="w-24">编号</th>
            <th>标题</th>
            <th class="w-20">难度</th>
            <th class="w-28">可见性</th>
            <th class="w-20 text-center">测试点</th>
            <th class="w-56 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.id">
            <td class="font-mono text-[12px]">
              <router-link :to="`/problems/${p.displayId}`" class="text-ink-500 hover:text-brand-700">{{ p.displayId }}</router-link>
            </td>
            <td class="text-[12.5px] text-ink-800">{{ p.title }}</td>
            <td class="text-[11.5px] text-ink-500">{{ diffName(p.difficulty) }}</td>
            <td>
              <span class="chip" :class="visMeta(p.visibility).cls">{{ visMeta(p.visibility).text }}</span>
            </td>
            <td class="text-center text-[12px] tabular-nums" :class="p.caseCount ? 'text-ink-600' : 'text-rose-500'">
              {{ p.caseCount || '未上传' }}
            </td>
            <td class="text-right">
              <div class="inline-flex gap-1">
                <router-link :to="`/my/problem/${p.id}/edit`" class="btn btn-ghost btn-sm !h-7 !px-2">编辑</router-link>
                <router-link :to="`/my/problem/${p.id}/testdata`" class="btn btn-ghost btn-sm !h-7 !px-2">测试点</router-link>
                <button class="btn btn-danger btn-sm !h-7 !px-2" @click="remove(p)">删除</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="p-12 text-center text-[13px] text-ink-400">
        还没有自己的题。点右上角「新建题目」，或者从公共题库复制一道来改。
      </p>
    </div>
  </div>
</template>
