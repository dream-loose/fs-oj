<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { announcementApi } from '@/api/announcement'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import type { Announcement } from '@/types'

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
  <div>
    <div class="flex items-center justify-between mb-3">
      <div>
        <h2 class="text-base font-medium text-ink-900">站内公告</h2>
        <p class="text-xs text-ink-400 mt-1">这里的内容会显示在首页右栏，按「置顶 + 时间」倒序排列</p>
      </div>
      <button class="btn btn-primary btn-sm" @click="openEditor()">+ 新建公告</button>
    </div>

    <div class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th>标题</th>
            <th class="w-20">级别</th>
            <th class="w-20">置顶</th>
            <th class="w-20">状态</th>
            <th class="w-40">更新时间</th>
            <th class="w-44 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in list" :key="a.id">
            <td>
              <p class="text-sm text-ink-900">{{ a.title }}</p>
              <p class="text-[12px] text-ink-400 line-clamp-1">{{ a.content }}</p>
            </td>
            <td>
              <span class="chip" :class="levelMeta[a.level]?.cls">{{ levelMeta[a.level]?.label || a.level }}</span>
            </td>
            <td class="text-[12px]" :class="a.isPinned ? 'text-amber-600' : 'text-ink-400'">{{ a.isPinned ? '置顶' : '—' }}</td>
            <td class="text-[12px]" :class="a.isVisible ? 'text-brand-700' : 'text-ink-400'">{{ a.isVisible ? '公开' : '隐藏' }}</td>
            <td class="text-[12px] text-ink-400">{{ fmtDate(a.updatedAt || a.createdAt) }}</td>
            <td class="text-right whitespace-nowrap">
              <button class="btn btn-ghost btn-sm" @click="openEditor(a.id)">编辑</button>
              <button class="btn btn-ghost btn-sm" @click="toggleVisible(a)">{{ a.isVisible ? '隐藏' : '公开' }}</button>
              <button class="btn btn-ghost btn-sm !text-rose-600" @click="remove(a)">删除</button>
            </td>
          </tr>
          <tr v-if="!loading && !list.length">
            <td colspan="6" class="text-center text-sm text-ink-400 py-10">还没有公告，点右上角新建一条</td>
          </tr>
          <tr v-if="loading">
            <td colspan="6" class="text-center text-sm text-ink-400 py-10">加载中…</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
