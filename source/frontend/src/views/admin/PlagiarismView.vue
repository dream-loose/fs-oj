<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, reactive, ref } from 'vue'
import { adminApi } from '@/api/admin'
const CodeEditor = defineAsyncComponent(() => import('@/components/editor/CodeEditor.vue'))
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppModal from '@/components/common/AppModal.vue'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import type { PlagiarismDetail, PlagiarismPair, Problem } from '@/types'

const ui = useUiStore()

const problems = ref<Problem[]>([])
const list = ref<PlagiarismPair[]>([])
const loading = ref(true)
const scanning = ref(false)

const scanForm = reactive({ problemId: '' as string | number, days: 30, threshold: 0.75 })
const filter = reactive({ problemId: '' as string | number, minScore: 0 })

const lastScan = ref<{ displayId: string; scanned: number; pairs: number; comparedPairs: number } | null>(null)

const detail = ref<PlagiarismDetail | null>(null)
const detailLoading = ref(false)
const detailId = ref<number | null>(null)

const KIND_LABEL: Record<string, { text: string; cls: string }> = {
  identical: { text: '几乎相同', cls: 'bg-rose-50 text-rose-600 border-rose-100' },
  renamed: { text: '改了名字', cls: 'bg-amber-50 text-amber-700 border-amber-100' },
  similar: { text: '大段相同', cls: 'bg-sky-50 text-sky-600 border-sky-100' }
}

function kindOf(k: string) {
  return KIND_LABEL[k] || KIND_LABEL.similar
}

function scoreTone(s: number) {
  if (s >= 0.95) return 'bg-rose-500'
  if (s >= 0.85) return 'bg-amber-500'
  return 'bg-brand-500'
}

async function loadProblems() {
  try {
    const res = await adminApi.problems({ pageSize: 300 })
    problems.value = res.list
  } catch {
    problems.value = []
  }
}

async function loadList() {
  loading.value = true
  try {
    const res = await adminApi.plagiarismList({
      problemId: filter.problemId || undefined,
      minScore: filter.minScore || undefined,
      limit: 200
    })
    list.value = res.list
  } catch (e: any) {
    ui.toast(e?.message || '读取查重结果失败', 'error')
  } finally {
    loading.value = false
  }
}

async function scan() {
  if (!scanForm.problemId) {
    ui.toast('先选一道题', 'error')
    return
  }
  scanning.value = true
  try {
    const r = await adminApi.plagiarismScan(scanForm.problemId, {
      days: Number(scanForm.days) || 30,
      threshold: Number(scanForm.threshold) || 0.75,
      limit: 150
    })
    lastScan.value = { displayId: r.displayId, scanned: r.scanned, pairs: r.pairs, comparedPairs: r.comparedPairs }
    ui.toast(`比完 ${r.scanned} 条提交，命中 ${r.pairs} 对`, 'success')
    filter.problemId = r.problemId
    await loadList()
  } catch (e: any) {
    ui.toast(e?.message || '查重失败', 'error')
  } finally {
    scanning.value = false
  }
}

async function openDetail(p: PlagiarismPair) {
  detailId.value = p.id
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await adminApi.plagiarismDetail(p.id)
  } catch (e: any) {
    ui.toast(e?.message || '读取详情失败', 'error')
    detailId.value = null
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  detailId.value = null
  detail.value = null
}

