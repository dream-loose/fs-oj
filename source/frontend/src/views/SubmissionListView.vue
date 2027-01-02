<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { submissionApi } from '@/api/submission'
import { problemApi } from '@/api/problem'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
import Pagination from '@/components/common/Pagination.vue'
import { VERDICT_OPTIONS, LANGUAGES, languageLabel } from '@/utils/verdict'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { fmtDate, fmtMemory, fmtTime } from '@/utils/format'
import type { Problem, Submission } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import DataTable from '@/components/common/DataTable.vue'
import FilterBar from '@/components/common/FilterBar.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const list = ref<Submission[]>([])
const total = ref(0)
const loading = ref(true)
const problems = ref<Problem[]>([])

const filters = reactive({ verdict: '', language: '', problemId: '', scope: '', page: 1, pageSize: 20 })
const rejudgingId = ref<number | null>(null)

const showingAll = computed(() => auth.isAdmin && filters.scope === 'all')

const columns = computed(() => {
  const cols: any[] = [
    { key: 'id', label: '编号', width: '80px', mono: true },
    { key: 'verdict', label: '状态', width: '96px' },
    { key: 'problem', label: '题目' },
    { key: 'author', label: '提交者', width: '144px' },
    { key: 'language', label: '语言', width: '112px' },
    { key: 'timeUsedMs', label: '用时', width: '84px', align: 'right', mono: true },
    { key: 'memoryUsedKb', label: '内存', width: '84px', align: 'right', mono: true },
    { key: 'createdAt', label: '提交时间', width: '148px', align: 'right', mono: true, nowrap: true }
  ]
  if (auth.isAdmin) cols.push({ key: 'actions', label: '操作', width: '80px', align: 'right' })
  return cols
})

async function rejudge(s: Submission) {
  rejudgingId.value = s.id
  try {
    await submissionApi.rejudge(s.id)
    s.status = 'pending'
    s.verdict = 'PENDING'
    ui.toast(`#${s.id} 已重新加入判题队列`, 'success')
  } catch (e: any) {
    ui.toast(e?.message || '重测失败', 'error')
  } finally {
    rejudgingId.value = null
  }
}

function readQuery() {
  filters.verdict = (route.query.verdict as string) || ''
  filters.language = (route.query.language as string) || ''
  filters.problemId = (route.query.problemId as string) || ''
  filters.scope = (route.query.scope as string) || ''
  filters.page = Number(route.query.page) || 1
}

function pushQuery(patch: Record<string, any> = {}) {
  const merged = { ...filters, ...patch }
  const query: Record<string, any> = { ...route.query }
  const setOrDelete = (key: string, value: any) => {
    if (value) query[key] = value
    else delete query[key]
  }
  setOrDelete('verdict', merged.verdict)
  setOrDelete('language', merged.language)
  setOrDelete('problemId', merged.problemId)
  setOrDelete('scope', merged.scope)
  if (merged.page && merged.page > 1) query.page = merged.page
  else delete query.page
  router.replace({ path: route.path, query })
}

// 页面上还有排队/评测中的记录时，每 2 秒静默刷新一次，判完自动停
const hasPending = computed(() => list.value.some((s) => s.status !== 'finished'))
let ticker: number | undefined

function startTicker() {
  if (ticker) window.clearInterval(ticker)
  ticker = window.setInterval(async () => {
    if (!hasPending.value) {
      window.clearInterval(ticker)
      ticker = undefined
      return
    }
    await fetchList(true)
  }, 2000)
}

async function fetchList(silent = false) {
  if (!silent) loading.value = true
  try {
    const res = await submissionApi.list({
      verdict: filters.verdict || undefined,
      language: filters.language || undefined,
      problemId: filters.problemId || undefined,
      contestId: route.query.contestId || undefined,
      scope: filters.scope || undefined,
      page: filters.page,
      pageSize: filters.pageSize
    })
    list.value = res.list
    total.value = res.total
    if (hasPending.value) startTicker()
  } finally {
    loading.value = false
  }
}

watch(
  () => route.query,
  () => {
    readQuery()
    fetchList()
  },
  { immediate: true }
)

onBeforeUnmount(() => ticker && window.clearInterval(ticker))

problemApi.list({ pageSize: 100 }).then((res) => (problems.value = res.list))
</script>

