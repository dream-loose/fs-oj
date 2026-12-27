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
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const list = ref<Submission[]>([])
const total = ref(0)
const loading = ref(true)
const problems = ref<Problem[]>([])

const filters = reactive({ verdict: '', language: '', problemId: '', page: 1, pageSize: 20 })
const rejudgingId = ref<number | null>(null)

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
    <div class="page-head">
      <div>
        <h1 class="page-title">评测记录</h1>
        <p class="page-subtitle">共 {{ total }} 条提交，点任意一条看逐测试点结果</p>
      </div>
    </div>

    <div class="card mt-4">
      <div class="p-3 flex flex-wrap items-center gap-2">
        <AppIcon name="filter" size="w-3.5 h-3.5" class="text-ink-400 shrink-0" />
        <select v-model="filters.verdict" class="select w-32" @change="pushQuery({ verdict: filters.verdict, page: 1 })">
          <option v-for="v in VERDICT_OPTIONS" :key="v.value" :value="v.value">{{ v.label }}</option>
        </select>
        <select v-model="filters.language" class="select w-32" @change="pushQuery({ language: filters.language, page: 1 })">
          <option value="">全部语言</option>
          <option v-for="l in LANGUAGES" :key="l.value" :value="l.value">{{ l.label }}</option>
        </select>
        <select v-model="filters.problemId" class="select w-52" @change="pushQuery({ problemId: filters.problemId, page: 1 })">
          <option value="">全部题目</option>
          <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }} {{ p.title }}</option>
        </select>
        <span v-if="route.query.contestId" class="chip bg-brand-50 text-brand-700">仅看本场比赛</span>
      </div>
    </div>

    <div class="card mt-3 overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="!w-16">编号</th>
            <th class="!w-[88px]">状态</th>
            <th>题目</th>
            <th class="!w-36">提交者</th>
            <th class="!w-[108px]">语言</th>
            <th class="!w-20 text-right">用时</th>
            <th class="!w-20 text-right">内存</th>
            <th class="!w-[132px] text-right">提交时间</th>
            <th v-if="auth.isAdmin" class="!w-[72px] text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in list" :key="s.id">
            <td>
              <router-link :to="`/submissions/${s.id}`" class="font-mono text-[12px] text-ink-400 hover:text-brand-700">#{{ s.id }}</router-link>
            </td>
            <td>
              <router-link :to="`/submissions/${s.id}`"><VerdictBadge :verdict="s.verdict" size="sm" /></router-link>
            </td>
            <td class="max-w-0">
              <router-link :to="`/problems/${s.problemDisplayId}`" class="flex items-center gap-1.5 min-w-0 hover:text-brand-700">
                <span class="font-mono text-[12px] text-ink-400 shrink-0">{{ s.problemDisplayId }}</span>
                <span class="text-[13px] text-ink-800 truncate">{{ s.problemTitle }}</span>
              </router-link>
            </td>
            <td>
              <span class="inline-flex items-center">
                <router-link
                  :to="`/u/${s.username}`"
                  class="text-[13px] hover:text-brand-700"
                  :class="s.authorCheat ? 'text-amber-800 font-medium' : 'text-ink-700'"
                >{{ s.nickname }}</router-link>
                <UserTag :role="s.authorRole" :cheat="s.authorCheat" />
              </span>
            </td>
            <td class="text-[12px] text-ink-600">{{ languageLabel(s.language) }}</td>
            <td class="table-num text-[12px] text-ink-500">{{ fmtTime(s.timeUsedMs) }}</td>
            <td class="table-num text-[12px] text-ink-500">{{ fmtMemory(s.memoryUsedKb) }}</td>
            <td class="table-num text-[12px] text-ink-400">{{ fmtDate(s.createdAt) }}</td>
            <td v-if="auth.isAdmin" class="text-right">
              <button
                class="action-btn"
                :disabled="rejudgingId === s.id"
                @click="rejudge(s)"
              >重测</button>
            </td>
          </tr>
        </tbody>
      </table>

      <EmptyState
        v-if="!loading && !list.length"
        icon="code"
        title="暂无提交记录"
        desc="去题库挑一道题试试"
        compact
      />
      <p v-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
    </div>

    <div class="mt-3">
      <Pagination :page="filters.page" :page-size="filters.pageSize" :total="total" @update:page="(p) => pushQuery({ page: p })" />
    </div>
  </div>
</template>
