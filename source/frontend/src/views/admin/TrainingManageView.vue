<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminTrainingApi } from '@/api/training'
import { useUiStore } from '@/stores/ui'
import type { TrainingList } from '@/types'

const ui = useUiStore()
const lists = ref<TrainingList[]>([])
const loading = ref(true)
const showNew = ref(false)
const form = ref({ slug: '', title: '', intro: '', accent: '#0f8a58', sort: 0, isPublic: true })
const saving = ref(false)

async function load() {
  loading.value = true
  try {
    lists.value = await adminTrainingApi.list()
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.value.slug.trim() || !form.value.title.trim()) return ui.toast('标识和标题都要填', 'error')
  saving.value = true
  try {
    await adminTrainingApi.create({ ...form.value, slug: form.value.slug.trim(), title: form.value.title.trim() })
    ui.toast('题单已建好，接着加题目', 'success')
    showNew.value = false
    form.value = { slug: '', title: '', intro: '', accent: '#0f8a58', sort: lists.value.length + 1, isPublic: true }
    load()
  } catch (e: any) {
    ui.toast(e?.message || '创建失败', 'error')
  } finally {
    saving.value = false
  }
}

async function togglePublic(t: TrainingList) {
  await adminTrainingApi.update(t.id, { slug: t.slug, title: t.title, intro: t.intro, sort: t.sort, isPublic: !t.isPublic })
  t.isPublic = !t.isPublic
  ui.toast(t.isPublic ? '已公开' : '已隐藏', 'success')
}

async function remove(t: TrainingList) {
  if (!window.confirm(`删除题单「${t.title}」？题目本身不会被删。`)) return
  await adminTrainingApi.remove(t.id)
  ui.toast('已删除', 'success')
  load()
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-start justify-between gap-2">
      <div>
        <h2 class="text-base font-medium text-slate-900">题单管理</h2>
        <p class="text-xs text-slate-400 mt-1">题单决定「训练题单」里有哪些套题、题目顺序和每题的提示</p>
      </div>
      <button class="btn btn-primary btn-sm" @click="showNew = !showNew">{{ showNew ? '收起' : '新建题单' }}</button>
    </div>

    <div v-if="showNew" class="card card-pad space-y-2">
      <div class="grid sm:grid-cols-2 gap-2">
        <label class="block">
          <span class="text-[11px] text-slate-400">标题</span>
          <input v-model="form.title" class="input mt-1" placeholder="如：二分与双指针" />
        </label>
        <label class="block">
          <span class="text-[11px] text-slate-400">标识（网址里用，只能小写字母数字 - _）</span>
          <input v-model="form.slug" class="input mt-1 font-mono" placeholder="binary-search" />
        </label>
      </div>
      <label class="block">
        <span class="text-[11px] text-slate-400">简介</span>
        <input v-model="form.intro" class="input mt-1" placeholder="一句话说明这个题单练什么" />
      </label>
      <div class="flex flex-wrap items-center gap-3">
        <label class="flex items-center gap-1.5 text-[12px] text-slate-600">
          颜色
          <input v-model="form.accent" type="color" class="w-8 h-7 rounded border border-ink-200 bg-white" />
        </label>
        <label class="flex items-center gap-1.5 text-[12px] text-slate-600">
          排序
          <input v-model.number="form.sort" type="number" class="input h-8 w-16 text-sm" />
        </label>
        <label class="flex items-center gap-1.5 text-[12px] text-slate-600">
          <input v-model="form.isPublic" type="checkbox" class="accent-brand-600" /> 公开可见
        </label>
        <button class="btn btn-primary btn-sm ml-auto" :disabled="saving" @click="create">创建</button>
      </div>
    </div>

    <div class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="w-20">排序</th>
            <th>题单</th>
            <th class="w-32">标识</th>
            <th class="w-20 text-center">题数</th>
            <th class="w-24 text-center">状态</th>
            <th class="w-[210px] text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in lists" :key="t.id">
            <td class="font-mono text-xs text-slate-400">{{ t.sort }}</td>
            <td>
              <div class="flex items-center gap-2">
                <span class="w-1.5 h-3.5 rounded-sm shrink-0" :style="{ backgroundColor: t.accent }"></span>
                <span class="text-sm text-slate-800">{{ t.title }}</span>
              </div>
              <p class="mt-0.5 text-[11.5px] text-slate-400 truncate max-w-[420px]">{{ t.intro }}</p>
            </td>
            <td class="font-mono text-xs text-slate-500">{{ t.slug }}</td>
            <td class="text-center text-xs tabular-nums text-slate-600">{{ t.total }}</td>
            <td class="text-center">
              <button
                class="chip"
                :class="t.isPublic ? '!bg-brand-50 !text-brand-700' : '!bg-slate-100 !text-slate-500'"
                @click="togglePublic(t)"
              >{{ t.isPublic ? '公开' : '隐藏' }}</button>
              <span v-if="t.ownerTeamId" class="chip !text-[10px] !bg-sky-50 !text-sky-700">
                {{ t.teamName || '团队' }} 的题单
              </span>
            </td>
            <td class="text-right">
              <div class="inline-flex gap-1">
                <router-link :to="`/admin/training/${t.id}`" class="btn btn-ghost btn-sm !h-7 !px-2">编辑题目</router-link>
                <button class="btn btn-danger btn-sm !h-7 !px-2" @click="remove(t)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="loading"><td colspan="6" class="text-center text-sm text-slate-400 py-10">加载中…</td></tr>
          <tr v-else-if="!lists.length"><td colspan="6" class="text-center text-sm text-slate-400 py-10">还没有题单</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