<template>
  <div class="page-wrap">
    <PageHeader :title="showingAll ? '评测记录' : '我的评测记录'">
      <template #title-extra>
        <span class="chip chip-outline num">共 {{ total }} 条</span>
      </template>
    </PageHeader>
    <p class="mb-3 text-[12px] text-ink-400">
      这里默认只看你自己的提交；想看某道题所有人的提交，去那道题的「提交记录」页签。
    </p>

    <div class="card p-3.5">
      <FilterBar :count="total ? `共 ${total} 条提交` : ''">
        <AppIcon name="filter" size="w-3.5 h-3.5" class="text-ink-400 shrink-0" />
        <select v-model="filters.verdict" class="filter-field w-32" @change="pushQuery({ verdict: filters.verdict, page: 1 })">
          <option v-for="v in VERDICT_OPTIONS" :key="v.value" :value="v.value">{{ v.label }}</option>
        </select>
        <select v-model="filters.language" class="filter-field w-32" @change="pushQuery({ language: filters.language, page: 1 })">
          <option value="">全部语言</option>
          <option v-for="l in LANGUAGES" :key="l.value" :value="l.value">{{ l.label }}</option>
        </select>
        <select
          v-if="auth.isAdmin"
          v-model="filters.scope"
          class="filter-field w-32"
          @change="pushQuery({ scope: filters.scope, page: 1 })"
        >
          <option value="">只看我的</option>
          <option value="all">全站提交</option>
        </select>
        <select v-model="filters.problemId" class="filter-field w-52" @change="pushQuery({ problemId: filters.problemId, page: 1 })">
          <option value="">全部题目</option>
          <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }} {{ p.title }}</option>
        </select>
        <span v-if="route.query.contestId" class="chip chip-brand">仅看本场比赛</span>
      </FilterBar>
    </div>

    <div class="card mt-3 overflow-hidden">
      <DataTable :columns="columns" :rows="list" :row-to="(r: any) => '/submissions/' + r.id">
        <template #cell-id="{ row }">
          <router-link :to="`/submissions/${row.id}`" class="text-[12px] text-ink-400 hover:text-brand-700">#{{ row.id }}</router-link>
        </template>
        <template #cell-verdict="{ row }">
          <router-link :to="`/submissions/${row.id}`"><VerdictBadge :verdict="row.verdict" size="sm" /></router-link>
        </template>
        <template #cell-problem="{ row }">
          <router-link :to="`/problems/${row.problemDisplayId}`" class="flex items-center gap-1.5 min-w-0 hover:text-brand-700">
            <span class="num text-[12px] text-ink-400 shrink-0">{{ row.problemDisplayId }}</span>
            <span class="text-[13px] font-medium text-ink-800 truncate">{{ row.problemTitle }}</span>
          </router-link>
        </template>
        <template #cell-author="{ row }">
          <span class="inline-flex items-center">
            <router-link
              :to="`/u/${row.username}`"
              class="text-[13px] hover:text-brand-700"
              :class="row.authorCheat ? 'text-accent-700 font-medium' : 'text-ink-700'"
            >{{ row.nickname }}</router-link>
            <UserTag :role="row.authorRole" :cheat="row.authorCheat" />
          </span>
        </template>
        <template #cell-language="{ row }">
          <span class="text-[12px] text-ink-600">{{ languageLabel(row.language) }}</span>
        </template>
        <template #cell-timeUsedMs="{ row }">
          <span class="text-[12px] text-ink-500">{{ fmtTime(row.timeUsedMs) }}</span>
        </template>
        <template #cell-memoryUsedKb="{ row }">
          <span class="text-[12px] text-ink-500">{{ fmtMemory(row.memoryUsedKb) }}</span>
        </template>
        <template #cell-createdAt="{ row }">
          <span class="table-time">{{ fmtDate(row.createdAt) }}</span>
        </template>
        <template #cell-actions="{ row }">
          <button class="action-btn" :disabled="rejudgingId === row.id" @click="rejudge(row)">重测</button>
        </template>
        <template #empty>
          <EmptyState v-if="!loading && !list.length" icon="code" :title="showingAll ? '还没有提交记录' : '你还没有提交记录'" compact>
            <router-link to="/problems" class="btn btn-primary btn-sm">去题库</router-link>
          </EmptyState>
          <p v-else-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
        </template>
      </DataTable>
    </div>

    <div class="mt-3">
      <Pagination :page="filters.page" :page-size="filters.pageSize" :total="total" @update:page="(p) => pushQuery({ page: p })" />
    </div>
  </div>
</template>
