<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LEARNING_CATEGORIES, LEARNING_LEVELS, adminLearningApi } from '@/api/learning'
import type { LearningItem } from '@/api/learning'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import AppIcon from '@/components/layout/AppIcon.vue'
import MdToolbar from '@/components/common/MdToolbar.vue'

const ui = useUiStore()
const list = ref<LearningItem[]>([])
const loading = ref(true)
const keyword = ref('')

const dialog = ref(false)
const editing = ref<LearningItem | null>(null)
const saving = ref(false)

const contentEl = ref<HTMLTextAreaElement | null>(null)
const form = ref({
  title: '',
  category: 'basic',
  level: 'easy',
  summary: '',
  content: '',
  linkUrl: '',
  problemRefs: '',
  isVisible: true
})

const shown = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  if (!k) return list.value
  return list.value.filter((x) => (x.title + x.summary).toLowerCase().includes(k))
})

async function load() {
  loading.value = true
  try {
    list.value = await adminLearningApi.list()
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

function openNew() {
  editing.value = null
  form.value = { title: '', category: 'basic', level: 'easy', summary: '', content: '', linkUrl: '', problemRefs: '', isVisible: true }
  dialog.value = true
}

function openEdit(x: LearningItem) {
  editing.value = x
  form.value = {
    title: x.title,
    category: x.category,
    level: x.level,
    summary: x.summary,
    content: x.content,
    linkUrl: x.linkUrl,
    problemRefs: x.problemRefs,
    isVisible: x.isVisible
  }
  dialog.value = true
}

async function save() {
  if (saving.value) return
  if (form.value.title.trim().length < 2) return ui.toast('标题至少 2 个字', 'error')
  if (!form.value.content.trim() && !form.value.linkUrl.trim()) return ui.toast('正文和外部链接至少填一个', 'error')
  saving.value = true
  try {
    if (editing.value) {
      await adminLearningApi.update(editing.value.id, { ...form.value })
      ui.toast('已保存', 'success')
    } else {
      await adminLearningApi.create({ ...form.value })
      ui.toast('已添加到学习中心', 'success')
    }
    dialog.value = false
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function toggleVisible(x: LearningItem) {
  try {
    await adminLearningApi.update(x.id, { ...x, isVisible: !x.isVisible })
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

async function remove(x: LearningItem) {
  if (!window.confirm(`删除《${x.title}》？删了前台就看不到了。`)) return
  try {
    await adminLearningApi.remove(x.id)
    ui.toast('已删除', 'success')
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

const catName = (k: string) => LEARNING_CATEGORIES.find((c) => c.key === k)?.label || '其他'
</script>

<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">学习中心</h1>
        <p class="text-xs text-ink-500 mt-0.5">
          这里添加的资料会出现在前台「学习中心」，按分类展示；下架的不会对用户可见。
        </p>
      </div>
      <div class="flex items-center gap-2">
        <router-link to="/learning" class="btn btn-ghost">看前台效果</router-link>
        <button class="btn btn-primary" @click="openNew">添加资料</button>
      </div>
    </div>

    <div class="card">
      <div class="panel-head">
        <span class="panel-title">全部资料（{{ list.length }}）</span>
        <input v-model="keyword" class="input !h-8 w-56 text-xs" placeholder="搜标题 / 摘要" />
      </div>
      <div v-if="loading" class="p-8 text-center text-sm text-ink-400">加载中…</div>
      <div v-else-if="!shown.length" class="p-10 text-center text-sm text-ink-400">
        还没有资料，点右上「添加资料」开始
      </div>
      <table v-else class="w-full text-[13px]">
        <thead>
          <tr class="text-left text-[11.5px] text-ink-400 border-b border-ink-100">
            <th class="px-3 py-2 font-normal">标题</th>
            <th class="px-3 py-2 font-normal w-[92px]">分类</th>
            <th class="px-3 py-2 font-normal w-[70px]">难度</th>
            <th class="px-3 py-2 font-normal w-[76px]">阅读</th>
            <th class="px-3 py-2 font-normal w-[132px]">更新时间</th>
            <th class="px-3 py-2 font-normal w-[70px]">状态</th>
            <th class="px-3 py-2 font-normal w-[150px] text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="x in shown" :key="x.id" class="border-b border-ink-50 last:border-0 hover:bg-ink-50/40">
            <td class="px-3 py-2">
              <router-link :to="`/learning/${x.id}`" class="text-ink-800 hover:text-brand-700">{{ x.title }}</router-link>
              <p class="text-[11px] text-ink-400 truncate max-w-[420px]">{{ x.summary }}</p>
            </td>
            <td class="px-3 py-2 text-ink-600">{{ catName(x.category) }}</td>
            <td class="px-3 py-2">
              <span class="text-[11px] px-1.5 py-0.5 rounded border" :class="LEARNING_LEVELS[x.level]?.cls">{{ LEARNING_LEVELS[x.level]?.label }}</span>
            </td>
            <td class="px-3 py-2 text-ink-500 tabular-nums">{{ x.viewCount }}</td>
            <td class="px-3 py-2 text-[11.5px] text-ink-400">{{ fmtDate(x.updatedAt) }}</td>
            <td class="px-3 py-2">
              <span class="text-[11px] px-1.5 py-0.5 rounded border" :class="x.isVisible ? 'bg-brand-50 text-brand-700 border-brand-200' : 'bg-ink-50 text-ink-400 border-ink-200'">
                {{ x.isVisible ? '上架' : '已下架' }}
              </span>
            </td>
            <td class="px-3 py-2 text-right whitespace-nowrap">
              <button class="text-[12px] text-brand-700 hover:underline mr-2" @click="openEdit(x)">编辑</button>
              <button class="text-[12px] text-ink-500 hover:underline mr-2" @click="toggleVisible(x)">{{ x.isVisible ? '下架' : '上架' }}</button>
              <button class="text-[12px] text-rose-600 hover:underline" @click="remove(x)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 编辑弹窗 -->
    <div v-if="dialog" class="fixed inset-0 z-50 bg-black/30 flex items-start justify-center px-4 py-8 overflow-y-auto" @click.self="dialog = false">
      <div class="card w-full max-w-2xl">
        <div class="panel-head">
          <span class="panel-title">{{ editing ? '编辑资料' : '添加资料' }}</span>
          <button class="text-ink-400 hover:text-ink-700" @click="dialog = false">✕</button>
        </div>
        <div class="p-4 space-y-3">
          <div>
            <div class="text-xs text-ink-500 mb-1">标题</div>
            <input v-model="form.title" class="input w-full" maxlength="120" placeholder="例：二分答案入门：从猜数字到最小化最大值" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <div class="text-xs text-ink-500 mb-1">分类</div>
              <select v-model="form.category" class="input w-full">
                <option v-for="c in LEARNING_CATEGORIES.filter((x) => x.key)" :key="c.key" :value="c.key">{{ c.label }}</option>
              </select>
            </div>
            <div>
              <div class="text-xs text-ink-500 mb-1">难度</div>
              <select v-model="form.level" class="input w-full">
                <option v-for="(v, k) in LEARNING_LEVELS" :key="k" :value="k">{{ v.label }}</option>
              </select>
            </div>
          </div>
          <div>
            <div class="text-xs text-ink-500 mb-1">摘要（留空自动截取正文开头）</div>
            <input v-model="form.summary" class="input w-full" maxlength="200" placeholder="一两句话说明这份资料讲什么" />
          </div>
          <div>
            <div class="flex items-center justify-between mb-1">
              <div class="text-xs text-ink-500">正文（支持 Markdown、代码块、视频）</div>
              <MdToolbar v-model="form.content" :textarea="contentEl" />
            </div>
            <textarea ref="contentEl" v-model="form.content" class="input w-full h-64 py-2 leading-6 font-mono text-[12.5px] resize-y" placeholder="## 小标题&#10;&#10;正文……&#10;&#10;```cpp&#10;int main(){}&#10;```"></textarea>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <div class="text-xs text-ink-500 mb-1">外部链接（可选，正文为空时必填）</div>
              <input v-model="form.linkUrl" class="input w-full" placeholder="https://..." />
            </div>
            <div>
              <div class="text-xs text-ink-500 mb-1">配套题目编号（可选，逗号分隔）</div>
              <input v-model="form.problemRefs" class="input w-full" placeholder="P1002,P1003" />
            </div>
          </div>
          <label class="flex items-center gap-2 text-[13px] text-ink-700">
            <input v-model="form.isVisible" type="checkbox" class="accent-brand-600" />
            上架（前台可见）
          </label>
          <div class="flex justify-end gap-2 pt-1">
            <button class="btn btn-ghost" @click="dialog = false">取消</button>
            <button class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
