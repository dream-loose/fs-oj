<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { contestApi } from '@/api/contest'
import { STREAM_AVAILABLE, openStream } from '@/api/stream'
import ScoreboardTable from '@/components/contest/ScoreboardTable.vue'
import { fmtDate } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'
import type { Contest, Scoreboard } from '@/types'

const route = useRoute()
const auth = useAuthStore()

const contest = ref<Contest | null>(null)
const board = ref<Scoreboard | null>(null)
const loading = ref(true)
const autoRefresh = ref(true)
const updatedAt = ref('')
const live = ref(false)          // SSE 正在推送
const now = ref(Date.now())
let timer: number | undefined
let clock: number | undefined
let streamRef: { close: () => void } | null = null
let retries = 0

const contestId = computed(() => String(route.params.id))

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const [c, b] = await Promise.all([contestApi.detail(contestId.value), contestApi.scoreboard(contestId.value)])
    contest.value = c
    board.value = b
    updatedAt.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
  } finally {
    loading.value = false
  }
}

// 没有 SSE（mock 模式或后端旧版）时的兜底：10 秒一轮
function startPolling() {
  if (timer) window.clearInterval(timer)
  timer = window.setInterval(() => {
    if (autoRefresh.value && !live.value) load(true)
  }, 10000)
}

function stopStream() {
  streamRef?.close()
  streamRef = null
  live.value = false
}

// 榜单走 SSE：只在内容变化时收到帧，比 10 秒轮询更跟手
function startStream() {
  if (!STREAM_AVAILABLE) return
  stopStream()
  streamRef = openStream(`/contests/${contestId.value}/scoreboard/stream`, (payload) => {
    live.value = true
    retries = 0
    if (payload.board) board.value = payload.board
    updatedAt.value = payload.updatedAt || new Date().toLocaleTimeString('zh-CN', { hour12: false })
    if (payload.board?.frozen !== undefined) {
      // 封榜状态变化时同步提示
    }
  }, {
    onError: () => {
      live.value = false
      if (retries < 3 && autoRefresh.value) {
        retries += 1
        window.setTimeout(() => autoRefresh.value && startStream(), 2000 * retries)
      }
    },
    onEnd: () => {
      live.value = false
    }
  })
}

// 封榜 / 比赛剩余时间（每 30 秒走一次，只影响文字）
const countdown = computed(() => {
  const end = contest.value?.endTime
  if (!end) return ''
  const ms = new Date(end).getTime() - now.value
  if (ms <= 0) return '已结束'
  const m = Math.floor(ms / 60000)
  const h = Math.floor(m / 60)
  return h > 0 ? `${h} 小时 ${m % 60} 分` : `${m} 分`
})

watch(autoRefresh, (on) => {
  if (on) startStream()
  else stopStream()
})

onMounted(async () => {
  await load()
  startStream()
  startPolling()
  clock = window.setInterval(() => (now.value = Date.now()), 30000)
})

onBeforeUnmount(() => {
  timer && window.clearInterval(timer)
  clock && window.clearInterval(clock)
  stopStream()
})
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="flex flex-wrap items-end justify-between gap-3 mb-4">
      <div>
        <div class="flex items-center gap-2 text-xs text-slate-400">
          <router-link :to="`/contests/${contestId}`" class="hover:text-brand-600">比赛详情</router-link>
          <span>/</span>
          <span>实时榜单</span>
        </div>
        <h1 class="mt-1 text-lg font-semibold text-slate-900">{{ contest?.title || '榜单' }}</h1>
        <p class="flex flex-wrap items-center gap-2 text-xs text-slate-400 mt-1">
          <span>{{ board?.rule }} 赛制 · 共 {{ board?.total || 0 }} 人</span>
          <span class="text-slate-300">·</span>
          <span v-if="live" class="flex items-center gap-1 text-emerald-600">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>实时
          </span>
          <span v-else class="text-slate-400">{{ autoRefresh ? '自动刷新' : '已暂停' }}</span>
          <span class="text-slate-300">·</span>
          <span>更新于 {{ updatedAt || '—' }}</span>
          <span v-if="contest?.status === 'running'" class="text-slate-300">·</span>
          <span v-if="contest?.status === 'running'">距结束 {{ countdown }}</span>
        </p>
      </div>
      <div class="flex items-center gap-2">
        <label class="flex items-center gap-1.5 text-xs text-slate-500">
          <input v-model="autoRefresh" type="checkbox" class="accent-brand-600" />
          自动更新
        </label>
        <button class="btn btn-ghost btn-sm" @click="load()">手动刷新</button>
      </div>
    </div>

    <div
      v-if="board?.frozen"
      class="mb-4 rounded border border-amber-200 bg-amber-50 px-4 py-3 flex items-start gap-2"
    >
      <span class="mt-0.5 text-amber-500">🔒</span>
      <div class="text-xs text-amber-800 leading-6">
        <p class="font-medium">
          榜单已封榜<span v-if="contest?.status === 'running'" class="font-normal"> · 距解封 {{ countdown }}</span>
        </p>
        <p>
          封榜时间 {{ fmtDate(board.freezeAt || '') }}，此后产生的提交在榜上显示为 <span class="font-mono">?</span>。
          本人仍可在自己的提交记录中看到真实结果，比赛结束后自动解封并重算排名。
        </p>
      </div>
    </div>

    <div v-if="loading" class="card card-pad text-center py-16 text-sm text-slate-400">加载中…</div>

    <template v-else-if="board">
      <ScoreboardTable :board="board" :highlight-user-id="auth.user?.id" />
      <div class="mt-3 flex flex-wrap items-center gap-4 text-xs text-slate-400">
        <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-emerald-50 border border-emerald-200"></span>通过</span>
        <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-rose-50 border border-rose-200"></span>失败次数</span>
        <span class="flex items-center gap-1"><span class="w-3 h-3 rounded bg-slate-100 border border-slate-200"></span>封榜隐藏</span>
        <span class="ml-auto">当前账号在榜上的行已高亮</span>
      </div>
    </template>
  </div>
</template>
