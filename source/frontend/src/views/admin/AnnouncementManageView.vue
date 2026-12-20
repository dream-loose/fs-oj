<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { announcementApi } from '@/api/announcement'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import type { Announcement } from '@/types'
import MdToolbar from '@/components/common/MdToolbar.vue'

const ui = useUiStore()

const list = ref<Announcement[]>([])
const loading = ref(true)
const saving = ref(false)
const editing = ref<Announcement | null>(null)
const showForm = ref(false)

const contentEl = ref<HTMLTextAreaElement | null>(null)
const form = reactive({
  title: '',
  content: '',
  level: 'info' as 'info' | 'tip' | 'warn',
  isPinned: false,
  isVisible: true
})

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

function openCreate() {
  editing.value = null
  Object.assign(form, { title: '', content: '', level: 'info', isPinned: false, isVisible: true })
  showForm.value = true
}

function openEdit(a: Announcement) {
  editing.value = a
  Object.assign(form, {
    title: a.title,
    content: a.content,
    level: a.level,
    isPinned: a.isPinned,
    isVisible: a.isVisible
  })
  showForm.value = true
}

async function save() {
  if (!form.title.trim()) {
    ui.toast('标题不能为空', 'error')
    return
  }
  saving.value = true
  try {
    const payload = { ...form }
    if (editing.value) {
      await announcementApi.update(editing.value.id, payload)
      ui.toast('公告已更新', 'success')
    } else {
      await announcementApi.create(payload)
      ui.toast('公告已发布', 'success')
    }
    showForm.value = false
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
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

onMounted(load)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-3">
      <div>
        <h2 class="text-base font-medium text-ink-900">站内公告</h2>
        <p class="text-xs text-ink-400 mt-1">这里的内容会显示在首页右栏，按「置顶 + 时间」倒序排列</p>
      </div>
      <button class="btn btn-primary btn-sm" @click="openCreate">+ 新建公告</button>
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
              <button class="btn btn-ghost btn-sm" @click="openEdit(a)">编辑</button>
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

    <!-- 编辑 / 新建 -->
    <div v-if="showForm" class="fixed inset-0 z-40 bg-black/30 flex items-start justify-center pt-20 px-4" @click.self="showForm = false">
      <div class="bg-white rounded border border-ink-200 w-full max-w-[560px] overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">{{ editing ? '编辑公告' : '新建公告' }}</span>
          <button class="text-ink-400 hover:text-ink-700 text-sm" @click="showForm = false">关闭</button>
        </div>
        <div class="p-4 space-y-3">
          <div>
            <label class="block text-xs text-ink-500 mb-1">标题</label>
            <input v-model="form.title" class="input" maxlength="80" placeholder="例如：本站已支持真实判题" />
          </div>
          <div>
            <div class="flex items-center justify-between mb-1">
              <label class="block text-xs text-ink-500">正文（支持 Markdown、链接、视频）</label>
              <MdToolbar v-model="form.content" :textarea="contentEl" />
            </div>
            <textarea ref="contentEl" v-model="form.content" class="input h-28 resize-y" placeholder="支持换行，显示在标题下方"></textarea>
          </div>
          <div class="flex flex-wrap items-center gap-4">
            <label class="text-xs text-ink-500 flex items-center gap-2">
              级别
              <select v-model="form.level" class="input !h-8 !py-0 w-24">
                <option value="info">普通</option>
                <option value="tip">提示</option>
                <option value="warn">注意</option>
              </select>
            </label>
            <label class="text-xs text-ink-500 flex items-center gap-1.5">
              <input v-model="form.isPinned" type="checkbox" /> 置顶
            </label>
            <label class="text-xs text-ink-500 flex items-center gap-1.5">
              <input v-model="form.isVisible" type="checkbox" /> 公开可见
            </label>
          </div>
        </div>
        <div class="px-4 py-3 border-t border-ink-100 flex justify-end gap-2">
          <button class="btn btn-ghost btn-sm" @click="showForm = false">取消</button>
          <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>
