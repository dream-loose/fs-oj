<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminChapterApi } from '@/api/chapter'
import { problemApi } from '@/api/problem'
import MdField from '@/components/admin/MdField.vue'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import { useUiStore } from '@/stores/ui'
import type { Chapter, ChapterProblem, Problem } from '@/types'

const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const id = computed(() => String(route.params.id || ''))
const loading = ref(true)
const saving = ref(false)
const savingProblems = ref(false)

const form = ref({
  title: '',
  group: '',
  summary: '',
  content: '',
  passPercent: 60,
  enabled: true
})
const problems = ref<ChapterProblem[]>([])
const groups = ref<string[]>([])

// 题库搜索
const keyword = ref('')
const searching = ref(false)
const results = ref<Problem[]>([])

async function load() {
  loading.value = true
  try {
    const [res, all] = await Promise.all([adminChapterApi.detail(id.value), adminChapterApi.list()])
    form.value = {
      title: res.chapter.title,
      group: res.chapter.group,
      summary: res.chapter.summary,
      content: res.chapter.content || '',
      passPercent: res.chapter.passPercent,
      enabled: res.chapter.enabled
    }
    problems.value = res.problems
    groups.value = [...new Set(all.map((c) => c.group).filter(Boolean))]
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

async function save() {
  if (!form.value.title.trim()) return ui.toast('标题不能为空', 'error')
  saving.value = true
  try {
    await adminChapterApi.update(id.value, { ...form.value })
    ui.toast('已保存', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function search() {
  const kw = keyword.value.trim()
  if (!kw) return
  searching.value = true
  try {
    const res = await problemApi.list({ keyword: kw, pageSize: 20 })
    results.value = res.list
  } catch (e: any) {
    ui.toast(e?.message || '搜索失败', 'error')
  } finally {
    searching.value = false
  }
}

function add(p: Problem) {
  if (problems.value.some((x) => x.problemId === p.id)) return ui.toast('这道题已经在里面了', 'info')
  problems.value.push({
    id: -Date.now(),
    problemId: p.id,
    displayId: p.displayId,
    title: p.title,
    difficulty: p.difficulty,
    ordinal: problems.value.length + 1,
    status: 'none'
  })
  results.value = results.value.filter((x) => x.id !== p.id)
}

function move(index: number, delta: number) {
  const j = index + delta
  if (j < 0 || j >= problems.value.length) return
  const arr = [...problems.value]
  const [it] = arr.splice(index, 1)
  arr.splice(j, 0, it)
  problems.value = arr
}

function drop(index: number) {
  problems.value.splice(index, 1)
}

async function saveProblems() {
  savingProblems.value = true
  try {
    const res = await adminChapterApi.saveProblems(id.value, problems.value.map((p) => p.problemId))
    ui.toast(`已保存 ${res.count} 道练习`, 'success')
    const detail = await adminChapterApi.detail(id.value)
    problems.value = detail.problems
  } catch (e: any) {
    ui.toast(e?.message || '保存失败', 'error')
  } finally {
    savingProblems.value = false
  }
}

async function removeChapter() {
  if (!window.confirm(`删除《${form.value.title}》？`)) return
  try {
    await adminChapterApi.remove(id.value)
    ui.toast('已删除', 'success')
    router.replace('/admin/chapters')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <router-link to="/admin/chapters" class="text-[12px] text-slate-400 hover:text-brand-700">训练管理</router-link>
        <span class="text-slate-300">/</span>
        <h2 class="text-base font-medium text-slate-900">{{ form.title || '章节' }}</h2>
      </div>
      <div class="flex items-center gap-2">
        <router-link v-if="!loading" :to="`/train/${id}`" class="btn btn-ghost btn-sm">前台预览</router-link>
        <button class="btn btn-ghost btn-sm text-rose-600" @click="removeChapter">删除</button>
        <button class="btn btn-primary btn-sm" :disabled="saving || loading" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </div>
    </div>

    <div v-if="loading" class="card p-8 text-center text-[13px] text-slate-400">加载中…</div>

    <template v-else>
      <div class="card card-pad space-y-3">
        <div class="grid sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_140px] gap-3">
          <label class="block">
            <span class="text-[11.5px] text-slate-500">章节标题</span>
            <input v-model="form.title" class="input mt-1" placeholder="如：二分查找与二分答案" />
          </label>
          <label class="block">
            <span class="text-[11.5px] text-slate-500">分组</span>
            <input v-model="form.group" class="input mt-1" list="chapter-groups" placeholder="如：基础算法" />
            <datalist id="chapter-groups">
              <option v-for="g in groups" :key="g" :value="g"></option>
            </datalist>
          </label>
          <label class="block">
            <span class="text-[11.5px] text-slate-500">解锁线</span>
            <div class="flex items-center gap-1 mt-1">
              <input v-model.number="form.passPercent" type="number" min="0" max="100" class="input" />
              <span class="text-[12px] text-slate-400">%</span>
            </div>
          </label>
        </div>

        <label class="block">
          <span class="text-[11.5px] text-slate-500">摘要</span>
          <input v-model="form.summary" class="input mt-1" placeholder="一句话说明这章讲什么" />
        </label>

        <label class="flex items-center gap-2 text-[12.5px] text-slate-700">
          <input v-model="form.enabled" type="checkbox" class="w-3.5 h-3.5 accent-[#0f8a58]" />
          在训练路线里显示（关掉等于暂存，谁也不会看到，也不占解锁链）
        </label>
      </div>

      <div class="card card-pad">
        <MdField v-model="form.content" label="讲解内容" :rows="24" placeholder="支持 Markdown、$LaTeX$、代码块" />
      </div>

      <div class="card overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">本章练习</span>
          <div class="flex items-center gap-2">
            <span class="text-[11px] text-slate-400 tabular-nums">{{ problems.length }} 道</span>
            <button class="btn btn-primary btn-sm" :disabled="savingProblems" @click="saveProblems">
              {{ savingProblems ? '保存中…' : '保存题目' }}
            </button>
          </div>
        </div>

        <div class="px-3 py-2.5 border-b border-ink-100 flex items-center gap-2">
          <input
            v-model="keyword"
            class="input h-8 flex-1 max-w-[320px]"
            placeholder="按题号或标题搜题库，回车查询"
            @keyup.enter="search"
          />
          <button class="btn btn-ghost btn-sm" :disabled="searching" @click="search">{{ searching ? '搜索中…' : '搜索' }}</button>
        </div>

        <div v-if="results.length" class="px-3 py-2 border-b border-ink-100 bg-slate-50/60">
          <p class="text-[11px] text-slate-400 mb-1.5">搜索结果，点 + 加进本章</p>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="p in results"
              :key="p.id"
              class="flex items-center gap-1.5 rounded-sm border border-slate-200 bg-white px-2 py-1 text-[11.5px] text-slate-700 hover:border-brand-300"
              @click="add(p)"
            >
              <span class="text-brand-700">{{ p.displayId }}</span>
              <span class="max-w-[220px] truncate">{{ p.title }}</span>
              <span class="text-slate-300">+</span>
            </button>
          </div>
        </div>

        <ul v-if="problems.length" class="divide-y divide-ink-100">
          <li v-for="(p, i) in problems" :key="p.problemId" class="flex items-center gap-2 px-3 py-2">
            <span class="w-6 text-[11.5px] text-slate-300 tabular-nums">{{ i + 1 }}</span>
            <router-link :to="`/problems/${p.displayId}`" class="text-[12.5px] text-slate-800 hover:text-brand-700 truncate">
              <span class="text-brand-700 mr-1">{{ p.displayId }}</span>{{ p.title }}
            </router-link>
            <DifficultyBadge :value="p.difficulty" />
            <div class="ml-auto flex items-center gap-1.5">
              <button class="text-slate-300 hover:text-brand-700 disabled:opacity-30" :disabled="i === 0" @click="move(i, -1)">↑</button>
              <button
                class="text-slate-300 hover:text-brand-700 disabled:opacity-30"
                :disabled="i === problems.length - 1"
                @click="move(i, 1)"
              >↓</button>
              <button class="text-[11.5px] text-rose-600 hover:underline" @click="drop(i)">移除</button>
            </div>
          </li>
        </ul>
        <p v-else class="px-3 py-8 text-center text-[12px] text-slate-400">本章还没有练习</p>
      </div>
    </template>
  </div>
</template>
