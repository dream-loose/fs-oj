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
  return sub.value?.verdict === 'CE' ? 'bg-slate-100 text-slate-600' : 'bg-rose-50 text-rose-600'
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
  <div class="px-4 lg:px-6 py-4">
    <div v-if="error" class="card card-pad text-center py-16">
      <p class="text-sm text-slate-500">{{ error }}</p>
      <router-link to="/submissions" class="btn btn-ghost btn-sm mt-4">返回评测记录</router-link>
    </div>

    <template v-else-if="sub">
      <!-- 记录头：状态色带 + 右侧四项指标 -->
      <div class="card overflow-hidden">
        <div
          class="h-1.5"
          :style="{ background: 'linear-gradient(90deg, rgb(var(--brand-700)), rgb(var(--brand-500)), rgb(var(--brand-300)))' }"
        ></div>
        <div class="p-4 lg:p-5">
          <div class="flex flex-wrap items-start gap-4">
            <div class="min-w-0">
              <h1 class="text-[17px] font-semibold text-ink-900 flex items-center gap-2 flex-wrap">
                <span class="font-mono text-ink-500">#{{ sub.id }}</span>
                <span>记录详情</span>
                <span
                  class="text-[12px] font-medium px-1.5 py-0.5 rounded-sm"
                  :class="badgeClass"
                >{{ badgeText }}</span>
              </h1>
              <p class="mt-1.5 text-[12.5px] text-ink-500">
                <router-link :to="`/problems/${sub.problemDisplayId}`" class="text-brand-700 hover:underline">
                  {{ sub.problemDisplayId }} {{ sub.problemTitle }}
                </router-link>
                <span class="mx-1.5 text-ink-300">·</span>
                <router-link :to="`/u/${sub.username}`" class="hover:text-brand-700" :class="sub.authorCheat ? 'text-amber-800 font-medium' : ''">{{ sub.nickname || sub.username }}</router-link><UserTag :role="sub.authorRole" :cheat="sub.authorCheat" />
                <span class="mx-1.5 text-ink-300">·</span>{{ fmtDate(sub.createdAt) }}
                <span v-if="live" class="ml-2 inline-flex items-center gap-1 text-emerald-600">
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>实时推送
                </span>
              </p>
            </div>

            <div class="ml-auto grid grid-cols-2 sm:grid-cols-4 gap-x-6 gap-y-2 text-right">
              <div>
                <p class="text-[11px] text-ink-400">编程语言</p>
                <p class="mt-0.5 text-[13px] font-medium text-ink-800">{{ languageLabel(sub.language) }}</p>
              </div>
              <div>
                <p class="text-[11px] text-ink-400">代码长度</p>
                <p class="mt-0.5 text-[13px] font-medium text-ink-800 tabular-nums">{{ sub.codeLength }} B</p>
              </div>
              <div>
                <p class="text-[11px] text-ink-400">用时</p>
                <p class="mt-0.5 text-[13px] font-medium text-ink-800 tabular-nums">{{ sub.timeUsedMs }}ms</p>
              </div>
              <div>
                <p class="text-[11px] text-ink-400">内存</p>
                <p class="mt-0.5 text-[13px] font-medium text-ink-800 tabular-nums">{{ fmtMemory(sub.memoryUsedKb) }}</p>
              </div>
            </div>
          </div>

          <div class="mt-3 flex items-center gap-1 border-b border-ink-200 -mb-px">
            <button
              class="px-3 py-2 text-[13px] border-b-2"
              :class="tab === 'info' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500 hover:text-ink-700'"
              @click="tab = 'info'"
            >评测信息</button>
            <button
              class="px-3 py-2 text-[13px] border-b-2"
              :class="tab === 'code' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500 hover:text-ink-700'"
              @click="tab = 'code'"
            >源代码</button>
          </div>
        </div>
      </div>

      <!-- 排队 / 评测中 -->
      <div
        v-if="judging"
        class="card px-4 py-2.5 mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs"
        :class="queued ? 'bg-amber-50/70 border-amber-100' : 'bg-brand-50/60 border-brand-100'"
      >
        <span class="font-medium" :class="queued ? 'text-amber-700' : 'text-brand-700'">{{ queued ? '排队中' : '评测中' }}</span>
        <span v-if="queued" class="text-amber-600">前面还有 {{ sub.queueAhead ?? 0 }} 条提交</span>
        <span v-else class="text-brand-600">正在跑测试点，每点出结果就冒出来</span>
        <span class="ml-auto text-ink-400">{{ live ? '实时推送' : '自动刷新中' }}</span>
      </div>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start mt-3">
        <!-- 左：评测信息 -->
        <div class="min-w-0">
          <template v-if="tab === 'info'">
            <section class="card overflow-hidden">
              <div class="panel-head">
                <span class="panel-title">测试点信息</span>
                <span class="text-[11px] text-ink-400 tabular-nums">
                  {{ sub.cases.length }} / {{ sub.totalCases || sub.cases.length }} 点 · 得分 {{ sub.score }}
                </span>
              </div>

              <div v-if="judging" class="px-4 pt-3">
                <JudgeProgress :finished="sub.cases.length" :total="sub.totalCases" :verdict="sub.verdict" :status="sub.status" />
              </div>
              <div v-if="stuck" class="mx-4 mt-3 rounded border border-amber-200 bg-amber-50 px-3 py-2 text-[12px] text-amber-700">
                等了这么久还没出结果，可能是评测机卡住了：看后端窗口有没有报错，或点右侧「重测这一条」重跑。
              </div>

              <div v-if="sub.verdict === 'CE' && !sub.cases.length" class="px-4 py-6 text-center text-[12.5px] text-ink-400">
                编译没过，测试点还没开始跑
              </div>
              <div v-else-if="sub.totalCases || sub.cases.length" class="p-3.5">
                <div v-if="allAccepted" class="mb-2.5 rounded-sm bg-brand-50 px-3 py-2 text-[12px] text-brand-700">
                  <span class="font-medium">全部 {{ sub.cases.length }} 个测试点通过</span>
                  <span class="ml-2 text-[11px] text-ink-500 tabular-nums">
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
                <p class="mt-2 text-[11px] text-ink-400">
                  <template v-if="judging">评测中会逐点填上结果，悬停看判定细节。</template>
                  <template v-else-if="failCases.length">
                    悬停看判定细节；点没通过的点，展开「输入 / 你的输出 / 标准答案」对比，通过的只显示判定与耗时。
                  </template>
                  <template v-else>悬停看判定细节。全过了，测试点数据不开放。</template>
                </p>
              </div>
              <div v-else class="p-8 text-center text-[12.5px] text-ink-400">这道题还没有测试点结果</div>

              <CaseCompare
                v-if="selectedCase != null && !judging && selectedIsFail"
                :submission-id="sub.id"
                :idx="selectedCase"
              />
              <div
                v-else-if="selectedCase != null && !judging"
                class="mx-4 mb-3.5 rounded-sm border border-brand-100 bg-brand-50/60 px-3 py-2 text-[12px] text-brand-700"
              >
                测试点 #{{ selectedCase }} 通过了，用时
                {{ selectedCaseObj?.timeMs }} ms / {{ fmtMemory(selectedCaseObj?.memoryKb || 0) }}，通过的测试点不展开输入输出。
              </div>
            </section>

            <!-- 编译错误 -->
            <section v-if="sub.verdict === 'CE' && sub.compileMessage" class="card overflow-hidden mt-3">
              <div class="panel-head">
                <span class="panel-title text-rose-600">编译错误</span>
                <span class="text-[11px] text-ink-400">改完重新提交就行</span>
              </div>
              <div class="bg-rose-50/40 p-3">
                <div class="rounded-sm bg-white border border-rose-100 overflow-auto max-h-80">
                  <div
                    v-for="(ln, i) in sub.compileMessage.split('\n')"
                    :key="i"
                    class="flex text-[11.5px] leading-5 font-mono whitespace-pre"
                    :class="/error:|错误/.test(ln) ? 'bg-rose-50 text-rose-700' : /warning:/.test(ln) ? 'text-amber-700' : 'text-ink-600'"
                  >
                    <span class="w-8 shrink-0 text-right pr-2 text-ink-300 select-none">{{ i + 1 }}</span>
                    <span class="pr-3">{{ ln || ' ' }}</span>
                  </div>
                </div>
              </div>
            </section>

            <!-- 测试数据下载：只给第一个没通过的点 -->
            <section class="card overflow-hidden mt-3">
              <div class="panel-head">
                <span class="panel-title">测试数据下载</span>
              </div>
              <div class="p-3.5">
                <template v-if="downloadTarget">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="text-[12.5px] text-ink-600">
                      测试点 <b class="font-mono">#{{ downloadTarget.index }}</b>：
                      <span class="text-rose-600">{{ downloadTarget.verdict }}</span>
                      <span v-if="downloadTarget.diffHint" class="text-ink-500"> · {{ downloadTarget.diffHint }}</span>
                    </p>
                    <button class="btn btn-sm ml-auto" :disabled="downloading" @click="downloadFailCase">
                      {{ downloading ? '打包中…' : '下载数据' }}
                    </button>
                  </div>
                  <p class="mt-2 text-[11px] leading-5 text-ink-400">
                    只开放本次提交中第一个未通过测试点的数据（<code class="bg-ink-100 px-1 rounded-sm">.in</code> /
                    你的输出 <code class="bg-ink-100 px-1 rounded-sm">.out</code> / 标准答案
                    <code class="bg-ink-100 px-1 rounded-sm">.ans</code>），够你在本地复现这一次错误。
                  </p>
                </template>
                <p v-else-if="accepted" class="text-[12.5px] text-ink-500">这道题全过了，没有需要下载的错误数据。</p>
                <p v-else class="text-[12.5px] text-ink-500">还没有可下载的失败测试点。</p>
              </div>
            </section>
          </template>

          <!-- 源代码 -->
          <section v-else class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title">源代码</span>
              <div class="flex items-center gap-3 text-[11.5px]">
                <span class="text-ink-400">{{ sub.codeLength }} B</span>
                <button class="text-ink-500 hover:text-brand-700" @click="copyCode">{{ copied ? '已复制' : '复制代码' }}</button>
              </div>
            </div>
            <div class="p-3">
              <CodeEditor :model-value="sub.sourceCode || ''" read-only height="440px" />
            </div>
          </section>
        </div>

        <!-- 右：提交信息 -->
        <aside class="space-y-3">
          <section class="card p-4">
            <router-link :to="`/u/${sub.username}`" class="flex items-center gap-2">
              <span class="w-8 h-8 rounded-sm bg-brand-50 text-brand-700 grid place-items-center text-[12px] font-semibold">
                {{ (sub.nickname || sub.username).slice(0, 1) }}
              </span>
              <span class="min-w-0">
                <span class="text-[13px] truncate inline-flex items-center" :class="sub.authorCheat ? 'text-amber-800 font-medium' : 'text-ink-800'">
                  {{ sub.nickname || sub.username }}<UserTag :role="sub.authorRole" :cheat="sub.authorCheat" />
                </span>
                <span class="block text-[11px] text-ink-400 truncate">@{{ sub.username }}</span>
              </span>
            </router-link>

            <dl class="mt-3 space-y-2 text-[12.5px]">
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">所属题目</dt>
                <dd class="min-w-0">
                  <router-link :to="`/problems/${sub.problemDisplayId}`" class="text-brand-700 hover:underline">
                    {{ sub.problemDisplayId }} {{ sub.problemTitle }}
                  </router-link>
                </dd>
              </div>
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">评测状态</dt>
                <dd class="font-medium" :class="judging ? 'text-sky-600' : accepted ? 'text-brand-700' : 'text-rose-600'">
                  {{ judging ? badgeText : accepted ? 'Accepted' : 'Unaccepted' }}
                </dd>
              </div>
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">评测分数</dt>
                <dd class="font-mono tabular-nums font-medium" :class="accepted ? 'text-brand-700' : 'text-rose-600'">{{ sub.score }}</dd>
              </div>
              <div class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">提交时间</dt>
                <dd class="text-ink-700">{{ fmtDate(sub.createdAt) }}</dd>
              </div>
              <div v-if="sub.judgedAt" class="flex items-baseline gap-2">
                <dt class="w-[64px] shrink-0 text-ink-400">评测时间</dt>
                <dd class="text-ink-700">{{ fmtDate(sub.judgedAt) }}</dd>
              </div>
            </dl>

            <div class="mt-3.5 flex items-center gap-2">
              <router-link :to="`/problems/${sub.problemDisplayId}`" class="btn btn-primary btn-sm flex-1 justify-center">回到题目</router-link>
              <button class="btn btn-ghost btn-sm" @click="router.back()">返回</button>
            </div>
            <button
              v-if="auth.isAdmin"
              class="btn btn-ghost btn-sm w-full justify-center mt-2"
              :disabled="rejudging"
              @click="rejudge"
            >{{ rejudging ? '已提交重测…' : '重测这一条' }}</button>
          </section>

          <section class="card p-3.5">
            <p class="text-[11px] text-ink-400 mb-1.5">逐点结果速览</p>
            <div class="space-y-1 text-[11.5px]">
              <div v-for="c in shownCases.slice(0, 8)" :key="c.index" class="flex items-baseline gap-2">
                <span class="w-7 shrink-0 text-ink-400 font-mono">#{{ c.index }}</span>
                <span class="w-10 shrink-0 font-medium" :class="c.verdict === 'AC' ? 'text-brand-700' : 'text-rose-600'">{{ c.verdict }}</span>
                <span class="text-ink-400 tabular-nums">{{ c.timeMs }}ms / {{ fmtMemory(c.memoryKb) }}</span>
              </div>
              <p v-if="!shownCases.length" class="text-ink-300">暂无</p>
              <p v-if="shownCases.length > 8" class="text-ink-400">…还有 {{ shownCases.length - 8 }} 点</p>
            </div>
          </section>
        </aside>
      </div>
    </template>

    <div v-else class="card card-pad text-center py-16 text-sm text-slate-400">加载中…</div>
  </div>
</template>
