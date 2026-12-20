<script setup lang="ts">
import { computed } from 'vue'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
import type { Verdict } from '@/types'

const props = defineProps<{
  finished: number
  total: number
  verdict: Verdict | string
  status: string
}>()

const percent = computed(() => (props.total ? Math.min(100, (props.finished / props.total) * 100) : 0))
</script>

<template>
  <div class="card card-pad">
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center gap-2">
        <VerdictBadge :verdict="verdict" />
        <span class="text-sm text-slate-500">
          {{ status === 'finished' ? '评测完成' : status === 'pending' ? '排队中，等判题机接手…' : '评测中，逐点返回结果…' }}
        </span>
      </div>
      <span class="text-xs text-slate-400 font-mono">{{ finished }} / {{ total }}</span>
    </div>
    <div class="h-2 rounded-full bg-slate-100 overflow-hidden">
      <div
        class="h-full bg-brand-500 transition-all duration-500"
        :class="{ 'animate-pulse': status !== 'finished' }"
        :style="{ width: percent + '%' }"
      ></div>
    </div>
  </div>
</template>
