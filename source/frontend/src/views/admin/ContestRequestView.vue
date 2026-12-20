<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { adminContestRequestApi } from '@/api/contestRequest'
import { useUiStore } from '@/stores/ui'
import type { ContestRequest } from '@/types'
import { fmtDate } from '@/utils/format'

const ui = useUiStore()
const list = ref<ContestRequest[]>([])
const loading = ref(true)
const filter = ref<'pending' | 'approved' | 'rejected' | ''>('pending')

const dialog = ref<ContestRequest | null>(null)
const approve = ref(true)
const rated = ref(true)
const div = ref(3)
const note = ref('')
const saving = ref(false)

const pendingCount = computed(() => list.value.filter((r) => r.status === 'pending').length)

async function load() {
  loading.value = true
  try {
    list.value = await adminContestRequestApi.list(filter.value)
  } finally {
    loading.value = false
  }
}
onMounted(load)
function switchFilter(f: typeof filter.value) {
  filter.value = f
  load()
}

function open(r: ContestRequest) {
  if (r.status !== 'pending') return
  dialog.value = r
  approve.value = true
  rated.value = true
  div.value = r.div || 3
  note.value = ''
}

async function submit() {
  const r = dialog.value
  if (!r) return
  saving.value = true
  try {
    await adminContestRequestApi.review(r.id, {
      approve: approve.value,
      rated: approve.value ? rated.value : false,
      div: div.value,
      note: note.value.trim()
    })
    ui.toast(approve.value ? '已通过，比赛转为公开赛' : '已驳回', 'success')
    dialog.value = null
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  } finally {
    saving.value = false
  }
}

const divLabel = (d: number) => `Div.${d || 3}`
const statusText: Record<string, string> = { pending: '待审核', approved: '已通过', rejected: '已驳回' }
</script>

