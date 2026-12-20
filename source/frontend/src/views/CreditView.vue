<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { creditApi } from '@/api/credit'
import { fmtDate } from '@/utils/format'
import type { CreditDetail } from '@/types'
import UserTag from '@/components/common/UserTag.vue'

const route = useRoute()
const username = computed(() => String(route.params.username || ''))
const data = ref<CreditDetail | null>(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  data.value = null
  try {
    data.value = await creditApi.of(username.value)
  } catch (e: any) {
    error.value = e?.message || '查不到这个人的咕值'
  } finally {
    loading.value = false
  }
}
load()
watch(username, load)

const summary = computed(() => data.value?.summary || null)
const events = computed(() => data.value?.events || [])
const totalPct = computed(() =>
  summary.value ? Math.min(100, Math.round((summary.value.total / Math.max(1, summary.value.maxTotal)) * 100)) : 0
)

function tone(score: number, max: number) {
  const p = score / Math.max(1, max)
  if (p >= 0.8) return 'text-brand-700'
  if (p >= 0.5) return 'text-amber-600'
  return 'text-rose-600'
}

const colorOf: Record<string, string> = {
  base: '#0f8a58',
  practice: '#2563eb',
  community: '#7c3aed',
  achievement: '#db2777'
}
</script>

<template>
  <div class="space-y-4">
    <div v-if="loading" class="card p-10 text-center text-sm text-slate-400">加载中…</div>
    <div v-else-if="error" class="card p-10 text-center text-sm text-slate-400">
      {{ error }}，回<router-link to="/" class="text-brand-700 hover:underline">首页</router-link>看看。
    </div>

    <template v-else-if="summary">
      <!-- 总分 -->
      <section class="card card-pad">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <p class="text-[11.5px] text-slate-400">咕值</p>
            <h1 class="mt-0.5 text-[15px] font-medium text-slate-900 flex items-center gap-2 flex-wrap">
              {{ summary.nickname || summary.username }}
              <span class="chip !text-[10.5px]">@{{ summary.username }}</span>
              <UserTag :role="summary.role" :cheat="summary.cheatMark" />
            </h1>
          </div>
          <div class="text-right shrink-0">
            <p class="text-3xl font-semibold tabular-nums" :class="tone(summary.total, summary.maxTotal)">
              {{ summary.total }}
              <span class="text-base font-normal text-slate-400">/ {{ summary.maxTotal }}</span>
            </p>
            <div class="mt-1.5 h-1.5 w-48 rounded-sm bg-slate-100 overflow-hidden ml-auto">
              <div class="h-full bg-brand-500" :style="{ width: totalPct + '%' }"></div>
            </div>
          </div>
        </div>
      </section>

      <section v-if="summary.cheatMark" class="card border border-amber-200 bg-amber-50/70 px-4 py-3">
        <p class="text-[12.5px] font-medium text-amber-800">该账号已被处以棕名</p>
        <p class="mt-1 text-[11.5px] leading-6 text-amber-700">
          学术不端行为经举报核实，用户名后面会显示「作弊者」标记，基础信用已扣 50。
          改正后可以向工单大厅提交申诉，由管理员决定是否撤销。
        </p>
      </section>

      <!-- 四项 -->
      <section class="grid sm:grid-cols-2 lg:grid-cols-3 gap-3">
        <div v-for="p in summary.parts" :key="p.key" class="card p-3.5">
          <div class="flex items-center justify-between">
            <p class="text-[13px] font-medium text-slate-800 flex items-center gap-1.5">
              <span class="w-1.5 h-1.5 rounded-full" :style="{ backgroundColor: colorOf[p.key] }"></span>
              {{ p.name }}
            </p>
            <p
              class="text-[15px] font-semibold tabular-nums"
              :class="p.key === 'practice' ? (p.score > 0 ? 'text-brand-700' : 'text-slate-400') : tone(p.score, p.max)"
            >
              {{ p.score }}<span class="text-[11px] font-normal text-slate-400">/{{ p.max }}</span>
            </p>
          </div>
          <div class="mt-2 h-1.5 rounded-sm bg-slate-100 overflow-hidden">
            <div class="h-full rounded-sm" :style="{ width: (p.score / Math.max(1, p.max)) * 100 + '%', backgroundColor: colorOf[p.key] }"></div>
          </div>
        </div>
      </section>

      <!-- 明细 -->
      <section class="card overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">咕值明细</span>
          <span class="text-[11.5px] text-slate-400">最近 50 条</span>
        </div>
        <table class="table-base">
          <thead>
            <tr>
              <th class="w-40">时间</th>
              <th class="w-24">项目</th>
              <th class="w-20 text-center">变动</th>
              <th>原因</th>
              <th class="w-28">操作人</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="e in events" :key="e.id">
              <td class="text-xs text-slate-400 whitespace-nowrap">{{ fmtDate(e.createdAt) }}</td>
              <td class="text-xs text-slate-600">{{ e.categoryCN || e.category }}</td>
              <td class="text-center text-xs font-mono font-medium" :class="e.delta > 0 ? 'text-emerald-600' : 'text-rose-600'">
                {{ e.delta > 0 ? '+' + e.delta : e.delta }}
              </td>
              <td class="text-xs text-slate-600">{{ e.reason || '—' }}</td>
              <td class="text-xs text-slate-400">{{ e.operator || (e.operatorId ? '#' + e.operatorId : '系统') }}</td>
            </tr>
            <tr v-if="!events.length">
              <td colspan="5" class="text-center text-sm text-slate-400 py-10">还没有任何变动，各项都是起始分</td>
            </tr>
          </tbody>
        </table>
      </section>

    </template>
  </div>
</template>
