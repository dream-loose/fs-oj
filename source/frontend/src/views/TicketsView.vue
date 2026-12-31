<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ticketApi } from '@/api/ticket'
import { useUiStore } from '@/stores/ui'
import type { Ticket } from '@/types'
import { fmtDate } from '@/utils/format'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

const ui = useUiStore()
const list = ref<Ticket[]>([])
const loading = ref(true)
const tab = ref<'all' | 'open' | 'done'>('all')
const expanded = ref<number | null>(null)

const KINDS = [
  { key: 'report', name: '举报违规', desc: '辱骂、抄袭、比赛作弊、灌水广告', icon: 'flag', tone: 'text-rose-600 bg-rose-50 ring-rose-100' },
  { key: 'appeal', name: '申诉', desc: '封禁、处理结果有异议', icon: 'key', tone: 'text-amber-700 bg-amber-50 ring-amber-100' },
  { key: 'suggestion', name: '建议与申请', desc: '功能建议、其他申请', icon: 'chat', tone: 'text-sky-700 bg-sky-50 ring-sky-100' }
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
    { key: 'ban', label: '封禁申诉' },
    { key: 'other', label: '其他申诉' }
  ],
  suggestion: [
    { key: 'feature', label: '功能建议' },
    { key: 'quota', label: '上传额度申请' },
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
  quota: '上传额度申请',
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
  if (s === 'pending') return 'badge-amber'
  if (s === 'processing') return 'badge-blue'
  if (s === 'resolved') return 'badge-green'
  if (s === 'withdrawn') return 'badge-gray'
  return 'badge-red'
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
      return '题目编号或 ID，例如 P10001'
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
  <div class="page-wrap">
    <div class="page-head">
      <div>
        <h1 class="page-title">我的工单</h1>
        <p class="page-subtitle">举报违规、申诉、提建议都在这里，管理员处理后会发站内通知</p>
      </div>
      <button class="btn btn-primary" @click="openDialog('report')">
        <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
        提交工单
      </button>
    </div>

    <div class="mt-4 grid sm:grid-cols-3 gap-2.5">
      <button
        v-for="k in KINDS"
        :key="k.key"
        class="card card-hover p-3.5 text-left flex items-start gap-3"
        @click="openDialog(k.key)"
      >
        <span class="w-8 h-8 shrink-0 rounded-[5px] grid place-items-center ring-1" :class="k.tone">
          <AppIcon :name="k.icon" size="w-4 h-4" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="flex items-center gap-1.5">
            <span class="item-title">{{ k.name }}</span>
            <AppIcon name="plus" size="w-3 h-3" class="ml-auto text-ink-300" />
          </span>
          <span class="mt-0.5 block text-[12px] leading-5 text-ink-500 truncate">{{ k.desc }}</span>
        </span>
      </button>
    </div>

    <div class="card mt-3 overflow-hidden">
      <div class="flex items-center gap-1 px-2 border-b border-ink-100">
        <button class="tab" :class="{ 'tab-active': tab === 'all' }" @click="tab = 'all'">
          全部 <span class="ml-1 text-[11px] text-ink-400 tabular-nums">{{ list.length }}</span>
        </button>
        <button class="tab" :class="{ 'tab-active': tab === 'open' }" @click="tab = 'open'">
          进行中 <span class="ml-1 text-[11px] text-ink-400 tabular-nums">{{ openCount }}</span>
        </button>
        <button class="tab" :class="{ 'tab-active': tab === 'done' }" @click="tab = 'done'">
          已结案 <span class="ml-1 text-[11px] text-ink-400 tabular-nums">{{ list.length - openCount }}</span>
        </button>
      </div>

      <p v-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>

      <EmptyState
        v-else-if="!filtered.length"
        icon="mail"
        :title="list.length ? '这个状态下没有工单' : '还没有工单'"
        :desc="list.length ? '' : '看到别人抄代码、骂人，或者有建议，都可以在上面提一单'"
      >
        <button v-if="!list.length" class="btn btn-ghost btn-sm" @click="openDialog('report')">提交第一张工单</button>
      </EmptyState>

      <ul v-else class="divide-y divide-ink-100">
        <li v-for="t in filtered" :key="t.id" class="px-4 py-3.5 hover:bg-ink-50/50 transition-colors">
          <div class="flex items-start gap-3">
            <div class="min-w-0 flex-1 cursor-pointer" @click="expanded = expanded === t.id ? null : t.id">
              <div class="flex items-center gap-1.5 flex-wrap">
                <span class="badge badge-gray">{{ kindName[t.kind] }}</span>
                <span class="badge badge-gray">{{ catName[t.category] || t.category }}</span>
                <span class="badge" :class="statusCls(t.status)">{{ statusName[t.status] }}</span>
                <span class="text-[12px] text-ink-400 tabular-nums">#{{ t.id }}</span>
                <span class="text-[12px] text-ink-400">发起人 {{ t.reporterName || '我' }}</span>
                <span class="text-[12px] text-ink-400 tabular-nums">{{ fmtDate(t.createdAt) }}</span>
                <span v-if="t.handlerName" class="text-[12px] text-brand-700">负责人 {{ t.handlerName }}</span>
              </div>

              <p class="mt-1.5 item-title">{{ t.title }}</p>
              <p class="mt-0.5 text-[12.5px] leading-5 text-ink-500 line-clamp-2">{{ t.content }}</p>

              <div
                v-if="t.reply && t.status !== 'withdrawn' && expanded !== t.id"
                class="mt-2 border-l-2 border-ink-200 pl-2.5 text-[12.5px] leading-5"
              >
                <span class="text-ink-400">管理员回复：</span>
                <span class="text-ink-700">{{ t.reply }}</span>
              </div>
            </div>

            <button v-if="t.status === 'pending'" class="btn btn-ghost btn-sm shrink-0" @click="withdraw(t)">撤回</button>
          </div>

          <div v-if="expanded === t.id" class="mt-3 border-t border-ink-100 pt-3 space-y-2.5">
            <p class="text-[13px] leading-6 text-ink-700 whitespace-pre-wrap">{{ t.content }}</p>

            <div class="inner-panel grid grid-cols-2 sm:grid-cols-3 gap-2.5 px-3 py-2.5">
              <div><span class="stat-label">主题</span><div class="text-[12.5px] text-ink-700 mt-0.5 truncate">{{ t.title }}</div></div>
              <div><span class="stat-label">发起人</span><div class="text-[12.5px] text-ink-700 mt-0.5">{{ t.reporterName || '我' }}</div></div>
              <div><span class="stat-label">负责人</span><div class="text-[12.5px] mt-0.5" :class="t.handlerName ? 'text-brand-700' : 'text-ink-400'">{{ t.handlerName || '还没人承接' }}</div></div>
              <div><span class="stat-label">关联对象</span><div class="text-[12.5px] text-ink-700 mt-0.5">{{ targetText(t) || '未指定' }}</div></div>
              <div><span class="stat-label">提交时间</span><div class="text-[12.5px] text-ink-700 mt-0.5 tabular-nums">{{ fmtDate(t.createdAt) }}</div></div>
            </div>

            <div
              v-if="t.status === 'withdrawn'"
              class="rounded-[4px] border border-ink-200 bg-ink-50 px-3 py-2.5 text-[12.5px] text-ink-500"
            >
              这张工单已撤回，管理员不会看到。
            </div>

            <div
              v-else-if="t.status === 'resolved' || t.status === 'rejected'"
              class="rounded-[4px] border px-3 py-2.5"
              :class="t.status === 'resolved' ? 'bg-brand-50/60 border-brand-200' : 'bg-rose-50/60 border-rose-200'"
            >
              <div class="flex items-center gap-2 text-[12px] mb-1">
                <span class="badge" :class="statusCls(t.status)">{{ statusName[t.status] }}</span>
                <span class="text-ink-500">{{ t.handlerName || '管理员' }}</span>
                <span class="text-ink-400 tabular-nums">{{ fmtDate(t.handledAt) }}</span>
              </div>
              <p class="text-[13px] leading-6 text-ink-700 whitespace-pre-wrap">{{ t.reply || '无补充说明' }}</p>
              <p v-if="t.creditAction" class="text-[12px] text-ink-500 mt-1">处理方式：{{ actionText[t.creditAction] }}</p>
            </div>

            <p v-else class="text-[12.5px] text-ink-500">
              {{ t.handlerName ? `管理员「${t.handlerName}」正在处理，处理完会通知你。` : '还没人承接，管理员接手后会通知你。' }}
            </p>
          </div>
        </li>
      </ul>
    </div>

    <div v-if="show" class="fixed inset-0 z-50 bg-black/30 flex items-start justify-center p-4 overflow-y-auto" @click.self="show = false">
      <div class="card shadow-pop w-full max-w-lg my-8">
        <div class="panel-head">
          <span class="panel-title">提交工单</span>
          <button class="w-7 h-7 grid place-items-center rounded-[4px] text-ink-400 hover:bg-ink-100 hover:text-ink-700" @click="show = false">
            <AppIcon name="close" size="w-4 h-4" />
          </button>
        </div>

        <div class="p-4 space-y-3.5">
          <div>
            <label class="label">类型</label>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="k in KINDS"
                :key="k.key"
                class="h-8 rounded-[4px] border text-[13px] transition-colors"
                :class="form.kind === k.key ? 'border-brand-500 bg-brand-50 text-brand-700 font-medium' : 'border-ink-200 text-ink-600 hover:bg-ink-50'"
                @click="pickKind(k.key)"
              >
                {{ k.name }}
              </button>
            </div>
          </div>

          <div>
            <label class="label">分类</label>
            <select v-model="form.category" class="select w-full">
              <option v-for="c in (CATS[form.kind] || CATS.report)" :key="c.key" :value="c.key">{{ c.label }}</option>
            </select>
          </div>

          <div>
            <label class="label">标题</label>
            <input v-model="form.title" class="input w-full" maxlength="60" />
          </div>

          <div>
            <label class="label">情况说明</label>
            <textarea v-model="form.content" class="textarea h-28 resize-none" maxlength="2000"></textarea>
            <p class="mt-1 text-[11px] text-ink-400 text-right tabular-nums">{{ form.content.length }} / 2000</p>
          </div>

          <div class="grid grid-cols-3 gap-2">
            <div>
              <label class="label">关联对象</label>
              <select v-model="form.targetType" class="select w-full">
                <option value="">不指定</option>
                <option value="user">用户</option>
                <option value="problem">题目</option>
                <option value="submission">提交</option>
                <option value="contest">比赛</option>
              </select>
            </div>
            <div class="col-span-2">
              <label class="label">对象标识</label>
              <input
                v-model="form.targetLabel"
                class="input w-full"
                :disabled="!form.targetType"
                :placeholder="form.targetType ? targetPlaceholder : '先选关联对象'"
              />
            </div>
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
