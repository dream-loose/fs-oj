<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { downloadFile } from '@/api/http'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import TagChip from '@/components/common/TagChip.vue'
import Pagination from '@/components/common/Pagination.vue'
import { percent } from '@/utils/format'
import { useUiStore } from '@/stores/ui'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import type { Problem } from '@/types'

const ui = useUiStore()
const list = ref<Problem[]>([])
const total = ref(0)
const loading = ref(true)
const keyword = ref('')
const page = ref(1)
const pageSize = 20

async function load() {
  loading.value = true
  try {
    const res = await adminApi.problems({ keyword: keyword.value || undefined, page: page.value, pageSize })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function rejudge(p: Problem) {
  const res: any = await adminApi.rejudgeProblem(p.id)
  ui.toast(`已加入重判队列：${res.queued ?? 0} 条提交`, 'success')
}

async function togglePublic(p: Problem) {
  await adminApi.updateProblem(p.id, { isPublic: !p.isPublic })
  p.isPublic = !p.isPublic
  ui.toast(p.isPublic ? '已公开' : '已设为隐藏', 'success')
}

/* ---------------- 整包导入导出 ---------------- */
const exporting = ref(false)
const importing = ref(false)
const importFile = ref<File | null>(null)
const importConflict = ref<'rename' | 'skip'>('rename')
const importResult = ref<any>(null)
const showImport = ref(false)

async function exportAll() {
  exporting.value = true
  try {
    await downloadFile('/admin/problems/export')
    ui.toast('题库已导出为 zip', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '导出失败', 'error')
  } finally {
    exporting.value = false
  }
}

async function exportOne(p: Problem) {
  try {
    await downloadFile(`/admin/problems/export?ids=${p.id}`)
    ui.toast(`已导出 ${p.displayId}`, 'success')
  } catch (e: any) {
    ui.toast(e?.message || '导出失败', 'error')
  }
}

function pickFile(ev: Event) {
  const f = (ev.target as HTMLInputElement).files?.[0] || null
  importFile.value = f
  importResult.value = null
}

async function doImport() {
  if (!importFile.value) return ui.toast('先选一个 zip', 'error')
  importing.value = true
  importResult.value = null
  try {
    const res = await adminApi.importProblems(importFile.value, importConflict.value)
    importResult.value = res
    const su = res.summary || {}
    ui.toast(`导入 ${su.imported ?? 0} 道，跳过 ${su.skipped ?? 0}，失败 ${su.failed ?? 0}`, su.failed ? 'error' : 'success')
    if (su.imported) load()
  } catch (e: any) {
    ui.toast(e?.message || '导入失败', 'error')
  } finally {
    importing.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="card">
      <div class="panel-head">
        <div class="flex items-center gap-2">
          <span class="panel-title">题目</span>
          <span class="chip tabular-nums">{{ total }} 道</span>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative">
            <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
            <input
              v-model="keyword"
              class="input !h-8 !pl-8 w-48"
              placeholder="搜索题目标题"
              @keyup.enter="(page = 1), load()"
            />
          </div>
          <button class="btn btn-ghost btn-sm" :disabled="exporting" @click="exportAll">
            {{ exporting ? '导出中…' : '导出全部' }}
          </button>
          <button class="btn btn-ghost btn-sm" @click="showImport = !showImport">导入 zip</button>
          <router-link to="/admin/problems/new" class="btn btn-primary btn-sm">
            <AppIcon name="plus" size="w-3.5 h-3.5" class="shrink-0" />
            新增题目
          </router-link>
        </div>
      </div>

      <div v-if="showImport" class="p-3 border-b border-ink-100 bg-ink-50/50 space-y-2">
        <div class="flex flex-wrap items-center gap-2">
          <input type="file" accept=".zip" class="text-[12px]" @change="pickFile" />
          <select v-model="importConflict" class="select !h-8 w-44">
            <option value="rename">题号冲突：自动改号</option>
            <option value="skip">题号冲突：跳过该题</option>
          </select>
          <button class="btn btn-primary btn-sm" :disabled="importing || !importFile" @click="doImport">
            {{ importing ? '导入中…' : '开始导入' }}
          </button>
        </div>
        <div v-if="importResult" class="text-[12px] space-y-1 border-t border-ink-200 pt-2">
          <p class="text-ink-600 tabular-nums">
            成功 {{ importResult.summary?.imported ?? 0 }} · 跳过 {{ importResult.summary?.skipped ?? 0 }} · 失败 {{ importResult.summary?.failed ?? 0 }}
          </p>
          <p v-for="x in importResult.imported" :key="'i' + x.displayId" class="text-brand-700">
            ✓ {{ x.displayId }} {{ x.title }}（{{ x.caseCount }} 个测试点{{ x.renamed ? '，题号已改' : '' }}{{ x.judgeMode === 'spj' ? '，SPJ' : '' }}）
          </p>
          <p v-for="x in importResult.skipped" :key="'s' + x.displayId" class="text-ink-500">
            – {{ x.displayId }} {{ x.title }}：{{ x.reason }}
          </p>
          <p v-for="x in importResult.failed" :key="'f' + x.displayId" class="text-rose-600">
            ✗ {{ x.displayId }} {{ x.title }}：{{ x.reason }}
          </p>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="table-base">
          <thead>
            <tr>
              <th class="!w-20">编号</th>
              <th>标题</th>
              <th class="!w-[104px]">难度</th>
              <th class="!w-[196px]">标签</th>
              <th class="!w-16 text-right">数据</th>
              <th class="!w-20 text-right">通过率</th>
              <th class="!w-20">可见性</th>
              <th class="!w-[228px] text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in list" :key="p.id">
              <td class="font-mono text-[12px] text-ink-400">{{ p.displayId }}</td>
              <td class="min-w-[200px]">
                <div class="flex items-center gap-1.5 min-w-0">
                  <router-link :to="`/problems/${p.displayId}`" class="text-[13px] text-ink-800 hover:text-brand-700 truncate" :title="p.title">
                    {{ p.title }}
                  </router-link>
                  <span v-if="p.judgeMode === 'spj'" class="badge badge-violet shrink-0">SPJ</span>
                </div>
              </td>
              <td><DifficultyBadge :value="p.difficulty" compact /></td>
              <td>
                <div class="flex flex-wrap items-center gap-1">
                  <TagChip v-for="t in (p.tags || []).slice(0, 2)" :key="t.id" :name="t.name" />
                  <span v-if="(p.tags || []).length > 2" class="text-[11px] text-ink-400 tabular-nums">+{{ (p.tags || []).length - 2 }}</span>
                  <span v-if="!(p.tags || []).length" class="text-[12px] text-ink-300">—</span>
                </div>
              </td>
              <td class="table-num text-[12px]" :class="p.caseCount ? 'text-ink-600' : 'text-rose-500'">
                {{ p.caseCount || '无' }}
              </td>
              <td class="table-num text-[12px] text-ink-500">{{ percent(p.acceptCount, p.submitCount) }}</td>
              <td>
                <span class="badge" :class="p.isPublic ? 'badge-green' : 'badge-gray'">{{ p.isPublic ? '公开' : '隐藏' }}</span>
              </td>
              <td>
                <div class="action-group justify-end">
                  <router-link :to="`/admin/problems/${p.id}/edit`" class="action-btn">编辑</router-link>
                  <router-link :to="`/admin/problems/${p.id}/testdata`" class="action-btn">数据</router-link>
                  <button class="action-btn" @click="rejudge(p)">重判</button>
                  <button class="action-btn" @click="exportOne(p)">导出</button>
                  <button class="action-btn" @click="togglePublic(p)">{{ p.isPublic ? '隐藏' : '公开' }}</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <EmptyState v-if="!loading && !list.length" icon="book" title="没有题目" desc="新增一道，或者导入现有的 zip" compact />
      <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>

      <div class="px-4 py-3 border-t border-ink-100">
        <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => ((page = p), load())" />
      </div>
    </div>
  </div>
</template>
