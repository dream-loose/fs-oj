<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { adminChapterApi, type AdminChapter } from '@/api/chapter'
import { useUiStore } from '@/stores/ui'

const ui = useUiStore()
const router = useRouter()
const rows = ref<AdminChapter[]>([])
const loading = ref(true)
const busy = ref(false)

async function load() {
  loading.value = true
  try {
    rows.value = await adminChapterApi.list()
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

const enabledCount = computed(() => rows.value.filter((r) => r.enabled).length)

async function create() {
  busy.value = true
  try {
    const res = await adminChapterApi.create({ title: '新章节', group: '', summary: '', content: '', passPercent: 60, enabled: true })
    ui.toast('章节已建好，接着写内容', 'success')
    router.push(`/admin/chapters/${res.id}`)
  } catch (e: any) {
    ui.toast(e?.message || '新建失败', 'error')
  } finally {
    busy.value = false
  }
}

async function toggle(r: AdminChapter) {
  try {
    await adminChapterApi.update(r.id, {
      group: r.group,
      title: r.title,
      summary: r.summary,
      passPercent: r.passPercent,
      enabled: !r.enabled
    })
    r.enabled = !r.enabled
    ui.toast(r.enabled ? '已启用' : '已隐藏', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

async function move(index: number, delta: number) {
  const j = index + delta
  if (j < 0 || j >= rows.value.length) return
  const arr = [...rows.value]
  const [it] = arr.splice(index, 1)
  arr.splice(j, 0, it)
  rows.value = arr
  try {
    await adminChapterApi.reorder(arr.map((x) => x.id))
  } catch (e: any) {
    ui.toast(e?.message || '排序失败', 'error')
    load()
  }
}

async function remove(r: AdminChapter) {
  if (!window.confirm(`删除《${r.title}》？章节里的练习关联会一起清掉，题目本身不动。`)) return
  try {
    await adminChapterApi.remove(r.id)
    ui.toast('已删除', 'success')
    load()
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-start justify-between gap-2">
      <div class="flex items-end gap-3">
        <h2 class="text-base font-medium text-slate-900">训练管理</h2>
        <span class="text-[11.5px] text-slate-400 tabular-nums">{{ rows.length }} 章 · 启用 {{ enabledCount }}</span>
      </div>
      <button class="btn btn-primary btn-sm" :disabled="busy" @click="create">新建章节</button>
    </div>

    <div v-if="loading" class="card p-8 text-center text-[13px] text-slate-400">加载中…</div>

    <div v-else class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="w-16 text-center">顺序</th>
            <th class="w-32">分组</th>
            <th>章节</th>
            <th class="w-16 text-center">题数</th>
            <th class="w-20 text-center">解锁线</th>
            <th class="w-20 text-center">状态</th>
            <th class="w-32 text-center">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!rows.length">
            <td colspan="7" class="py-10 text-center text-sm text-slate-400">还没有章节</td>
          </tr>
          <tr v-for="(r, i) in rows" :key="r.id">
            <td class="text-center">
              <div class="inline-flex items-center gap-0.5">
                <span class="text-[11.5px] text-slate-400 tabular-nums w-5">{{ i + 1 }}</span>
                <button class="text-slate-300 hover:text-brand-700 disabled:opacity-30" :disabled="i === 0" title="上移" @click="move(i, -1)">↑</button>
                <button
                  class="text-slate-300 hover:text-brand-700 disabled:opacity-30"
                  :disabled="i === rows.length - 1"
                  title="下移"
                  @click="move(i, 1)"
                >↓</button>
              </div>
            </td>
            <td class="text-[12px] text-slate-500">{{ r.group || '—' }}</td>
            <td>
              <router-link :to="`/admin/chapters/${r.id}`" class="text-[13px] text-slate-800 hover:text-brand-700">
                {{ r.title }}
              </router-link>
              <p v-if="r.summary" class="mt-0.5 text-[11px] text-slate-400 truncate max-w-[520px]">{{ r.summary }}</p>
            </td>
            <td class="text-center text-[12px] text-slate-500 tabular-nums">{{ r.total }}</td>
            <td class="text-center text-[12px] text-slate-500 tabular-nums">{{ r.passPercent }}%</td>
            <td class="text-center">
              <button
                class="text-[11.5px] px-1.5 py-0.5 rounded-sm"
                :class="r.enabled ? 'bg-brand-50 text-brand-700' : 'bg-slate-100 text-slate-500'"
                @click="toggle(r)"
              >{{ r.enabled ? '已启用' : '已隐藏' }}</button>
            </td>
            <td class="text-center">
              <router-link :to="`/admin/chapters/${r.id}`" class="text-[12px] text-brand-700 hover:underline mr-2">编辑</router-link>
              <button class="text-[12px] text-rose-600 hover:underline" @click="remove(r)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
