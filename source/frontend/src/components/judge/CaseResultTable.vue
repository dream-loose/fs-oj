<script setup lang="ts">
import { computed } from 'vue'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
import { fmtMemory, fmtTime } from '@/utils/format'
import type { CaseResult } from '@/types'

const props = defineProps<{
  cases: CaseResult[]
  totalCases: number
  judging: boolean
}>()

const rows = computed(() =>
  Array.from({ length: props.totalCases }, (_, i) => {
    const item = props.cases.find((c) => c.index === i + 1)
    return { index: i + 1, item }
  })
)
</script>

<template>
  <div class="overflow-hidden rounded border border-slate-200">
    <table class="table-base bg-white">
      <thead>
        <tr>
          <th class="w-24">测试点</th>
          <th class="w-32">结果</th>
          <th class="w-28">时间</th>
          <th class="w-28">内存</th>
          <th class="w-24">得分</th>
          <th>检测信息</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.index">
          <td class="text-slate-500">#{{ row.index }}</td>
          <td>
            <VerdictBadge v-if="row.item" :verdict="row.item.verdict" size="sm" />
            <span v-else class="inline-flex items-center gap-1.5 text-xs text-slate-400">
              <span class="w-1.5 h-1.5 rounded-full bg-slate-300 animate-pulse"></span>
              {{ judging ? '评测中' : '等待评测' }}
            </span>
          </td>
          <td class="text-slate-600 font-mono text-xs">{{ row.item ? fmtTime(row.item.timeMs) : '-' }}</td>
          <td class="text-slate-600 font-mono text-xs">{{ row.item ? fmtMemory(row.item.memoryKb) : '-' }}</td>
          <td class="text-slate-600 font-mono text-xs">{{ row.item ? row.item.score.toFixed(0) : '-' }}</td>
          <td class="text-xs text-slate-500 max-w-[360px] truncate" :title="row.item?.message">
            {{ row.item?.message || (row.item?.verdict === 'AC' ? 'ok' : row.item ? '-' : '') }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
