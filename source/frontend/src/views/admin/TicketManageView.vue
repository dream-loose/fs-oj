<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { adminContestRequestApi } from '@/api/contestRequest'
import { adminTicketApi } from '@/api/ticket'
import { adminCreditApi } from '@/api/credit'
import { adminApi } from '@/api/admin'
import { formatUid } from '@/utils/format'
import AppIcon from '@/components/layout/AppIcon.vue'
import { useUiStore } from '@/stores/ui'
import type { ContestRequest, Ticket } from '@/types'
import { fmtDate } from '@/utils/format'

const ui = useUiStore()
const list = ref<Ticket[]>([])
const counts = ref<Record<string, number>>({})
const loading = ref(true)
const filter = ref<'pending' | 'processing' | 'resolved' | 'rejected' | ''>('pending')
const kindFilter = ref('')
const selectedId = ref<number | null>(null)

const selected = computed(() => list.value.find((t) => t.id === selectedId.value) || null)

const kindName: Record<string, string> = { report: '举报', appeal: '申诉', suggestion: '建议/申请' }
const catName: Record<string, string> = {
  abuse: '辱骂/人身攻击',
  plagiarism: '抄袭代码/题解',
  cheating: '比赛作弊',
  spam: '灌水/广告',
  judge: '评测有误',
  ban: '封禁申诉',
  feature: '功能建议',
  contest: '比赛申请',
  other: '其他'
}
const statusName: Record<string, string> = {
  pending: '待处理',
  processing: '处理中',
  resolved: '已处理',
  rejected: '已驳回',
  withdrawn: '已撤回'
}
function statusCls(s: string) {
  if (s === 'pending') return 'bg-amber-50 text-amber-700 border-amber-200'
  if (s === 'processing') return 'bg-sky-50 text-sky-700 border-sky-200'
  if (s === 'resolved') return 'bg-brand-50 text-brand-700 border-brand-200'
  if (s === 'withdrawn') return 'bg-ink-50 text-ink-400 border-ink-200'
  return 'bg-rose-50 text-rose-600 border-rose-200'
}

