<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ticketApi } from '@/api/ticket'
import { useUiStore } from '@/stores/ui'
import type { Ticket } from '@/types'
import { fmtDate } from '@/utils/format'

const ui = useUiStore()
const list = ref<Ticket[]>([])
const loading = ref(true)
const tab = ref<'all' | 'open' | 'done'>('all')
const expanded = ref<number | null>(null)

const KINDS = [
  { key: 'report', name: '举报违规', desc: '辱骂、抄袭、比赛作弊、灌水广告' },
  { key: 'appeal', name: '申诉', desc: '评测结果有误、被误封' },
  { key: 'suggestion', name: '建议与申请', desc: '功能建议、比赛或其他申请' }
] as const

const CATS: Record<string, { key: string; label: string }[]> = {
  report: [
    { key: 'abuse', label: '辱骂 / 人身攻击' },
    { key: 'plagiarism', label: '抄袭他人代码 / 题解' },
    { key: 'cheating', label: '比赛作弊' },
    { key: 'spam', label: '灌水 / 广告' },
    { key: 'other', label: '其他违规' }
  ],
  appeal: [
    { key: 'judge', label: '评测结果有误' },
    { key: 'ban', label: '封禁申诉' },
    { key: 'other', label: '其他申诉' }
  ],
  suggestion: [
    { key: 'feature', label: '功能建议' },
    { key: 'contest', label: '比赛相关申请' },
    { key: 'other', label: '其他' }
  ]
}

