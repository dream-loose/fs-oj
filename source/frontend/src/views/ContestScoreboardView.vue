<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { contestApi } from '@/api/contest'
import { STREAM_AVAILABLE, openStream } from '@/api/stream'
import ScoreboardTable from '@/components/contest/ScoreboardTable.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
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
  <div class="page-wrap">
    <PageHeader :title="contest?.title || '榜单'" tag="实时榜单">
      <template #title-extra>
        <span
          v-if="live"
          class="inline-flex items-center gap-1.5 text-[12px] font-medium text-ok-700"
        >
          <span class="w-1.5 h-1.5 rounded-full bg-ok-600 animate-pulse"></span>实时
        </span>
        <span v-else class="text-[12px] text-ink-400">{{ autoRefresh ? '自动刷新' : '已暂停' }}</span>
      </template>
      <template #actions>
        <router-link :to="'/contests/' + contestId" class="btn btn-ghost btn-sm">比赛详情</router-link>
        <label class="flex items-center gap-1.5 text-[12px] text-ink-500">
          <input v-model="autoRefresh" type="checkbox" class="accent-brand-600" />
          自动更新
        </label>
        <button class="btn btn-ghost btn-sm" @click="load()">手动刷新</button>
      </template>
    </PageHeader>

    <div class="flex flex-wrap items-center gap-x-4 gap-y-1 mb-4 meta">
      <span>{{ board?.rule }} 赛制</span>
      <span>共 <b class="num text-ink-700">{{ board?.total || 0 }}</b> 人</span>
      <span>更新于 <b class="num text-ink-700">{{ updatedAt || '—' }}</b></span>
      <span v-if="contest?.status === 'running'">距结束 <b class="num text-ink-700">{{ countdown }}</b></span>
    </div>

    <div
      v-if="board?.frozen"
      class="mb-4 rounded-2xl border border-accent-200 bg-accent-50 px-4 py-3 flex items-start gap-2"
    >
      <span class="mt-0.5 text-accent-500"><AppIcon name="lock" size="w-4 h-4" /></span>
      <div class="text-[12px] text-accent-700 leading-6">
        <p class="font-medium">
          榜单已封榜<span v-if="contest?.status === 'running'" class="font-normal"> · 距解封 {{ countdown }}</span>
        </p>
        <p>
          封榜时间 {{ fmtDate(board.freezeAt || '') }}，此后产生的提交在榜上显示为 <span class="num">?</span>。
          本人仍可在自己的提交记录中看到真实结果，比赛结束后自动解封并重算排名。
        </p>
      </div>
    </div>

    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <template v-else-if="board">
      <ScoreboardTable :board="board" :highlight-user-id="auth.user?.id" />
      <div class="mt-3 flex flex-wrap items-center gap-3 text-[12px] text-ink-500">
        <span class="inline-flex items-center gap-1.5"><span class="w-3 h-3 rounded-md bg-ok-50 border border-ok-100"></span>通过</span>
        <span class="inline-flex items-center gap-1.5"><span class="w-3 h-3 rounded-md bg-err-50 border border-err-100"></span>失败次数</span>
        <span class="inline-flex items-center gap-1.5"><span class="w-3 h-3 rounded-md bg-ink-100 border border-ink-200"></span>封榜隐藏</span>
        <span class="ml-auto">当前账号在榜上的行已高亮</span>
      </div>
    </template>
  </div>
</template>
