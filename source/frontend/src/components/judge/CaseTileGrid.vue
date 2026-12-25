<script setup lang="ts">
import { computed } from 'vue'
import type { CaseResult } from '@/types'
import { fmtMemory } from '@/utils/format'

const props = defineProps<{
  cases: CaseResult[]
  totalCases: number
  judging?: boolean
  selected?: number | null
}>()
const emit = defineEmits<{ (e: 'select', idx: number): void }>()

// 已出结果 + 还没跑到的占位
const tiles = computed(() => {
  const list: { idx: number; verdict: string; timeMs: number; memoryKb: number; diffHint?: string; done: boolean }[] = []
  for (const c of props.cases) {
    list.push({
      idx: c.index,
      verdict: c.verdict || 'AC',
      timeMs: c.timeMs,
      memoryKb: c.memoryKb,
      diffHint: c.diffHint,
      done: true
    })
  }
  for (let i = list.length + 1; i <= Math.max(props.totalCases, list.length); i++) {
    list.push({ idx: i, verdict: props.judging ? 'JUDGING' : 'WAITING', timeMs: 0, memoryKb: 0, done: false })
  }
  return list
})

const TONE: Record<string, { bg: string; ring: string; short: string }> = {
  AC: { bg: 'bg-emerald-500', ring: 'ring-emerald-600/20', short: 'AC' },
  WA: { bg: 'bg-rose-500', ring: 'ring-rose-600/20', short: 'WA' },
  TLE: { bg: 'bg-amber-500', ring: 'ring-amber-600/20', short: 'TLE' },
  MLE: { bg: 'bg-violet-500', ring: 'ring-violet-600/20', short: 'MLE' },
  RE: { bg: 'bg-orange-500', ring: 'ring-orange-600/20', short: 'RE' },
  PE: { bg: 'bg-yellow-500', ring: 'ring-yellow-600/20', short: 'PE' },
  OLE: { bg: 'bg-cyan-500', ring: 'ring-cyan-600/20', short: 'OLE' },
  SE: { bg: 'bg-fuchsia-500', ring: 'ring-fuchsia-600/20', short: 'SE' },
  CE: { bg: 'bg-slate-500', ring: 'ring-slate-600/20', short: 'CE' },
  JUDGING: { bg: 'bg-sky-400 animate-pulse', ring: 'ring-sky-500/20', short: '…' },
  WAITING: { bg: 'bg-ink-200', ring: 'ring-ink-300/30', short: '' }
}

function tone(v: string) {
  return TONE[v] || TONE.WAITING
}

const LONG: Record<string, string> = {
  AC: 'Accepted', WA: 'Wrong Answer', TLE: 'Time Limit Exceeded', MLE: 'Memory Limit Exceeded',
  RE: 'Runtime Error', PE: 'Presentation Error', OLE: 'Output Limit Exceeded', SE: 'System Error',
  CE: 'Compile Error', JUDGING: '评测中', WAITING: '等待评测'
}

function ioText(t: { timeMs: number; memoryKb: number }) {
  return `${t.timeMs}ms / ${fmtMemory(t.memoryKb)}`
}
</script>

<template>
  <div class="flex flex-wrap gap-2">
    <div
      v-for="t in tiles"
      :key="t.idx"
      class="group relative"
    >
      <button
        type="button"
        class="w-[86px] rounded-sm text-white text-center pt-1 pb-1.5 transition ring-offset-1 hover:brightness-105"
        :class="[
          tone(t.verdict).bg,
          t.done ? tone(t.verdict).ring + ' hover:ring-2' : '',
          selected === t.idx ? 'ring-2 ring-ink-900/40' : ''
        ]"
        :disabled="!t.done"
        @click="emit('select', t.idx)"
      >
        <span class="block text-[10.5px] leading-4 opacity-80">#{{ t.idx }}</span>
        <span class="block text-[13px] font-semibold leading-5 tracking-wide">{{ tone(t.verdict).short }}</span>
        <span class="block text-[10px] leading-3.5 opacity-90 tabular-nums whitespace-nowrap">
          {{ t.done ? ioText(t) : '—' }}
        </span>
      </button>

      <div
        v-if="t.done"
        class="pointer-events-none absolute left-0 top-full z-20 mt-1 w-max max-w-[360px] rounded-sm bg-ink-900/90 px-2.5 py-1.5 text-left text-[11.5px] leading-5 text-white opacity-0 shadow-lg transition group-hover:opacity-100"
      >
        <p class="font-medium">{{ LONG[t.verdict] || t.verdict }}<span class="ml-2 opacity-70">#{{ t.idx }}</span></p>
        <p class="opacity-80 tabular-nums">{{ t.timeMs }}ms / {{ fmtMemory(t.memoryKb) }}</p>
        <p v-if="t.diffHint" class="mt-0.5 opacity-95">{{ t.diffHint }}</p>
      </div>
    </div>
  </div>
</template>
