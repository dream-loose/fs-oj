<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LEARNING_CATEGORIES, LEARNING_LEVELS, adminLearningApi } from '@/api/learning'
import type { LearningItem } from '@/api/learning'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import AppIcon from '@/components/layout/AppIcon.vue'
import MdField from '@/components/admin/MdField.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppModal from '@/components/common/AppModal.vue'

const ui = useUiStore()
const list = ref<LearningItem[]>([])
const loading = ref(true)
const keyword = ref('')

const dialog = ref(false)
const editing = ref<LearningItem | null>(null)
const saving = ref(false)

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
  <div class="space-y-4">
    <PageHeader title="学习中心">
      <template #title-extra>
        <span class="chip chip-outline num">{{ list.length }} 份资料</span>
      </template>
      <template #actions>
        <router-link to="/learning" class="btn btn-ghost btn-sm">看前台效果</router-link>
        <button class="btn btn-primary btn-sm" @click="openNew">添加资料</button>
      </template>
    </PageHeader>

    <div class="card overflow-hidden">
      <div class="panel-head">
        <span class="panel-title">全部资料</span>
        <input v-model="keyword" class="input !h-8 w-56" placeholder="搜标题 / 摘要" />
      </div>
      <DataTable
        :columns="[
          { key: 'title', label: '标题' },
          { key: 'category', label: '分类', width: '112px' },
          { key: 'level', label: '难度', width: '96px' },
          { key: 'viewCount', label: '阅读', width: '88px', align: 'right', mono: true },
          { key: 'updatedAt', label: '更新时间', width: '176px' },
          { key: 'status', label: '状态', width: '96px' },
          { key: 'actions', label: '操作', width: '176px', align: 'right' }
        ]"
        :rows="shown"
      >
        <template #cell-title="{ row }">
          <router-link :to="`/learning/${row.id}`" class="item-title hover:text-brand-700 truncate">{{ row.title }}</router-link>
          <p class="text-[12px] text-ink-400 truncate max-w-[420px]">{{ row.summary }}</p>
        </template>
        <template #cell-category="{ row }">
          <span class="text-[12px] text-ink-600">{{ catName(row.category) }}</span>
        </template>
        <template #cell-level="{ row }">
          <span class="chip border" :class="LEARNING_LEVELS[row.level]?.cls">{{ LEARNING_LEVELS[row.level]?.label }}</span>
        </template>
        <template #cell-viewCount="{ row }">
          <span class="text-[12px] text-ink-500 num">{{ row.viewCount }}</span>
        </template>
        <template #cell-updatedAt="{ row }">
          <span class="table-time">{{ fmtDate(row.updatedAt) }}</span>
        </template>
        <template #cell-status="{ row }">
          <span class="badge" :class="row.isVisible ? 'badge-blue' : 'badge-gray'">{{ row.isVisible ? '上架' : '已下架' }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <button class="action-btn" @click="openEdit(row)">编辑</button>
            <button class="action-btn" @click="toggleVisible(row)">{{ row.isVisible ? '下架' : '上架' }}</button>
            <button class="action-btn action-btn-danger" @click="remove(row)">删除</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>
          <EmptyState v-else icon="book" title="还没有资料，点右上「添加资料」开始" compact />
        </template>
      </DataTable>
    </div>

    <!-- 编辑弹窗 -->
    <AppModal
      :open="dialog"
      :title="editing ? '编辑资料' : '添加资料'"
      width="920px"
      @update:open="dialog = false"
    >
      <div class="space-y-3">
        <div>
          <label class="label">标题</label>
          <input v-model="form.title" class="input w-full" maxlength="120" placeholder="例：二分答案入门：从猜数字到最小化最大值" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="label">分类</label>
            <select v-model="form.category" class="select w-full">
              <option v-for="c in LEARNING_CATEGORIES.filter((x) => x.key)" :key="c.key" :value="c.key">{{ c.label }}</option>
            </select>
          </div>
          <div>
            <label class="label">难度</label>
            <select v-model="form.level" class="select w-full">
              <option v-for="(v, k) in LEARNING_LEVELS" :key="k" :value="k">{{ v.label }}</option>
            </select>
          </div>
        </div>
        <div>
          <label class="label">摘要（留空自动截取正文开头）</label>
          <input v-model="form.summary" class="input w-full" maxlength="200" placeholder="一两句话说明这份资料讲什么" />
        </div>
        <MdField
          v-model="form.content"
          label="正文"
          :rows="14"
          placeholder="支持 Markdown、$LaTeX$、代码块、视频"
        />
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="label">外部链接（可选，正文为空时必填）</label>
            <input v-model="form.linkUrl" class="input w-full" placeholder="https://..." />
          </div>
          <div>
            <label class="label">配套题目编号（可选，逗号分隔）</label>
            <input v-model="form.problemRefs" class="input w-full" placeholder="P10002,P10003" />
          </div>
        </div>
        <label class="flex items-center gap-2 text-[13px] text-ink-700">
          <input v-model="form.isVisible" type="checkbox" class="accent-brand-600" />
          上架（前台可见）
        </label>
      </div>
      <template #footer>
        <button class="btn btn-ghost btn-sm" @click="dialog = false">取消</button>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </template>
    </AppModal>
  </div>
</template>

