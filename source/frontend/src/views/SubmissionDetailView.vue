<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { submissionApi } from '@/api/submission'
import { downloadFile } from '@/api/http'
import JudgeProgress from '@/components/judge/JudgeProgress.vue'
import CaseTileGrid from '@/components/judge/CaseTileGrid.vue'
import CaseCompare from '@/components/judge/CaseCompare.vue'
import CodeEditor from '@/components/editor/CodeEditor.vue'
import { usePoller } from '@/composables/usePolling'
import { STREAM_AVAILABLE, openStream } from '@/api/stream'
import { useUiStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import type { CaseResult, Submission } from '@/types'
import { verdictMeta, languageLabel } from '@/utils/verdict'
import { fmtDate, fmtMemory } from '@/utils/format'
import UserTag from '@/components/common/UserTag.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import StatTile from '@/components/common/StatTile.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()
const poller = usePoller()
const ui = useUiStore()
const auth = useAuthStore()

const sub = ref<Submission | null>(null)
const live = ref(false)
const streamRef = ref<{ close: () => void } | null>(null)
let fallbackTimer: number | undefined
const loading = ref(true)
const error = ref('')
const tab = ref<'info' | 'code'>('info')
const selectedCase = ref<number | null>(null)
const copied = ref(false)
const downloading = ref(false)
const rejudging = ref(false)

const judging = computed(() => sub.value?.status !== 'finished')
const stuck = ref(false)
const queued = computed(() => sub.value?.status === 'pending')
const meta = computed(() => verdictMeta(sub.value?.verdict))
const accepted = computed(() => sub.value?.verdict === 'AC')

// 洛谷习惯：只开放第一个没通过的测试点数据
// 顶部徽标：判题中显示 Judging / Waiting，完成后显示 Accepted / Unaccepted
const badgeText = computed(() => {
  if (judging.value) return queued.value ? 'Waiting' : 'Judging'
  return accepted.value ? 'Accepted' : meta.value.label
})
const badgeClass = computed(() => {
  if (judging.value) return 'bg-sky-50 text-sky-600'
  if (accepted.value) return 'bg-brand-50 text-brand-700'
  return sub.value?.verdict === 'CE' ? 'bg-ink-100 text-ink-600' : 'bg-rose-50 text-rose-600'
})

const firstFail = computed(() => sub.value?.cases.find((c) => c.verdict !== 'AC') || null)

// 格子照旧全给（通过的也要看得见判定和耗时），只是通过的点不展开输入输出
const failCases = computed(() => (sub.value?.cases || []).filter((c) => (c.verdict || 'AC') !== 'AC'))
const shownCases = computed(() => sub.value?.cases || [])
// 选中的点能不能展开「输入 / 你的输出 / 标准答案」：只有没通过的才给
const selectedCaseObj = computed(() => (sub.value?.cases || []).find((c) => c.index === selectedCase.value) || null)
const selectedIsFail = computed(() => !!selectedCaseObj.value && (selectedCaseObj.value.verdict || 'AC') !== 'AC')
const allAccepted = computed(
  () => !judging.value && !!sub.value && sub.value.cases.length > 0 && failCases.value.length === 0
)
// 正在展开的那个点如果也没通过，下载区就跟着它走
const downloadTarget = computed(() => {
  const sel = selectedCase.value
  const hit = sel != null ? sub.value?.cases.find((c) => c.index === sel && c.verdict !== 'AC') : null
  return hit || firstFail.value
})

// 评测完默认展开第一个失败点，方便直接看差在哪
watch(
  () => [sub.value?.status, sub.value?.cases.length, sub.value?.verdict],
  () => {
    if (sub.value?.status !== 'finished') return
    if (selectedCase.value != null) return
    const f = firstFail.value
    if (f) selectedCase.value = f.index
  }
)

/* ---------------- 实时推送（沿用 SSE，失败退回轮询） ---------------- */
function applySnapshot(snap: any) {
  const cur = sub.value
  if (!cur) return
  cur.status = snap.status
  cur.verdict = snap.verdict
  cur.score = snap.score
  cur.timeUsedMs = snap.timeUsedMs
  cur.memoryUsedKb = snap.memoryUsedKb
  cur.totalCases = snap.totalCases
  if (typeof snap.queueAhead === 'number') cur.queueAhead = snap.queueAhead
  if (Array.isArray(snap.cases) && snap.cases.length) cur.cases = snap.cases as CaseResult[]
  if (snap.compileMessage) cur.compileMessage = snap.compileMessage
}

function stopAll() {
  poller.stop()
  streamRef.value?.close()
  streamRef.value = null
  live.value = false
  if (fallbackTimer) window.clearTimeout(fallbackTimer)
}

function startPolling(id: string | number) {
  let tries = 0
  poller.start(async () => {
    tries += 1
    const next = await submissionApi.detail(id)
    sub.value = next
    if (next.status === 'finished') return true
    // 兜底：两分钟还没出结果，别让页面无声地转下去
    if (tries > 130) {
      stuck.value = true
      return true
    }
    return false
  }, 900)
}

function followJudge(id: string | number) {
  if (!STREAM_AVAILABLE) {
    startPolling(id)
    return
  }
  let got = false
  fallbackTimer = window.setTimeout(() => {
    if (got) return
    streamRef.value?.close()
    streamRef.value = null
    poller.start(async () => {
      const next = await submissionApi.detail(id)
      sub.value = next
      return next.status === 'finished'
    }, 900)
  }, 6000)

  streamRef.value = openStream(`/submissions/${id}/stream`, (snap) => {
    got = true
    live.value = true
    if (fallbackTimer) window.clearTimeout(fallbackTimer)
    applySnapshot(snap)
    if (snap.status === 'finished') {
      live.value = false
      streamRef.value?.close()
      streamRef.value = null
    }
  }, {
    onError: () => {
      live.value = false
      if (fallbackTimer) window.clearTimeout(fallbackTimer)
      startPolling(id)
    },
    // 断流也要接住：后端重启、代理/防火墙掐连接时连接会正常结束，
    // 之前没处理就停在 Judging 不动，看着像「提交没反应」
    onEnd: () => {
      live.value = false
      if (sub.value?.status === 'finished') return
      startPolling(id)
    }
  })
}

async function load(id: string | number) {
  loading.value = true
  error.value = ''
  selectedCase.value = null
  stuck.value = false
  stopAll()
  try {
    const data = await submissionApi.detail(id)
    sub.value = data
    if (data.status !== 'finished') followJudge(id)
  } catch (e: any) {
    error.value = e.message || '提交不存在'
  } finally {
    loading.value = false
  }
}

function copyCode() {
  if (!sub.value?.sourceCode) return
  navigator.clipboard.writeText(sub.value.sourceCode).then(() => {
    copied.value = true
    setTimeout(() => (copied.value = false), 1600)
  })
}

async function downloadFailCase() {
  const target = downloadTarget.value
  if (!sub.value || !target) return
  downloading.value = true
  try {
    await downloadFile(
      `/submissions/${sub.value.id}/cases/${target.index}/download`,
      `${sub.value.problemDisplayId}-case${target.index}.zip`
    )
  } catch (e: any) {
    ui.toast(e?.message || '下载失败', 'error')
  } finally {
    downloading.value = false
  }
}

// 管理员重测：清掉逐点结果、状态回到 pending，再走一遍判题（页面会自动跟上实时推送）
async function rejudge() {
  if (!sub.value || rejudging.value) return
  rejudging.value = true
  try {
    await submissionApi.rejudge(sub.value.id)
    ui.toast('已重新加入判题队列', 'success')
    await load(sub.value.id)
  } catch (e: any) {
    ui.toast(e?.message || '重测失败', 'error')
  } finally {
    rejudging.value = false
  }
}

onMounted(() => load(String(route.params.id)))
watch(
  () => route.params.id,
  (id) => {
    stopAll()
    if (id) load(String(id))
  }
)
onBeforeUnmount(stopAll)

</script>

<template>
  <div class="page-wrap">
    <div v-if="error" class="card">
      <EmptyState icon="alert" :title="error">
        <router-link to="/submissions" class="btn btn-ghost btn-sm">返回评测记录</router-link>
      </EmptyState>
    </div>

    <template v-else-if="sub">
      <PageHeader title="提交详情" :tag="'#' + sub.id">
        <template #title-extra>
          <span class="badge" :class="badgeClass">{{ badgeText }}</span>
          <span class="chip chip-outline">{{ languageLabel(sub.language) }}</span>
        </template>
        <template #actions>
          <router-link :to="'/problems/' + sub.problemDisplayId" class="btn btn-primary btn-sm">回到题目</router-link>
          <button class="btn btn-ghost btn-sm" @click="router.back()">返回</button>
          <button
            v-if="auth.isAdmin"
            class="btn btn-ghost btn-sm"
            :disabled="rejudging"
            @click="rejudge"
          >{{ rejudging ? '已提交重测…' : '重测这一条' }}</button>
        </template>
      </PageHeader>

      <!-- 关联信息 -->
      <div class="flex flex-wrap items-center gap-x-2 gap-y-1 mb-4 meta">
        <router-link :to="'/problems/' + sub.problemDisplayId" class="link font-medium">
          {{ sub.problemDisplayId }} {{ sub.problemTitle }}
        </router-link>
        <span class="text-ink-300">·</span>
        <router-link
          :to="'/u/' + sub.username"
          class="hover:text-brand-700"
          :class="sub.authorCheat ? 'text-amber-800 font-medium' : ''"
        >{{ sub.nickname || sub.username }}</router-link>
        <UserTag :role="sub.authorRole" :cheat="sub.authorCheat" />
        <span class="text-ink-300">·</span>
        <span class="num">{{ fmtDate(sub.createdAt) }}</span>
        <span v-if="live" class="inline-flex items-center gap-1 text-ok-700">
          <span class="w-1.5 h-1.5 rounded-full bg-ok-600 animate-pulse"></span>实时推送
        </span>
      </div>

      <!-- 关键指标 -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 mb-4">
        <StatTile label="评测分数" :value="sub.score" tone="brand" icon="check" />
        <StatTile label="用时" :value="sub.timeUsedMs" unit="ms" icon="clock" />
        <StatTile label="内存" :value="fmtMemory(sub.memoryUsedKb)" icon="cpu" />
        <StatTile label="代码长度" :value="sub.codeLength" unit="B" icon="code" />
      </div>

      <!-- 排队 / 评测中 -->
      <div
        v-if="judging"
        class="card px-4 py-2.5 mb-4 flex flex-wrap items-center gap-x-4 gap-y-1 text-[12px]"
        :class="queued ? 'bg-accent-50/70 border-accent-200' : 'bg-brand-50/60 border-brand-200'"
      >
        <span class="font-medium" :class="queued ? 'text-accent-700' : 'text-brand-700'">{{ queued ? '排队中' : '评测中' }}</span>
        <span v-if="queued" class="text-accent-700">前面还有 {{ sub.queueAhead ?? 0 }} 条提交</span>
        <span v-else class="text-brand-700">正在跑测试点，每点出结果就冒出来</span>
        <span class="ml-auto text-ink-400">{{ live ? '实时推送' : '自动刷新中' }}</span>
      </div>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 左：评测信息 / 源代码 -->
        <div class="min-w-0 space-y-3">
          <div class="card overflow-hidden">
            <div class="flex items-center gap-1 px-3 border-b border-ink-100 overflow-x-auto">
              <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'info' }" @click="tab = 'info'">评测信息</button>
              <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'code' }" @click="tab = 'code'">源代码</button>
            </div>

            <template v-if="tab === 'info'">
              <div class="p-4">
                <div class="flex items-center justify-between gap-2 mb-3">
                  <span class="panel-title">测试点信息</span>
                  <span class="num text-[12px] text-ink-400">
                    {{ sub.cases.length }} / {{ sub.totalCases || sub.cases.length }} 点 · 得分 {{ sub.score }}
                  </span>
                </div>

                <div v-if="judging" class="pt-1">
                  <JudgeProgress :finished="sub.cases.length" :total="sub.totalCases" :verdict="sub.verdict" :status="sub.status" />
                </div>
                <div
                  v-if="stuck"
                  class="mt-3 rounded-xl border border-accent-200 bg-accent-50 px-3 py-2 text-[12px] text-accent-700"
                >
                  等了这么久还没出结果，可能是评测机卡住了：看后端窗口有没有报错，或点右上角「重测这一条」重跑。
                </div>

                <div v-if="sub.verdict === 'CE' && !sub.cases.length" class="py-6 text-center text-[13px] text-ink-400">
                  编译没过，测试点还没开始跑
                </div>
                <div v-else-if="sub.totalCases || sub.cases.length" class="pt-1">
                  <div
                    v-if="allAccepted"
                    class="mb-2.5 rounded-xl bg-brand-50 border border-brand-100 px-3 py-2 text-[12px] text-brand-700"
                  >
                    <span class="font-medium">全部 {{ sub.cases.length }} 个测试点通过</span>
                    <span class="ml-2 num text-ink-500">
                      总用时 {{ sub.timeUsedMs }} ms · 峰值内存 {{ fmtMemory(sub.memoryUsedKb) }}
                    </span>
                  </div>
                  <CaseTileGrid
                    :cases="shownCases"
                    :total-cases="judging ? sub.totalCases : shownCases.length"
                    :judging="judging"
                    :selected="selectedCase"
                    @select="(i) => (selectedCase = selectedCase === i ? null : i)"
                  />
                </div>
                <div v-else class="py-8 text-center text-[13px] text-ink-400">这道题还没有测试点结果</div>

                <CaseCompare
                  v-if="selectedCase != null && !judging && selectedIsFail"
                  :submission-id="sub.id"
                  :idx="selectedCase"
                />
                <div
                  v-else-if="selectedCase != null && !judging"
                  class="mt-3 rounded-xl border border-brand-100 bg-brand-50/60 px-3 py-2 text-[12px] text-brand-700"
                >
                  测试点 #{{ selectedCase }} 通过了，用时
                  {{ selectedCaseObj?.timeMs }} ms / {{ fmtMemory(selectedCaseObj?.memoryKb || 0) }}，通过的测试点不展开输入输出。
                </div>
              </div>
            </template>

            <template v-else>
              <div class="flex items-center justify-between gap-2 px-4 py-2.5 border-b border-ink-100">
                <span class="panel-title">源代码</span>
                <div v-if="!sub.codeHidden" class="flex items-center gap-3 text-[12px]">
                  <span class="num text-ink-400">{{ sub.codeLength }} B</span>
                  <button class="text-ink-500 hover:text-brand-700 transition-colors duration-150" @click="copyCode">
                    {{ copied ? '已复制' : '复制代码' }}
                  </button>
                </div>
              </div>
              <div v-if="sub.codeHidden" class="p-6">
                <div class="rounded-xl border border-ink-100 bg-ink-50/60 px-4 py-6 text-center">
                  <p class="text-[13px] font-medium text-ink-700">这道题你还没提交过，别人的代码先看不到</p>
                  <p class="mt-1.5 text-[12px] text-ink-500">提交过本题（任意一次提交）之后就能看到其他人的源代码；你自己的提交永远可见。</p>
                  <router-link :to="`/problems/${sub.problemDisplayId}`" class="btn btn-primary btn-sm mt-3">去题目页做这道题</router-link>
                </div>
              </div>
              <div v-else class="p-3">
                <CodeEditor :model-value="sub.sourceCode || ''" read-only height="440px" />
              </div>
            </template>
          </div>

          <!-- 编译错误 -->
          <div v-if="sub.verdict === 'CE' && sub.compileMessage" class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title text-err-700">编译错误</span>
            </div>
            <div class="bg-err-50/40 p-3">
              <div class="rounded-xl bg-white border border-err-100 overflow-auto max-h-80">
                <div
                  v-for="(ln, i) in sub.compileMessage.split('\n')"
                  :key="i"
                  class="flex text-[12px] leading-5 font-mono whitespace-pre"
                  :class="/error:|错误/.test(ln) ? 'bg-err-50 text-err-700' : /warning:/.test(ln) ? 'text-accent-700' : 'text-ink-600'"
                >
                  <span class="w-8 shrink-0 text-right pr-2 text-ink-300 select-none">{{ i + 1 }}</span>
                  <span class="pr-3">{{ ln || ' ' }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- 测试数据下载 -->
          <div v-if="tab === 'info'" class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title">测试数据下载</span>
            </div>
            <div class="p-4">
              <template v-if="downloadTarget">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="text-[13px] text-ink-600">
                    测试点 <b class="num">#{{ downloadTarget.index }}</b>：
                    <span class="text-err-700">{{ downloadTarget.verdict }}</span>
                    <span v-if="downloadTarget.diffHint" class="text-ink-500"> · {{ downloadTarget.diffHint }}</span>
                  </p>
                  <button class="btn btn-sm ml-auto" :disabled="downloading" @click="downloadFailCase">
                    {{ downloading ? '打包中…' : '下载数据' }}
                  </button>
                </div>
                <p class="mt-2 text-[12px] leading-5 text-ink-400">
                  只开放第一个未通过测试点的数据（<code class="bg-ink-100 px-1 rounded-md">.in</code> /
                  你的输出 <code class="bg-ink-100 px-1 rounded-md">.out</code> / 标准答案
                  <code class="bg-ink-100 px-1 rounded-md">.ans</code>）。
                </p>
              </template>
              <p v-else-if="accepted" class="text-[13px] text-ink-500">这道题全过了，没有需要下载的错误数据。</p>
              <p v-else class="text-[13px] text-ink-500">还没有可下载的失败测试点。</p>
            </div>
          </div>
        </div>

        <!-- 右：提交信息 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="提交信息">
            <router-link :to="'/u/' + sub.username" class="flex items-center gap-2">
              <span class="w-9 h-9 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[13px] font-semibold">
                {{ (sub.nickname || sub.username).slice(0, 1) }}
              </span>
              <span class="min-w-0">
                <span
                  class="text-[13px] truncate inline-flex items-center"
                  :class="sub.authorCheat ? 'text-amber-800 font-medium' : 'text-ink-800'"
                >
                  {{ sub.nickname || sub.username }}<UserTag :role="sub.authorRole" :cheat="sub.authorCheat" />
                </span>
                <span class="block num text-[12px] text-ink-400 truncate">@{{ sub.username }}</span>
              </span>
            </router-link>

            <dl class="mt-3 space-y-2 text-[12px]">
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">所属题目</dt>
                <dd class="min-w-0">
                  <router-link :to="'/problems/' + sub.problemDisplayId" class="link">
                    {{ sub.problemDisplayId }} {{ sub.problemTitle }}
                  </router-link>
                </dd>
              </div>
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">评测状态</dt>
                <dd class="font-medium" :class="judging ? 'text-brand-700' : accepted ? 'text-ok-700' : 'text-err-700'">
                  {{ judging ? badgeText : accepted ? 'Accepted' : 'Unaccepted' }}
                </dd>
              </div>
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">评测分数</dt>
                <dd class="num font-medium" :class="accepted ? 'text-ok-700' : 'text-err-700'">{{ sub.score }}</dd>
              </div>
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">提交时间</dt>
                <dd class="num text-ink-700">{{ fmtDate(sub.createdAt) }}</dd>
              </div>
              <div v-if="sub.judgedAt" class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">评测时间</dt>
                <dd class="num text-ink-700">{{ fmtDate(sub.judgedAt) }}</dd>
              </div>
            </dl>
          </SectionCard>

          <SectionCard title="逐点结果">
            <div class="space-y-1 text-[12px]">
              <div v-for="c in shownCases.slice(0, 8)" :key="c.index" class="flex items-baseline gap-2">
                <span class="w-7 shrink-0 num text-ink-400">#{{ c.index }}</span>
                <span class="w-10 shrink-0 font-medium" :class="c.verdict === 'AC' ? 'text-ok-700' : 'text-err-700'">{{ c.verdict }}</span>
                <span class="num text-ink-400">{{ c.timeMs }}ms / {{ fmtMemory(c.memoryKb) }}</span>
              </div>
              <p v-if="!shownCases.length" class="text-ink-400">暂无</p>
              <p v-if="shownCases.length > 8" class="num text-ink-400">…还有 {{ shownCases.length - 8 }} 点</p>
            </div>
          </SectionCard>
        </aside>
      </div>
    </template>

    <div v-else class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>
  </div>
</template>