async function remove(p: PlagiarismPair) {
  if (!confirm(`把「${p.nickA} ↔ ${p.nickB}」这条记成误报并删除？`)) return
  try {
    await adminApi.plagiarismDelete(p.id)
    list.value = list.value.filter((x) => x.id !== p.id)
    ui.toast('已删除', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

const avgScore = computed(() => {
  if (!list.value.length) return 0
  return list.value.reduce((s, x) => s + x.similarity, 0) / list.value.length
})

onMounted(async () => {
  await loadProblems()
  await loadList()
})
</script>

<template>
  <div class="space-y-4">
    <PageHeader title="代码查重">
      <template #title-extra>
        <span class="chip chip-outline num">{{ list.length }} 对可疑提交</span>
      </template>
    </PageHeader>

    <!-- 跑一次查重 -->
    <SectionCard title="跑一次查重" icon="search">
      <div class="flex flex-wrap items-end gap-3">
        <div class="min-w-[220px]">
          <label class="label">查哪道题</label>
          <select v-model="scanForm.problemId" class="select w-full">
            <option value="">选择题目…</option>
            <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }} {{ p.title }}</option>
          </select>
        </div>
        <div class="w-[120px]">
          <label class="label">考察最近</label>
          <select v-model.number="scanForm.days" class="select w-full">
            <option :value="7">7 天</option>
            <option :value="30">30 天</option>
            <option :value="90">90 天</option>
            <option :value="180">180 天</option>
            <option :value="365">一年</option>
          </select>
        </div>
        <div class="w-[140px]">
          <label class="label">相似度阈值</label>
          <select v-model.number="scanForm.threshold" class="select w-full">
            <option :value="0.6">60%（宽松）</option>
            <option :value="0.75">75%（默认）</option>
            <option :value="0.85">85%（严格）</option>
            <option :value="0.95">95%（只抓几乎一样）</option>
          </select>
        </div>
        <button class="btn btn-primary btn-sm" :disabled="scanning" @click="scan">
          {{ scanning ? '正在比对…' : '开始查重' }}
        </button>
        <p class="text-[12px] text-ink-500 leading-5 max-w-[420px]">
          取该题最近的提交，去掉注释、抹平字符串、按 token 6-gram 指纹比两两相似度；
          变量名不同也能认出来。同一个人的多次提交不互相比较。
        </p>
      </div>

      <div v-if="lastScan" class="mt-3 rounded-xl bg-brand-50/60 border border-brand-100 px-3 py-2 text-[12px] text-brand-800">
        {{ lastScan.displayId }}：比较 <span class="num">{{ lastScan.scanned }}</span> 条提交、<span class="num">{{ lastScan.comparedPairs }}</span> 对组合，命中
        <b class="num">{{ lastScan.pairs }}</b> 对可疑
      </div>
    </SectionCard>

    <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
      <StatTile label="可疑提交对" :value="list.length" unit="对" tone="brand" icon="search" />
      <StatTile label="平均相似度" :value="Math.round(avgScore * 100) + '%'" :tone="avgScore >= 0.85 ? 'accent' : 'ink'" icon="trending" />
      <StatTile label="上次扫描题号" :value="lastScan?.displayId || '—'" icon="book" />
      <StatTile label="上次命中" :value="lastScan?.pairs || 0" unit="对" tone="accent" icon="alert" />
    </div>

    <!-- 结果 -->
    <div class="card overflow-hidden">
      <div class="panel-head">
        <span class="panel-title">可疑提交</span>
        <div class="flex items-center gap-2">
          <select v-model="filter.problemId" class="select !h-7 !text-[12px]" @change="loadList">
            <option value="">全部题目</option>
            <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }}</option>
          </select>
          <select v-model.number="filter.minScore" class="select !h-7 !text-[12px]" @change="loadList">
            <option :value="0">全部相似度</option>
            <option :value="0.8">≥ 80%</option>
            <option :value="0.9">≥ 90%</option>
            <option :value="0.95">≥ 95%</option>
          </select>
          <span class="text-[12px] text-ink-400 num">{{ list.length }} 对</span>
        </div>
      </div>

      <DataTable
        :columns="[
          { key: 'problemDisplayId', label: '题目', width: '112px', mono: true },
          { key: 'nickA', label: 'A 方' },
          { key: 'nickB', label: 'B 方' },
          { key: 'similarity', label: '相似度', width: '176px' },
          { key: 'kind', label: '判定', width: '120px' },
          { key: 'createdAt', label: '发现时间', width: '176px', align: 'right' },
          { key: 'actions', label: '操作', width: '136px', align: 'right' }
        ]"
        :rows="list"
      >
        <template #cell-problemDisplayId="{ row }">
          <span class="font-mono text-[12px] text-ink-500">{{ row.problemDisplayId }}</span>
        </template>
        <template #cell-nickA="{ row }">
          <router-link :to="`/u/${row.userA}`" class="text-[12.5px] font-medium text-ink-800 hover:text-brand-700">{{ row.nickA }}</router-link>
          <router-link :to="`/submissions/${row.subA}`" class="ml-1.5 font-mono text-[12px] text-ink-400 hover:text-brand-600">#{{ row.subA }}</router-link>
        </template>
        <template #cell-nickB="{ row }">
          <router-link :to="`/u/${row.userB}`" class="text-[12.5px] font-medium text-ink-800 hover:text-brand-700">{{ row.nickB }}</router-link>
          <router-link :to="`/submissions/${row.subB}`" class="ml-1.5 font-mono text-[12px] text-ink-400 hover:text-brand-600">#{{ row.subB }}</router-link>
        </template>
        <template #cell-similarity="{ row }">
          <div class="flex items-center gap-2">
            <div class="h-1.5 w-[76px] rounded-full bg-ink-100 overflow-hidden">
              <div class="h-full rounded-full" :class="scoreTone(row.similarity)" :style="{ width: Math.round(row.similarity * 100) + '%' }"></div>
            </div>
            <span class="text-[12px] num text-ink-700 font-semibold">{{ Math.round(row.similarity * 100) }}%</span>
          </div>
        </template>
        <template #cell-kind="{ row }">
          <span class="badge" :class="kindOf(row.kind).cls">{{ kindOf(row.kind).text }}</span>
        </template>
        <template #cell-createdAt="{ row }">
          <span class="table-time">{{ fmtDate(row.createdAt) }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <button class="action-btn" @click="openDetail(row)">对比</button>
            <button class="action-btn action-btn-danger" @click="remove(row)">误报</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">读取中…</p>
          <EmptyState v-else icon="search" title="还没有查重结果" compact />
        </template>
      </DataTable>

      <p v-if="list.length" class="px-4 py-3 text-[12px] text-ink-400 border-t border-ink-100">
        平均相似度 <span class="num">{{ Math.round(avgScore * 100) }}</span>%。判定只是辅助：题库题、模板题（比如这站的 A+B）本来就容易撞，看到高分先点「对比」看代码。
      </p>
    </div>

    <!-- 对比弹层 -->
    <AppModal :open="detailId !== null" width="1240px" @update:open="closeDetail">
      <template #header>
        <div class="flex items-center gap-3 flex-wrap min-w-0">
          <h3 class="text-[14px] font-semibold text-ink-900">代码对比</h3>
          <template v-if="detail">
            <span class="text-[12px] text-ink-500">{{ detail.a.problemDisplayId }} {{ detail.a.problemTitle }}</span>
            <span class="chip num">相似度 {{ Math.round(detail.similarity * 100) }}%</span>
            <span class="badge" :class="kindOf(detail.kind).cls">{{ kindOf(detail.kind).text }}</span>
          </template>
        </div>
      </template>

      <div v-if="detailLoading" class="py-16 text-center text-[12.5px] text-ink-400">读取中…</div>
      <div v-else-if="detail" class="max-h-[70vh] overflow-y-auto space-y-4">
        <div class="grid lg:grid-cols-2 gap-3">
          <div>
            <div class="flex items-center justify-between mb-1.5">
              <p class="text-[12.5px] text-ink-800">
                <b>{{ detail.a.nickname }}</b>
                <span class="text-ink-400 ml-1">@{{ detail.a.username }}</span>
                <router-link :to="`/submissions/${detail.a.id}`" class="ml-1.5 font-mono text-[12px] text-brand-700 hover:underline">#{{ detail.a.id }}</router-link>
              </p>
              <p class="text-[12px] text-ink-400 num">{{ fmtDate(detail.a.createdAt) }} · {{ detail.a.verdict }}</p>
            </div>
            <CodeEditor :model-value="detail.a.sourceCode" read-only height="380px" />
          </div>
          <div>
            <div class="flex items-center justify-between mb-1.5">
              <p class="text-[12.5px] text-ink-800">
                <b>{{ detail.b.nickname }}</b>
                <span class="text-ink-400 ml-1">@{{ detail.b.username }}</span>
                <router-link :to="`/submissions/${detail.b.id}`" class="ml-1.5 font-mono text-[12px] text-brand-700 hover:underline">#{{ detail.b.id }}</router-link>
              </p>
              <p class="text-[12px] text-ink-400 num">{{ fmtDate(detail.b.createdAt) }} · {{ detail.b.verdict }}</p>
            </div>
            <CodeEditor :model-value="detail.b.sourceCode" read-only height="380px" />
          </div>
        </div>

        <div v-if="detail.sharedCodes.length">
          <p class="text-[12px] text-ink-600 mb-1.5">最像的片段（{{ detail.shared }} 段指纹重合，下面是其中最长的 {{ detail.sharedCodes.length }} 段）</p>
          <div class="space-y-1.5">
            <pre
              v-for="(seg, i) in detail.sharedCodes"
              :key="i"
              class="rounded-xl bg-[#101725] text-[#d7dce5] border border-[#1e293b] px-3 py-2 text-[12px] leading-6 font-mono whitespace-pre-wrap break-all overflow-x-auto"
            >{{ seg }}</pre>
          </div>
        </div>
      </div>
    </AppModal>
  </div>
</template>

