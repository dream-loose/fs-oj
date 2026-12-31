<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { useUiStore } from '@/stores/ui'
import PageHeader from '@/components/common/PageHeader.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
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
    <PageHeader title="标签管理">
      <template #actions>
        <input v-model="form.name" class="input !h-8 w-48" placeholder="新标签名" @keyup.enter="create" />
        <select v-model="form.category" class="select !h-8">
          <option v-for="c in categories" :key="c.value" :value="c.value">{{ c.label }}</option>
        </select>
        <button class="btn btn-primary btn-sm" @click="create">添加标签</button>
      </template>
    </PageHeader>

    <div class="card overflow-hidden">
      <DataTable
        :columns="[
          { key: 'id', label: 'ID', width: '88px', mono: true },
          { key: 'name', label: '名称' },
          { key: 'category', label: '分类', width: '120px' },
          { key: 'refs', label: '引用', width: '88px', align: 'center' },
          { key: 'actions', label: '操作', width: '184px', align: 'right' }
        ]"
        :rows="tags"
      >
        <template #cell-id="{ row }">
          <span class="font-mono text-[12px] text-ink-400">{{ row.id }}</span>
        </template>
        <template #cell-name="{ row }">
          <input v-if="editingId === row.id" v-model="editingName" class="input !h-8 w-48" @keyup.enter="saveEdit(row)" />
          <span v-else class="item-title">{{ row.name }}</span>
        </template>
        <template #cell-category="{ row }">
          <span class="text-[12px] text-ink-500">{{ categories.find((c) => c.value === row.category)?.label }}</span>
        </template>
        <template #cell-refs>
          <span class="text-[12px] text-ink-400">—</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <button v-if="editingId !== row.id" class="action-btn" @click="startEdit(row)">重命名</button>
            <button v-else class="action-btn" @click="saveEdit(row)">保存</button>
            <button class="action-btn action-btn-danger" @click="remove(row)">删除</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>
          <EmptyState v-else icon="hash" title="还没有标签" compact />
        </template>
      </DataTable>
    </div>
  </div>
</template>

