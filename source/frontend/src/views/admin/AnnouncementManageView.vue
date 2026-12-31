<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { announcementApi } from '@/api/announcement'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import type { Announcement } from '@/types'
import PageHeader from '@/components/common/PageHeader.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const ui = useUiStore()

const list = ref<Announcement[]>([])
const loading = ref(true)

const levelMeta: Record<string, { label: string; cls: string }> = {
  info: { label: '普通', cls: 'bg-brand-50 text-brand-700' },
  tip: { label: '提示', cls: 'bg-sky-50 text-sky-600' },
  warn: { label: '注意', cls: 'bg-amber-50 text-amber-600' }
}

async function load() {
  loading.value = true
  try {
    list.value = await announcementApi.adminList()
  } catch (e: any) {
    ui.toast(e?.message || '读取公告失败', 'error')
  } finally {
    loading.value = false
  }
}

/** 编辑另开一个标签页，长公告能整屏写；保存后切回来列表会自动刷新 */
function openEditor(id?: number) {
  const url = id ? `/admin/announcements/${id}/edit` : '/admin/announcements/new'
  window.open(url, '_blank', 'noopener')
}

function onFocus() {
  load()
}

async function toggleVisible(a: Announcement) {
  try {
    await announcementApi.update(a.id, { ...a, isVisible: !a.isVisible })
    a.isVisible = !a.isVisible
    ui.toast(a.isVisible ? '已设为公开' : '已隐藏', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

async function remove(a: Announcement) {
  if (!window.confirm(`确定删除公告「${a.title}」？`)) return
  try {
    await announcementApi.remove(a.id)
    list.value = list.value.filter((x) => x.id !== a.id)
    ui.toast('已删除', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

onMounted(() => {
  load()
  window.addEventListener('focus', onFocus)
})
onUnmounted(() => window.removeEventListener('focus', onFocus))
</script>

<template>
  <div class="space-y-4">
    <PageHeader title="站内公告">
      <template #title-extra>
        <span class="chip chip-outline num">{{ list.length }} 条</span>
      </template>
      <template #actions>
        <button class="btn btn-primary btn-sm" @click="openEditor()">+ 新建公告</button>
      </template>
    </PageHeader>

    <div class="card overflow-hidden">
      <DataTable
        :columns="[
          { key: 'title', label: '标题' },
          { key: 'level', label: '级别', width: '96px' },
          { key: 'isPinned', label: '置顶', width: '88px' },
          { key: 'isVisible', label: '状态', width: '88px' },
          { key: 'updatedAt', label: '更新时间', width: '176px' },
          { key: 'actions', label: '操作', width: '216px', align: 'right' }
        ]"
        :rows="list"
      >
        <template #cell-title="{ row }">
          <p class="item-title truncate max-w-[520px]">{{ row.title }}</p>
          <p class="text-[12px] text-ink-400 line-clamp-1">{{ row.content }}</p>
        </template>
        <template #cell-level="{ row }">
          <span class="chip" :class="levelMeta[row.level]?.cls">{{ levelMeta[row.level]?.label || row.level }}</span>
        </template>
        <template #cell-isPinned="{ row }">
          <span v-if="row.isPinned" class="chip chip-accent">置顶</span>
          <span v-else class="text-[12px] text-ink-400">—</span>
        </template>
        <template #cell-isVisible="{ row }">
          <span class="badge" :class="row.isVisible ? 'badge-green' : 'badge-gray'">{{ row.isVisible ? '公开' : '隐藏' }}</span>
        </template>
        <template #cell-updatedAt="{ row }">
          <span class="table-time">{{ fmtDate(row.updatedAt || row.createdAt) }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <button class="action-btn" @click="openEditor(row.id)">编辑</button>
            <button class="action-btn" @click="toggleVisible(row)">{{ row.isVisible ? '隐藏' : '公开' }}</button>
            <button class="action-btn action-btn-danger" @click="remove(row)">删除</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>
          <EmptyState v-else icon="bell" title="还没有公告，点右上角新建一条" compact />
        </template>
      </DataTable>
    </div>
  </div>
</template>