async function load(keep = true) {
  loading.value = true
  try {
    const res = await adminTicketApi.list({ status: filter.value, kind: kindFilter.value })
    list.value = res.list
    counts.value = res.counts || {}
    if (!keep || !selectedId.value || !list.value.some((t) => t.id === selectedId.value)) {
      const first = list.value[0] || null
      selectedId.value = first?.id ?? null
      if (first) pick(first)
    }
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}
onMounted(() => {
  load(false)
  loadCatCounts()
  loadRequests()
})
function switchFilter(f: typeof filter.value) {
  filter.value = f
  selectedId.value = null
  load(false)
}

/* ---------- 处理表单 ---------- */
const form = ref({ status: 'resolved', reply: '', creditAction: 'none', targetUsername: '' })
const saving = ref(false)

// 被处理人：用户名和 UID 都认，填的时候实时确认是谁，避免扣错人
const targetHit = ref<{ id: number; username: string; nickname: string } | null>(null)
const targetErr = ref('')
let lookupTimer: ReturnType<typeof setTimeout> | null = null
watch(
  () => form.value.targetUsername,
  (v) => {
    targetHit.value = null
    targetErr.value = ''
    if (lookupTimer) clearTimeout(lookupTimer)
    const ref0 = (v || '').trim().replace(/^@/, '')
    if (!ref0) return
    lookupTimer = setTimeout(async () => {
      try {
        const u = await adminApi.userLookup(ref0)
        if ((form.value.targetUsername || '').trim().replace(/^@/, '') === ref0) targetHit.value = u
      } catch {
        if ((form.value.targetUsername || '').trim().replace(/^@/, '') === ref0) targetErr.value = '没找到这个用户'
      }
    }, 220)
  }
)

function pick(t: Ticket) {
  selectedId.value = t.id
  form.value = {
    status: 'resolved',
    reply: '',
    creditAction: t.kind === 'report' ? suggestAction(t.category) : 'none',
    targetUsername: t.targetType === 'user' ? t.targetLabel : ''
  }
}
function suggestAction(cat: string) {
  if (cat === 'abuse') return 'base50'
  if (cat === 'plagiarism' || cat === 'cheating') return 'cheat_mark'
  return 'none'
}
function onSelect(t: Ticket) {
  if (selectedId.value === t.id) return
  pick(t)
}

const claiming = ref(false)
async function claim() {
  const t = selected.value
  if (!t || claiming.value) return
  claiming.value = true
  try {
    await adminTicketApi.claim(t.id)
    ui.toast('已承接，提交人已收到通知', 'success')
    await load(true)
  } catch (e: any) {
    ui.toast(e?.message || '承接失败', 'error')
  } finally {
    claiming.value = false
  }
}

async function submit() {
  const t = selected.value
  if (!t || saving.value) return
  if (form.value.status === 'rejected' && !form.value.reply.trim()) {
    return ui.toast('驳回要写一句理由', 'error')
  }
  if (form.value.creditAction !== 'none' && !form.value.targetUsername.trim()) {
    return ui.toast('请填写被处理人的用户名或 UID', 'error')
  }
  if (form.value.creditAction !== 'none' && targetErr.value) {
    return ui.toast('被处理人没找到，检查一下用户名或 UID', 'error')
  }
  saving.value = true
  try {
    await adminTicketApi.handle(t.id, {
      status: form.value.status,
      reply: form.value.reply.trim(),
      creditAction: form.value.creditAction,
      targetUsername: form.value.targetUsername.trim()
    })
    ui.toast('已处理，提交人会收到通知', 'success')
    await load(true)
  } catch (e: any) {
    ui.toast(e?.message || '处理失败', 'error')
  } finally {
    saving.value = false
  }
}

const targetText = (t: Ticket) => {
  if (!t.targetType || !t.targetLabel) return '未指定'
  const n: Record<string, string> = { user: '用户', problem: '题目', submission: '提交', contest: '比赛' }
  return `${n[t.targetType] || ''}：${t.targetLabel}`
}
const actionText: Record<string, string> = {
  base50: '基础信用 −50',
  cheat_mark: '处以棕名（基础信用 −50 + 作弊者牌子）'
}
/* ---------- 工单大厅：分类（独立系统，题解审核不在这里） ---------- */
type HallKey = 'all' | 'contest' | 'report' | 'appeal' | 'suggestion'
const hall = ref<HallKey>('all')
const catCounts = ref<Record<string, number>>({})

const requests = ref<ContestRequest[]>([])
const reqLoading = ref(false)
const reqFilter = ref<'pending' | 'approved' | 'rejected' | ''>('pending')
const contestPending = computed(() => requests.value.filter((r) => r.status === 'pending').length)
const reqList = computed(() => (reqFilter.value ? requests.value.filter((r) => r.status === reqFilter.value) : requests.value))

const halls = computed(() => [
  { key: 'all' as HallKey, label: '全部工单', desc: '所有类别的处理队列', icon: 'mail', count: 0 },
  { key: 'contest' as HallKey, label: '比赛审核', desc: '公开 Rated 赛申请', icon: 'trophy', count: contestPending.value },
  { key: 'report' as HallKey, label: '举报核实', desc: '辱骂 / 抄袭 / 作弊', icon: 'shield', count: catCounts.value.report || 0 },
  { key: 'appeal' as HallKey, label: '申诉', desc: '评测 / 封禁申诉', icon: 'chat', count: catCounts.value.appeal || 0 },
  { key: 'suggestion' as HallKey, label: '建议反馈', desc: '功能建议 / 其他申请', icon: 'bell', count: catCounts.value.suggestion || 0 }
])

async function loadCatCounts() {
  try {
    const [r, a, s] = await Promise.all([
      adminTicketApi.list({ status: 'pending', kind: 'report' }),
      adminTicketApi.list({ status: 'pending', kind: 'appeal' }),
      adminTicketApi.list({ status: 'pending', kind: 'suggestion' })
    ])
    catCounts.value = {
      report: r.counts?.pending || 0,
      appeal: a.counts?.pending || 0,
      suggestion: s.counts?.pending || 0
    }
  } catch {
    /* 计数拿不到就算了，不影响列表 */
  }
}

async function loadRequests() {
  reqLoading.value = true
  try {
    requests.value = await adminContestRequestApi.list('')
  } catch (e: any) {
    ui.toast(e?.message || '比赛审核列表加载失败', 'error')
  } finally {
    reqLoading.value = false
  }
}

function switchHall(h: HallKey) {
  hall.value = h
  if (h === 'contest') {
    loadRequests()
    return
  }
  kindFilter.value = h === 'all' ? '' : h
  selectedId.value = null
  load(false)
}

/* 比赛审核弹窗 */
const reqDialog = ref<ContestRequest | null>(null)
const reqApprove = ref(true)
const reqRated = ref(true)
const reqDiv = ref(3)
const reqNote = ref('')
const reqSaving = ref(false)

function openReq(r: ContestRequest) {
  reqDialog.value = r
  reqApprove.value = true
  reqRated.value = true
  reqDiv.value = r.div || 3
  reqNote.value = ''
}

async function submitReq() {
  const r = reqDialog.value
  if (!r || reqSaving.value) return
  reqSaving.value = true
  try {
    await adminContestRequestApi.review(r.id, {
      approve: reqApprove.value,
      rated: reqApprove.value ? reqRated.value : false,
      div: reqDiv.value,
      note: reqNote.value.trim()
    })
    ui.toast(reqApprove.value ? '已通过，全站用户会收到开赛通知' : '已驳回', 'success')
    reqDialog.value = null
    await loadRequests()
    await loadCatCounts()
  } catch (e: any) {
    ui.toast(e?.message || '审核失败', 'error')
  } finally {
    reqSaving.value = false
  }
}

const reqStatusText: Record<string, string> = { pending: '待审核', approved: '已通过', rejected: '已驳回' }

/* 授予成就：咕值唯一的加分入口（扣分在举报核实时产生） */
const achOpen = ref(false)
const ach = ref({ username: '', title: '', score: 8 })
const achSaving = ref(false)
function openAchievement() {
  ach.value = { username: '', title: '', score: 8 }
  achOpen.value = true
}
async function submitAchievement() {
  if (achSaving.value) return
  const username = ach.value.username.trim().replace(/^@/, '')
  if (!username) return ui.toast('填写用户名字', 'error')
  if (ach.value.title.trim().length < 2) return ui.toast('成就名称至少 2 个字', 'error')
  const score = Number(ach.value.score)
  if (!(score >= 1 && score <= 20)) return ui.toast('分值 1~20', 'error')
  achSaving.value = true
  try {
    await adminCreditApi.grantAchievement({ username, title: ach.value.title.trim(), score })
    ui.toast(`已授予 @${username} 成就 ${score} 分`, 'success')
    achOpen.value = false
  } catch (e: any) {
    ui.toast(e?.message || '授予失败', 'error')
  } finally {
    achSaving.value = false
  }
}

const tabs = [
  { key: 'pending', label: '待处理' },
  { key: 'processing', label: '处理中' },
  { key: 'resolved', label: '已处理' },
  { key: 'rejected', label: '已驳回' },
  { key: '', label: '全部' }
] as const
</script>

<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">工单大厅</h1>
        <p class="text-xs text-ink-500 mt-0.5">
          独立工单系统：比赛审核 / 举报核实 / 申诉 / 建议反馈。题解审核在「题解审核」单独处理，不在这里。
        </p>
      </div>
      <div class="flex items-center gap-3">
        <button class="btn btn-ghost btn-sm" @click="openAchievement">
          <AppIcon name="trophy" size="w-3.5 h-3.5 mr-1" />授予成就
        </button>
        <span class="text-xs text-ink-500">待处理</span>
        <span class="text-lg font-semibold text-amber-600 leading-none">{{ counts.pending || 0 }}</span>
      </div>
    </div>

    <!-- 工单大厅分类 -->
    <div class="grid grid-cols-2 md:grid-cols-5 gap-2">
      <button
        v-for="h in halls"
        :key="h.key"
        class="card text-left px-3 py-2.5 transition"
        :class="hall === h.key ? '!border-brand-400 bg-brand-50/40' : 'hover:border-ink-300'"
        @click="switchHall(h.key)"
      >
        <div class="flex items-center gap-1.5">
          <AppIcon :name="h.icon" size="w-3.5 h-3.5" :class="hall === h.key ? 'text-brand-700' : 'text-ink-400'" />
          <span class="text-[13px] font-medium truncate" :class="hall === h.key ? 'text-brand-700' : 'text-ink-800'">{{ h.label }}</span>
          <span v-if="h.count" class="ml-auto shrink-0 text-[11px] px-1.5 rounded-full bg-amber-100 text-amber-700">{{ h.count }}</span>
        </div>
        <p class="text-[11px] text-ink-400 mt-0.5 truncate">{{ h.desc }}</p>
      </button>
    </div>

    <div v-if="hall !== 'contest'" class="flex items-center gap-2 flex-wrap">
      <div class="card flex items-center gap-1 px-2 py-0">
        <div
          v-for="t in tabs"
          :key="t.key"
          class="tab"
          :class="{ 'tab-active': filter === t.key }"
          @click="switchFilter(t.key as any)"
        >
          {{ t.label }}
          <span v-if="t.key && counts[t.key]" class="text-[11px] text-ink-400 ml-0.5">{{ counts[t.key] }}</span>
        </div>
      </div>
      <select v-model="kindFilter" class="input" @change="switchFilter(filter)">
        <option value="">全部类型</option>
        <option value="report">举报</option>
        <option value="appeal">申诉</option>
        <option value="suggestion">建议/申请</option>
      </select>
    </div>

    <div v-if="hall !== 'contest'" class="grid grid-cols-1 lg:grid-cols-[minmax(0,1fr)_420px] gap-3 items-start">
      <!-- 列表 -->
      <div class="card overflow-hidden">
        <div v-if="loading" class="p-8 text-center text-sm text-ink-400">加载中…</div>
        <div v-else-if="!list.length" class="p-10 text-center text-sm text-ink-400">这个筛选下没有工单</div>
        <ul v-else class="divide-y divide-ink-100">
          <li
            v-for="t in list"
            :key="t.id"
            class="px-3.5 py-2.5 cursor-pointer border-l-[3px] transition-colors"
            :class="selectedId === t.id ? 'bg-brand-50/60 border-l-brand-600' : 'border-l-transparent hover:bg-ink-50/60'"
            @click="onSelect(t)"
          >
            <div class="flex items-center gap-1.5 flex-wrap">
              <span class="chip bg-brand-50 text-brand-700">{{ kindName[t.kind] }}</span>
              <span class="chip">{{ catName[t.category] || t.category }}</span>
              <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border" :class="statusCls(t.status)">
                {{ statusName[t.status] }}
              </span>
              <span class="ml-auto text-[11px] text-ink-400">#{{ t.id }}</span>
            </div>
            <div class="text-[13px] text-ink-800 mt-1 font-medium truncate">{{ t.title }}</div>
            <div class="text-[11px] text-ink-400 mt-0.5 flex items-center gap-1.5 flex-wrap">
              <span>发起人 {{ t.reporterName || '用户' }}</span>
              <span>·</span>
              <span>{{ fmtDate(t.createdAt) }}</span>
              <span>·</span>
              <span>{{ targetText(t) }}</span>
              <span class="ml-auto" :class="t.handlerName ? 'text-brand-700' : 'text-amber-600'">
                {{ t.handlerName ? '负责人 ' + t.handlerName : '待承接' }}
              </span>
            </div>
          </li>
        </ul>
      </div>

      <!-- 详情 / 处理 -->
      <div class="card">
        <div v-if="!selected" class="p-10 text-center text-sm text-ink-400">左边选一张工单</div>
        <template v-else>
          <div class="px-4 py-3 border-b border-ink-100">
            <div class="flex items-center gap-1.5 flex-wrap">
              <span class="chip bg-brand-50 text-brand-700">{{ kindName[selected.kind] }}</span>
              <span class="chip">{{ catName[selected.category] || selected.category }}</span>
              <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border" :class="statusCls(selected.status)">
                {{ statusName[selected.status] }}
              </span>
            </div>
            <div class="text-[14px] font-medium text-ink-900 mt-1.5">{{ selected.title }}</div>
            <div class="text-[11px] text-ink-400 mt-1">
              #{{ selected.id }} · 发起人 {{ selected.reporterName }} · {{ fmtDate(selected.createdAt) }}
            </div>
            <div class="mt-2 text-[11px]">
              <span class="text-ink-400">负责人：</span>
              <span v-if="selected.handlerName" class="text-brand-700 font-medium">{{ selected.handlerName }}</span>
              <span v-else class="text-amber-600">还没有人承接</span>
            </div>
          </div>

          <div class="p-4 space-y-3">
            <div class="text-[13px] text-ink-700 whitespace-pre-wrap leading-6 bg-ink-50/70 rounded p-2.5">
              {{ selected.content }}
            </div>
            <div class="text-xs text-ink-500">关联对象 · {{ targetText(selected) }}</div>

            <div v-if="selected.status === 'withdrawn'" class="text-xs text-ink-400">提交人已撤回这张工单。</div>
            <div
              v-else-if="selected.status === 'resolved' || selected.status === 'rejected'"
              class="rounded border p-2.5 text-[13px]"
              :class="selected.status === 'resolved' ? 'bg-brand-50/60 border-brand-200' : 'bg-rose-50/60 border-rose-200'"
            >
              <div class="text-xs mb-1 text-ink-500">
                由 {{ selected.handlerName || '管理员' }} 处理于 {{ fmtDate(selected.handledAt) }}
              </div>
              <div class="text-ink-700 whitespace-pre-wrap">{{ selected.reply || '（无补充说明）' }}</div>
              <div v-if="selected.creditAction" class="text-[11px] text-ink-500 mt-1">
                咕值处理：{{ actionText[selected.creditAction] }}
              </div>
            </div>
            <div v-else-if="selected.status === 'processing'" class="text-xs text-sky-700 bg-sky-50 border border-sky-200 rounded p-2">
              已标记处理中{{ selected.reply ? '：' + selected.reply : '' }}
            </div>

            <template v-if="selected.status === 'pending' || selected.status === 'processing'">
              <div
                v-if="!selected.handlerName"
                class="flex items-center gap-2 rounded border border-amber-200 bg-amber-50 px-2.5 py-2"
              >
                <span class="text-xs text-amber-700">这张单还没人负责</span>
                <button class="btn btn-primary btn-sm ml-auto" :disabled="claiming" @click="claim">
                  {{ claiming ? '承接中…' : '承接此单' }}
                </button>
              </div>
              <div v-else class="text-xs text-brand-700 bg-brand-50/70 border border-brand-200 rounded px-2.5 py-1.5">
                由 {{ selected.handlerName }} 负责这张单，提交人已经收到通知。
              </div>
              <div class="border-t border-ink-100 pt-3 space-y-3">
                <div>
                  <div class="text-xs text-ink-500 mb-1.5">处理结果</div>
                  <div class="grid grid-cols-3 gap-2">
                    <button
                      class="h-8 rounded border text-[13px]"
                      :class="form.status === 'resolved' ? 'border-brand-500 bg-brand-50 text-brand-700 font-medium' : 'border-ink-200 text-ink-600'"
                      @click="form.status = 'resolved'"
                    >
                      核实处理
                    </button>
                    <button
                      class="h-8 rounded border text-[13px]"
                      :class="form.status === 'processing' ? 'border-sky-400 bg-sky-50 text-sky-700 font-medium' : 'border-ink-200 text-ink-600'"
                      @click="form.status = 'processing'"
                    >
                      处理中
                    </button>
                    <button
                      class="h-8 rounded border text-[13px]"
                      :class="form.status === 'rejected' ? 'border-rose-400 bg-rose-50 text-rose-600 font-medium' : 'border-ink-200 text-ink-600'"
                      @click="form.status = 'rejected'"
                    >
                      驳回
                    </button>
                  </div>
                </div>

                <div v-if="selected.kind === 'report' && form.status === 'resolved'">
                  <div class="text-xs text-ink-500 mb-1.5">咕值处理（可选，同一工单只记一次）</div>
                  <select v-model="form.creditAction" class="input w-full">
                    <option value="none">不扣咕值，只给结论</option>
                    <option value="base50">基础信用 −50（辱骂、恶意刷屏等单次违规）</option>
                    <option value="cheat_mark">处以棕名（抄袭/比赛作弊等学术不端：信用 −50 + 名字后挂「作弊者」）</option>
                  </select>
                  <div v-if="form.creditAction !== 'none'" class="mt-2">
                    <div class="text-xs text-ink-500 mb-1.5">被处理的人（用户名或 UID）</div>
                    <input v-model="form.targetUsername" class="input w-full" placeholder="例如 FSOJ 或 000002" />
                    <div v-if="targetHit" class="text-[11px] text-brand-700 mt-1">
                      将处理：{{ targetHit.nickname }}（@{{ targetHit.username }}，UID {{ formatUid(targetHit.id) }}）
                    </div>
                    <div v-else-if="targetErr" class="text-[11px] text-rose-600 mt-1">{{ targetErr }}</div>
                    <div v-else-if="selected.targetType === 'user'" class="text-[11px] text-ink-400 mt-1">
                      工单里填的就是 {{ selected.targetLabel }}，确认是这个号再提交。
                    </div>
                  </div>
                </div>

                <div>
                  <div class="text-xs text-ink-500 mb-1.5">回复提交人{{ form.status === 'rejected' ? '（驳回必填）' : '' }}</div>
                  <textarea
                    v-model="form.reply"
                    class="input w-full h-24 py-2 leading-6 resize-none"
                    maxlength="600"
                    placeholder="写清楚核实结论，例如「已核实第 3 段代码与 xxx 提交一致，按抄袭处理」。"
                  ></textarea>
                </div>

                <div class="flex justify-end">
                  <button class="btn btn-primary" :disabled="saving" @click="submit">
                    {{ saving ? '提交中…' : '提交处理' }}
                  </button>
                </div>
              </div>
            </template>
            <div v-else class="text-xs text-ink-400">这张工单已经结案，不能再改。</div>
          </div>
        </template>
      </div>
    </div>

    <!-- 比赛审核（聚合在工单大厅里，题解审核不在此） -->
    <div v-else class="card overflow-hidden">
      <div class="panel-head">
        <span class="panel-title">比赛审核 · 公开 Rated 赛申请</span>
        <div class="flex items-center gap-1">
          <div
            v-for="t in [{ key: 'pending', label: '待审核' }, { key: 'approved', label: '已通过' }, { key: 'rejected', label: '已驳回' }, { key: '', label: '全部' }]"
            :key="t.key"
            class="tab"
            :class="{ 'tab-active': reqFilter === t.key }"
            @click="reqFilter = t.key as any"
          >
            {{ t.label }}
          </div>
          <router-link to="/admin/contest-requests" class="text-[12px] text-brand-700 hover:underline ml-2">完整页面 →</router-link>
        </div>
      </div>
      <div v-if="reqLoading" class="p-8 text-center text-sm text-ink-400">加载中…</div>
      <div v-else-if="!reqList.length" class="p-10 text-center text-sm text-ink-400">这个筛选下没有比赛审核单</div>
      <ul v-else class="divide-y divide-ink-100">
        <li v-for="r in reqList" :key="r.id" class="px-4 py-3">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="chip" :class="r.status === 'pending' ? '!bg-amber-50 !text-amber-700' : r.status === 'approved' ? '!bg-brand-50 !text-brand-700' : '!bg-rose-50 !text-rose-600'">
              {{ reqStatusText[r.status] }}
            </span>
            <span class="chip">Div.{{ r.div }}</span>
            <span class="text-[13px] font-medium text-ink-800 truncate">{{ r.contestTitle || '比赛 #' + r.contestId }}</span>
            <span class="ml-auto text-[11px] text-ink-400">#{{ r.id }} · {{ fmtDate(r.createdAt) }}</span>
          </div>
          <div class="mt-1 text-[11.5px] text-ink-500 flex items-center gap-2 flex-wrap">
            <span>团队 {{ r.teamName }}</span>
            <span>·</span>
            <span>申请人 {{ r.applicantName }}</span>
            <span>·</span>
            <span>{{ r.rule }} · {{ r.problemCount }} 题</span>
            <span>·</span>
            <span>{{ fmtDate(r.startTime) }} → {{ fmtDate(r.endTime) }}</span>
          </div>
          <p v-if="r.note" class="mt-1.5 text-[12px] text-ink-600 whitespace-pre-wrap">{{ r.note }}</p>
          <p v-if="r.reviewNote" class="mt-1 text-[11px] text-ink-400">审核备注：{{ r.reviewNote }}</p>
          <div class="mt-2 flex justify-end">
            <button v-if="r.status === 'pending'" class="btn btn-primary btn-sm" @click="openReq(r)">审核</button>
            <span v-else class="text-[11px] text-ink-400">审核人 {{ r.reviewerName || '—' }}</span>
          </div>
        </li>
      </ul>
    </div>

    <!-- 比赛审核弹窗 -->
    <div v-if="reqDialog" class="fixed inset-0 z-50 bg-black/30 grid place-items-center px-4" @click.self="reqDialog = null">
      <div class="card w-full max-w-md">
        <div class="panel-head">
          <span class="panel-title">审核比赛申请 #{{ reqDialog.id }}</span>
          <button class="text-ink-400 hover:text-ink-700" @click="reqDialog = null">✕</button>
        </div>
        <div class="p-4 space-y-3 text-[13px]">
          <p class="text-ink-700">{{ reqDialog.contestTitle || '比赛 #' + reqDialog.contestId }} · {{ reqDialog.teamName }}</p>
          <div class="grid grid-cols-2 gap-2">
            <button
              class="h-8 rounded border text-[13px]"
              :class="reqApprove ? 'border-brand-500 bg-brand-50 text-brand-700 font-medium' : 'border-ink-200 text-ink-600'"
              @click="reqApprove = true"
            >
              通过
            </button>
            <button
              class="h-8 rounded border text-[13px]"
              :class="!reqApprove ? 'border-rose-400 bg-rose-50 text-rose-600 font-medium' : 'border-ink-200 text-ink-600'"
              @click="reqApprove = false"
            >
              驳回
            </button>
          </div>
          <template v-if="reqApprove">
            <label class="flex items-center gap-2 text-ink-700">
              <input v-model="reqRated" type="checkbox" class="accent-brand-600" />
              本场计入等级分（Rated）
            </label>
            <div>
              <div class="text-xs text-ink-500 mb-1.5">难度评级</div>
              <select v-model.number="reqDiv" class="input w-full">
                <option :value="1">Div.1</option>
                <option :value="2">Div.2</option>
                <option :value="3">Div.3</option>
                <option :value="4">Div.4</option>
              </select>
            </div>
          </template>
          <div>
            <div class="text-xs text-ink-500 mb-1.5">审核意见{{ reqApprove ? '（可选）' : '（驳回必填）' }}</div>
            <textarea v-model="reqNote" class="input w-full h-20 py-2 leading-6 resize-none" maxlength="400" placeholder="例如：题量与难度符合 Div.3 规范，同意计入 rating。"></textarea>
          </div>
          <div class="flex justify-end gap-2">
            <button class="btn btn-ghost" @click="reqDialog = null">取消</button>
            <button class="btn btn-primary" :disabled="reqSaving" @click="submitReq">
              {{ reqSaving ? '提交中…' : reqApprove ? '通过并发布' : '驳回' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>

    <!-- 授予成就 -->
    <div v-if="achOpen" class="fixed inset-0 z-50 bg-black/30 grid place-items-center px-4" @click.self="achOpen = false">
      <div class="w-full max-w-md rounded-xl bg-white shadow-xl p-5 space-y-3.5">
        <div class="flex items-center justify-between">
          <span class="panel-title">授予成就</span>
          <button class="text-ink-400 hover:text-ink-700" @click="achOpen = false">✕</button>
        </div>
        <p class="text-[11.5px] text-ink-500 leading-5">
          咕值里的「获得成就」只能在这里加：写清成就名，单项 1~20 分，用户会收到通知，明细里留痕。
          扣分请走「举报核实」，题解加分在题解审核里自动产生。
        </p>
        <div>
          <div class="text-xs text-ink-500 mb-1.5">用户名</div>
          <input v-model="ach.username" class="input w-full" placeholder="例如 demo" maxlength="32" />
        </div>
        <div>
          <div class="text-xs text-ink-500 mb-1.5">成就名称</div>
          <input v-model="ach.title" class="input w-full" placeholder="例如 连续 30 天打卡 / 新生赛 AK" maxlength="40" />
        </div>
        <div>
          <div class="text-xs text-ink-500 mb-1.5">加分（1~20）</div>
          <input v-model.number="ach.score" type="number" min="1" max="20" class="input w-28" />
        </div>
        <div class="flex justify-end gap-2">
          <button class="btn btn-ghost" @click="achOpen = false">取消</button>
          <button class="btn btn-primary" :disabled="achSaving" @click="submitAchievement">
            {{ achSaving ? '提交中…' : '授予' }}
          </button>
        </div>
      </div>
    </div>
</template>