const kindName: Record<string, string> = { report: '举报', appeal: '申诉', suggestion: '建议/申请' }
const catName: Record<string, string> = {
  abuse: '辱骂/人身攻击',
  plagiarism: '抄袭',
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

async function load() {
  loading.value = true
  try {
    list.value = await ticketApi.mine()
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

const filtered = computed(() => {
  if (tab.value === 'open') return list.value.filter((t) => t.status === 'pending' || t.status === 'processing')
  if (tab.value === 'done')
    return list.value.filter((t) => t.status === 'resolved' || t.status === 'rejected' || t.status === 'withdrawn')
  return list.value
})
const openCount = computed(() => list.value.filter((t) => t.status === 'pending' || t.status === 'processing').length)

/* ---------- 提交弹窗 ---------- */
const show = ref(false)
const saving = ref(false)
const form = ref({ kind: 'report', category: 'abuse', title: '', content: '', targetType: '', targetLabel: '' })
const cats = computed(() => CATS[form.value.kind] || CATS.report)

function openDialog(kind: 'report' | 'appeal' | 'suggestion' = 'report') {
  form.value = { kind, category: CATS[kind][0].key, title: '', content: '', targetType: '', targetLabel: '' }
  show.value = true
}
function pickKind(k: string) {
  form.value.kind = k
  form.value.category = CATS[k][0].key
}
const targetPlaceholder = computed(() => {
  switch (form.value.targetType) {
    case 'user':
      return '对方的用户名或 UID，例如 FSOJ 或 000002'
    case 'problem':
      return '题目编号或 ID，例如 P1001'
    case 'submission':
      return '提交编号，例如 12345'
    case 'contest':
      return '比赛 ID 或名称'
  }
  return ''
})

async function submit() {
  if (saving.value) return
  if (form.value.title.trim().length < 4) return ui.toast('标题至少 4 个字', 'error')
  if (form.value.content.trim().length < 10) return ui.toast('情况说明至少 10 个字', 'error')
  saving.value = true
  try {
    await ticketApi.create({
      kind: form.value.kind,
      category: form.value.category,
      title: form.value.title.trim(),
      content: form.value.content.trim(),
      targetType: form.value.targetType,
      targetLabel: form.value.targetLabel.trim()
    })
    show.value = false
    ui.toast('已提交，管理员处理后会通知你', 'success')
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '提交失败', 'error')
  } finally {
    saving.value = false
  }
}

async function withdraw(t: Ticket) {
  if (!window.confirm(`撤回工单 #${t.id}？`)) return
  try {
    await ticketApi.close(t.id)
    ui.toast('已撤回')
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

const targetText = (t: Ticket) => {
  if (!t.targetType || !t.targetLabel) return ''
  const n: Record<string, string> = { user: '用户', problem: '题目', submission: '提交', contest: '比赛' }
  return `${n[t.targetType] || ''}：${t.targetLabel}`
}
const actionText: Record<string, string> = {
  base50: '题目练习记录清零',
  practice_zero: '练习情况清零',
  contest_zero: '比赛情况清零'
}
</script>

<template>
  <div class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">我的工单</h1>
        <p class="text-xs text-ink-500 mt-0.5">
          举报违规、申诉、提建议都在这里。管理员处理后会通过站内通知告诉你结果。
        </p>
      </div>
      <button class="btn btn-primary shrink-0" @click="openDialog('report')">提交工单</button>
    </div>

    <!-- 三种类型快捷入口 -->
    <div class="grid sm:grid-cols-3 gap-2.5">
      <button
        v-for="k in KINDS"
        :key="k.key"
        class="card card-pad text-left hover:border-brand-300 hover:bg-brand-50/30 transition"
        @click="openDialog(k.key)"
      >
        <div class="flex items-center gap-2">
          <span class="text-[13px] font-medium text-ink-800">{{ k.name }}</span>
          <span class="ml-auto text-ink-300 text-xs">＋</span>
        </div>
        <div class="text-xs text-ink-500 mt-1 leading-5">{{ k.desc }}</div>
      </button>
    </div>

    <div class="card">
      <div class="flex items-center gap-1 px-2 border-b border-ink-100">
        <div class="tab" :class="{ 'tab-active': tab === 'all' }" @click="tab = 'all'">全部 {{ list.length }}</div>
        <div class="tab" :class="{ 'tab-active': tab === 'open' }" @click="tab = 'open'">进行中 {{ openCount }}</div>
        <div class="tab" :class="{ 'tab-active': tab === 'done' }" @click="tab = 'done'">已结案 {{ list.length - openCount }}</div>
      </div>

      <div v-if="loading" class="p-8 text-center text-sm text-ink-400">加载中…</div>
      <div v-else-if="!filtered.length" class="p-10 text-center">
        <div class="text-sm text-ink-500">还没有工单</div>
        <div class="text-xs text-ink-400 mt-1">看到别人抄代码、骂人，或者有建议，都可以点上面的按钮提一单。</div>
      </div>

      <ul v-else class="divide-y divide-ink-100">
        <li v-for="t in filtered" :key="t.id" class="px-4 py-3 hover:bg-ink-50/40">
          <div class="flex items-start gap-2">
            <div class="min-w-0 flex-1 cursor-pointer" @click="expanded = expanded === t.id ? null : t.id">
              <div class="flex items-center gap-1.5 flex-wrap">
                <span class="chip bg-brand-50 text-brand-700">{{ kindName[t.kind] }}</span>
                <span class="chip">{{ catName[t.category] || t.category }}</span>
                <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border" :class="statusCls(t.status)">
                  {{ statusName[t.status] }}
                </span>
                <span class="text-[11px] text-ink-400">#{{ t.id }} · 发起人 {{ t.reporterName || '我' }} · {{ fmtDate(t.createdAt) }}</span>
                <span v-if="t.handlerName" class="text-[11px] text-brand-700">负责人 {{ t.handlerName }}</span>
              </div>
              <div class="text-[13.5px] font-medium text-ink-800 mt-1">{{ t.title }}</div>
              <div class="text-xs text-ink-500 mt-0.5 line-clamp-2">{{ t.content }}</div>
              <div v-if="t.reply && t.status !== 'withdrawn' && expanded !== t.id" class="text-xs mt-1.5">
                <span class="text-ink-400">管理员回复：</span>
                <span class="text-ink-700">{{ t.reply }}</span>
              </div>
            </div>
            <button
              v-if="t.status === 'pending'"
              class="btn btn-ghost btn-sm shrink-0"
              @click="withdraw(t)"
            >
              撤回
            </button>
          </div>

          <div v-if="expanded === t.id" class="mt-2.5 border-t border-dashed border-ink-200 pt-2.5 space-y-2">
            <div class="text-[13px] text-ink-700 whitespace-pre-wrap leading-6">{{ t.content }}</div>
            <div class="grid grid-cols-2 sm:grid-cols-3 gap-2 text-xs bg-ink-50/60 rounded p-2.5">
              <div><span class="text-ink-400">主题</span><div class="text-ink-700 mt-0.5">{{ t.title }}</div></div>
              <div><span class="text-ink-400">发起人</span><div class="text-ink-700 mt-0.5">{{ t.reporterName || '我' }}</div></div>
              <div><span class="text-ink-400">负责人</span><div class="mt-0.5" :class="t.handlerName ? 'text-brand-700' : 'text-ink-400'">{{ t.handlerName || '还没人承接' }}</div></div>
              <div class="sm:col-span-1"><span class="text-ink-400">关联对象</span><div class="text-ink-700 mt-0.5">{{ targetText(t) || '未指定' }}</div></div>
              <div><span class="text-ink-400">提交时间</span><div class="text-ink-700 mt-0.5">{{ fmtDate(t.createdAt) }}</div></div>
            </div>
            <div
              v-if="t.status === 'withdrawn'"
              class="rounded border p-2.5 text-[13px] bg-ink-50 border-ink-200 text-ink-500"
            >
              这张工单已撤回，管理员不会看到。
            </div>
            <div
              v-else-if="t.status === 'resolved' || t.status === 'rejected'"
              class="rounded border p-2.5 text-[13px]"
              :class="t.status === 'resolved' ? 'bg-brand-50/60 border-brand-200' : 'bg-rose-50/60 border-rose-200'"
            >
              <div class="text-xs mb-1" :class="t.status === 'resolved' ? 'text-brand-700' : 'text-rose-600'">
                {{ statusName[t.status] }} · {{ t.handlerName || '管理员' }} · {{ fmtDate(t.handledAt) }}
              </div>
              <div class="text-ink-700 whitespace-pre-wrap">{{ t.reply || '（无补充说明）' }}</div>
              <div v-if="t.creditAction" class="text-[11px] text-ink-500 mt-1">
                处理方式：{{ actionText[t.creditAction] }}
              </div>
            </div>
            <div v-else class="text-xs text-ink-400">
              {{ t.handlerName ? `管理员「${t.handlerName}」正在处理，处理完会通知你。` : '还没人承接，管理员接手后会通知你。' }}
            </div>
          </div>
        </li>
      </ul>
    </div>

    <!-- 提交弹窗 -->
    <div v-if="show" class="fixed inset-0 z-50 bg-black/30 flex items-center justify-center p-4 overflow-y-auto" @click.self="show = false">
      <div class="bg-white rounded-lg shadow-xl w-full max-w-lg max-h-[90vh] overflow-y-auto">
        <div class="px-4 h-11 flex items-center border-b border-ink-100">
          <span class="text-sm font-medium text-ink-800">提交工单</span>
          <button class="ml-auto text-ink-400 hover:text-ink-600" @click="show = false">✕</button>
        </div>
        <div class="p-4 space-y-3">
          <div>
            <div class="text-xs text-ink-500 mb-1.5">类型</div>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="k in KINDS"
                :key="k.key"
                class="h-9 rounded border text-[13px]"
                :class="form.kind === k.key ? 'border-brand-500 bg-brand-50 text-brand-700 font-medium' : 'border-ink-200 text-ink-600 hover:bg-ink-50'"
                @click="pickKind(k.key)"
              >
                {{ k.name }}
              </button>
            </div>
          </div>
          <div>
            <div class="text-xs text-ink-500 mb-1.5">分类</div>
            <select v-model="form.category" class="input w-full">
              <option v-for="c in cats" :key="c.key" :value="c.key">{{ c.label }}</option>
            </select>
          </div>
          <div>
            <div class="text-xs text-ink-500 mb-1.5">标题</div>
            <input v-model="form.title" class="input w-full" maxlength="60" placeholder="一句话说清楚，例如「用户 xxx 在讨论区骂人」" />
          </div>
          <div>
            <div class="text-xs text-ink-500 mb-1.5">情况说明</div>
            <textarea
              v-model="form.content"
              class="input w-full h-28 py-2 leading-6 resize-none"
              maxlength="2000"
              placeholder="时间、位置（题目/题解/提交/讨论）、具体发生了什么。发链接或编号会方便管理员核实。"
            ></textarea>
            <div class="text-[11px] text-ink-400 text-right mt-0.5">{{ form.content.length }} / 2000</div>
          </div>
          <div class="grid grid-cols-3 gap-2">
            <div>
              <div class="text-xs text-ink-500 mb-1.5">关联对象</div>
              <select v-model="form.targetType" class="input w-full">
                <option value="">不指定</option>
                <option value="user">用户</option>
                <option value="problem">题目</option>
                <option value="submission">提交</option>
                <option value="contest">比赛</option>
              </select>
            </div>
            <div class="col-span-2">
              <div class="text-xs text-ink-500 mb-1.5">对象标识（填了更好查）</div>
              <input
                v-model="form.targetLabel"
                class="input w-full"
                :disabled="!form.targetType"
                :placeholder="form.targetType ? targetPlaceholder : '先选一个关联对象'"
              />
            </div>
          </div>
          <div class="text-[11px] text-ink-400 leading-5">
            恶意举报、编造事实同样会被处理。举报内容只有管理员和你自己能看到。
          </div>
        </div>
        <div class="px-4 py-3 border-t border-ink-100 flex justify-end gap-2">
          <button class="btn btn-ghost" @click="show = false">取消</button>
          <button class="btn btn-primary" :disabled="saving" @click="submit">{{ saving ? '提交中…' : '提交' }}</button>
        </div>
      </div>
    </div>
  </div>
</template>