<template>
  <div class="space-y-4">
    <header class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">比赛审核</h1>
        <p class="mt-1 text-[12px] text-ink-500">
          团队想要办公开 Rated 赛，先把比赛在团队里建好，再提工单。这里判断它是否符合 rating 比赛规范：
          通过后这场转成全站公开赛，才由你决定是否计入 rating。
        </p>
      </div>
      <div class="inline-flex rounded-md border border-slate-200 overflow-hidden text-[12.5px]">
        <button
          v-for="f in [{ v: 'pending', t: '待审核' }, { v: 'approved', t: '已通过' }, { v: 'rejected', t: '已驳回' }, { v: '', t: '全部' }]"
          :key="f.v"
          class="px-3 py-1.5 border-r border-slate-200 last:border-r-0 hover:bg-slate-50"
          :class="filter === f.v ? 'bg-brand-50 text-brand-700 font-medium' : 'text-slate-600'"
          @click="switchFilter(f.v as any)"
        >{{ f.t }}</button>
      </div>
    </header>

    <section class="card overflow-hidden">
      <table class="w-full text-sm">
        <thead class="bg-slate-50 text-[11px] text-slate-500">
          <tr>
            <th class="w-12 px-3 py-2 text-left font-medium">ID</th>
            <th class="px-3 py-2 text-left font-medium">比赛</th>
            <th class="w-40 px-3 py-2 text-left font-medium">团队 / 申请人</th>
            <th class="w-32 px-3 py-2 text-left font-medium">难度 · 题数</th>
            <th class="px-3 py-2 text-left font-medium">申请说明</th>
            <th class="w-24 px-3 py-2 text-center font-medium">状态</th>
            <th class="w-28 px-3 py-2 text-left font-medium">提交时间</th>
            <th class="w-24 px-3 py-2 text-right font-medium">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in list" :key="r.id" class="border-t border-slate-100 align-top hover:bg-slate-50/60">
            <td class="px-3 py-2 font-mono text-xs text-slate-400">{{ r.id }}</td>
            <td class="px-3 py-2">
              <p class="text-[13px] text-slate-800">{{ r.contestTitle || '比赛 #' + r.contestId }}</p>
              <p class="text-[11px] text-slate-400">
                {{ r.rule }} · {{ fmtDate(r.startTime) }} → {{ fmtDate(r.endTime) }}
                <span v-if="r.ratedAt" class="text-slate-400">· 已结算</span>
              </p>
            </td>
            <td class="px-3 py-2 text-[12px] text-slate-600">
              <p>{{ r.teamName }}</p>
              <p class="text-slate-400">{{ r.applicantName }}</p>
            </td>
            <td class="px-3 py-2 text-[12px] text-slate-600">{{ divLabel(r.div) }} · {{ r.problemCount }} 题</td>
            <td class="px-3 py-2 text-[12px] text-slate-600 max-w-[320px]">
              <p class="whitespace-pre-wrap break-words">{{ r.note || '—' }}</p>
              <p v-if="r.reviewNote" class="mt-1 text-[11px] text-slate-400">审核备注：{{ r.reviewNote }}</p>
            </td>
            <td class="px-3 py-2 text-center">
              <span
                class="chip !text-[10px]"
                :class="r.status === 'pending' ? '!bg-amber-50 !text-amber-700' : r.status === 'approved' ? '!bg-emerald-50 !text-emerald-700' : '!bg-rose-50 !text-rose-600'"
              >{{ statusText[r.status] }}</span>
            </td>
            <td class="px-3 py-2 text-[11.5px] text-slate-400">{{ fmtDate(r.createdAt) }}</td>
            <td class="px-3 py-2 text-right">
              <button v-if="r.status === 'pending'" class="btn btn-primary btn-sm !h-7 !px-2" @click="open(r)">审核</button>
              <span v-else class="text-[11px] text-slate-400">{{ r.reviewerName || '—' }}</span>
            </td>
          </tr>
          <tr v-if="!loading && !list.length">
            <td colspan="8" class="px-3 py-10 text-center text-[13px] text-slate-400">
              没有{{ filter === 'pending' ? '待审核的' : '' }}工单
            </td>
          </tr>
        </tbody>
      </table>
    </section>

    <!-- 审核弹窗 -->
    <div v-if="dialog" class="fixed inset-0 z-40 bg-slate-900/40 flex items-center justify-center p-4" @click.self="dialog = null">
      <div class="card w-full max-w-xl p-5 space-y-3">
        <h3 class="text-[15px] font-semibold text-ink-900">审核：{{ dialog.contestTitle }}</h3>
        <p class="text-[12px] text-ink-500">
          {{ dialog.teamName }} · {{ dialog.applicantName }} 申请 · {{ divLabel(dialog.div) }} · {{ dialog.problemCount }} 题
        </p>
        <div class="rounded-md border border-slate-200 px-3 py-2 text-[11.5px] text-slate-600 space-y-1">
          <p class="font-medium text-slate-700">rating 比赛规范（按这个判断）</p>
          <p>· 至少 3 道题，题面 / 输入输出格式 / 样例 / 测试点齐全</p>
          <p>· 难度标注（Div.1~4）与实际题目难度匹配</p>
          <p>· 时长 ≥ 2 小时，时间安排不与已有比赛冲突</p>
          <p>· 原创或已获授权，不得直接搬运其他平台原题</p>
          <p>· 承诺不临时改题、不泄题；作弊处理按规则扣分清零</p>
        </div>
        <div v-if="dialog.problemCount < 3" class="rounded-md bg-amber-50 border border-amber-100 px-3 py-2 text-[11.5px] text-amber-800">
          提醒：这场只有 {{ dialog.problemCount }} 道题，按规范一般不够，建议先补题再通过。
        </div>

        <div class="flex gap-2">
          <button
            class="flex-1 rounded-md border px-3 py-2 text-[13px]"
            :class="approve ? 'border-brand-600 bg-brand-50 text-brand-700 font-medium' : 'border-slate-200 text-slate-600'"
            @click="approve = true"
          >通过</button>
          <button
            class="flex-1 rounded-md border px-3 py-2 text-[13px]"
            :class="!approve ? 'border-rose-400 bg-rose-50 text-rose-600 font-medium' : 'border-slate-200 text-slate-600'"
            @click="approve = false"
          >驳回</button>
        </div>

        <template v-if="approve">
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="label">难度</label>
              <select v-model.number="div" class="select w-full">
                <option :value="1">Div.1</option>
                <option :value="2">Div.2</option>
                <option :value="3">Div.3</option>
                <option :value="4">Div.4</option>
              </select>
            </div>
            <label class="flex items-start gap-2 rounded-md border border-slate-200 px-3 py-2 cursor-pointer hover:bg-slate-50 mt-5">
              <input v-model="rated" type="checkbox" class="accent-brand-600 mt-0.5" />
              <span class="text-[12px] text-slate-700">计入 rating<span class="block text-[10.5px] text-slate-400">符合规范才勾</span></span>
            </label>
          </div>
          <p class="text-[11px] text-slate-400">
            通过后：比赛转成全站公开赛，赛题改成「赛时可见」（赛前别人看不到，赛后对其他人隐藏），
            主办团队仍能在团队里看到自己的题。
          </p>
        </template>

        <div>
          <label class="label">{{ approve ? '审核备注（可选）' : '驳回理由（会发给申请人）' }}</label>
          <textarea v-model="note" class="textarea h-20 w-full" :placeholder="approve ? '例：题目质量可以，通过' : '例：只有 2 道题，且没有测试点，补齐后再提'"></textarea>
        </div>

        <div class="flex justify-end gap-2">
          <button class="btn btn-ghost btn-sm" @click="dialog = null">取消</button>
          <button class="btn btn-primary btn-sm" :disabled="saving" @click="submit">
            {{ approve ? '通过并转公开赛' : '驳回' }}
          </button>
        </div>
      </div>
    </div>

    <p v-if="pendingCount" class="text-[11.5px] text-slate-400">当前列表里 {{ pendingCount }} 条待审核。</p>
  </div>
</template>
