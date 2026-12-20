<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { useUiStore } from '@/stores/ui'
import type { Tag } from '@/types'

const ui = useUiStore()
const tags = ref<Tag[]>([])
const loading = ref(true)
const form = ref({ name: '', category: 'algorithm' })
const editingId = ref<number | null>(null)
const editingName = ref('')

const categories = [
  { value: 'algorithm', label: '算法' },
  { value: 'source', label: '来源' },
  { value: 'other', label: '其它' }
]

async function load() {
  loading.value = true
  try {
    tags.value = await adminApi.tags()
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.value.name.trim()) return ui.toast('请输入标签名', 'error')
  await adminApi.createTag({ name: form.value.name.trim(), category: form.value.category })
  form.value.name = ''
  ui.toast('标签已添加', 'success')
  load()
}

function startEdit(t: Tag) {
  editingId.value = t.id
  editingName.value = t.name
}

async function saveEdit(t: Tag) {
  if (!editingName.value.trim()) return
  await adminApi.updateTag(t.id, { name: editingName.value.trim(), category: t.category })
  editingId.value = null
  ui.toast('已保存', 'success')
  load()
}

async function remove(t: Tag) {
  await adminApi.deleteTag(t.id)
  ui.toast('已删除', 'success')
  load()
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div>
      <h2 class="text-base font-medium text-slate-900">标签管理</h2>
      <p class="text-xs text-slate-400 mt-1">删除标签前请确认没有题目引用，题目侧会同步移除</p>
    </div>

    <div class="card card-pad flex flex-wrap items-center gap-2">
      <input v-model="form.name" class="input w-48" placeholder="新标签名" @keyup.enter="create" />
      <select v-model="form.category" class="select">
        <option v-for="c in categories" :key="c.value" :value="c.value">{{ c.label }}</option>
      </select>
      <button class="btn btn-primary btn-sm ml-auto" @click="create">添加标签</button>
    </div>

    <div class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="w-20">ID</th>
            <th>名称</th>
            <th class="w-32">分类</th>
            <th class="w-24 text-center">引用</th>
            <th class="w-40 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in tags" :key="t.id">
            <td class="font-mono text-xs text-slate-400">{{ t.id }}</td>
            <td>
              <input v-if="editingId === t.id" v-model="editingName" class="input h-8 w-48 text-sm" @keyup.enter="saveEdit(t)" />
              <span v-else class="text-sm text-slate-700">{{ t.name }}</span>
            </td>
            <td class="text-xs text-slate-500">{{ categories.find((c) => c.value === t.category)?.label }}</td>
            <td class="text-center text-xs font-mono text-slate-400">—</td>
            <td class="text-right">
              <div class="inline-flex gap-1">
                <button v-if="editingId !== t.id" class="btn btn-ghost btn-sm !h-7 !px-2" @click="startEdit(t)">重命名</button>
                <button v-else class="btn btn-primary btn-sm !h-7 !px-2" @click="saveEdit(t)">保存</button>
                <button class="btn btn-danger btn-sm !h-7 !px-2" @click="remove(t)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="loading"><td colspan="5" class="text-center text-sm text-slate-400 py-10">加载中…</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
