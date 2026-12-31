<script setup lang="ts">
import { computed, ref } from 'vue'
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
  MLE: { bg: 'bg-orange-500', ring: 'ring-orange-600/20', short: 'MLE' },
  RE: { bg: 'bg-rose-500', ring: 'ring-rose-600/20', short: 'RE' },
  PE: { bg: 'bg-yellow-500', ring: 'ring-yellow-600/20', short: 'PE' },
  OLE: { bg: 'bg-cyan-500', ring: 'ring-cyan-600/20', short: 'OLE' },
  SE: { bg: 'bg-violet-500', ring: 'ring-violet-600/20', short: 'SE' },
  CE: { bg: 'bg-ink-500', ring: 'ring-ink-600/20', short: 'CE' },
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

// 提示框用 fixed + Teleport 渲染到 body，避免被卡片的 overflow / 层叠上下文裁掉
const hovered = ref<number | null>(null)
const tip = ref({ left: 0, top: 0, up: false })

function showTip(e: MouseEvent, idx: number) {
  const r = (e.currentTarget as HTMLElement).getBoundingClientRect()
  const width = 250
  const left = Math.max(8, Math.min(r.left, window.innerWidth - width - 12))
  const up = r.bottom + 92 > window.innerHeight
  hovered.value = idx
  tip.value = { left, top: up ? r.top - 6 : r.bottom + 6, up }
}

function hideTip() {
  hovered.value = null
}

const hoverTile = computed(() => (hovered.value == null ? null : tiles.value.find(t => t.idx === hovered.value) || null))
</script>

<template>
  <div class="flex flex-wrap gap-2">
    <div
      v-for="t in tiles"
      :key="t.idx"
      class="relative"
    >
      <button
        type="button"
        class="w-[92px] rounded-lg text-white text-center pt-1.5 pb-2 transition-all duration-200 ring-offset-1 hover:brightness-105 hover:-translate-y-0.5"
        :class="[
          tone(t.verdict).bg,
          t.done ? tone(t.verdict).ring + ' hover:ring-2' : '',
          selected === t.idx ? 'ring-2 ring-ink-900/40' : ''
        ]"
        :disabled="!t.done"
        @mouseenter="t.done && showTip($event, t.idx)"
        @mouseleave="hideTip"
        @focus="t.done && showTip($event, t.idx)"
        @blur="hideTip"
        @click="emit('select', t.idx)"
      >
        <span class="block text-[12px] leading-4 opacity-85">#{{ t.idx }}</span>
        <span class="block text-[13px] font-semibold leading-5 tracking-wide">{{ tone(t.verdict).short }}</span>
        <span class="block text-[12px] leading-4 opacity-90 tabular-nums whitespace-nowrap">
          {{ t.done ? ioText(t) : '—' }}
        </span>
      </button>
    </div>

    <Teleport to="body">
      <div
        v-if="hoverTile"
        class="pointer-events-none fixed z-[999] w-[250px] rounded-xl bg-ink-900/95 px-3 py-2 text-left text-[12px] leading-5 text-white shadow-pop"
        :style="{ left: tip.left + 'px', top: tip.top + 'px', transform: tip.up ? 'translateY(-100%)' : 'none' }"
      >
        <p class="font-medium">{{ LONG[hoverTile.verdict] || hoverTile.verdict }}<span class="ml-2 opacity-70">#{{ hoverTile.idx }}</span></p>
        <p class="opacity-80 tabular-nums">{{ hoverTile.timeMs }}ms / {{ fmtMemory(hoverTile.memoryKb) }}</p>
        <p v-if="hoverTile.diffHint" class="mt-0.5 opacity-95">{{ hoverTile.diffHint }}</p>
      </div>
    </Teleport>
  </div>
</template>
