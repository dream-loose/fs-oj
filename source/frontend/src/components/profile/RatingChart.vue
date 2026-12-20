<script setup lang="ts">
import { computed, ref } from 'vue'
import type { RatingPoint } from '@/types'
import { fmtDate } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    points: RatingPoint[]
    initRating?: number
    current?: number
    /** 只读（比如在别人主页），仍然可以点看明细 */
    interactive?: boolean
  }>(),
  { initRating: 0, current: 0, interactive: true }
)

const W = 760
const H = 200
const PAD_L = 44
const PAD_R = 14
const PAD_T = 14
const PAD_B = 24

const selected = ref<number | null>(null)

/** 序列：起点是初始分，之后每场一个点 */
const series = computed(() => {
  const list = props.points
  const arr: { label: string; value: number; point?: RatingPoint }[] = [
    { label: '初始', value: props.initRating ?? 0 }
  ]
  for (const p of list) arr.push({ label: p.contestTitle, value: p.newRating, point: p })
  return arr
})

const bounds = computed(() => {
  const vals = series.value.map((s) => s.value)
  let lo = Math.min(...vals)
  let hi = Math.max(...vals)
  if (hi - lo < 100) {
    const mid = (hi + lo) / 2
    lo = mid - 50
    hi = mid + 50
  }
  const pad = Math.max(30, Math.round((hi - lo) * 0.12))
  // rating 从 0 起，纵轴不往下画到负数
  return { lo: Math.max(0, lo - pad), hi: hi + pad }
})

const plotW = W - PAD_L - PAD_R
const plotH = H - PAD_T - PAD_B

function xOf(i: number) {
  const n = series.value.length - 1
  if (n <= 0) return PAD_L + plotW / 2
  return PAD_L + (plotW * i) / n
}
function yOf(v: number) {
  const { lo, hi } = bounds.value
  return PAD_T + plotH * (1 - (v - lo) / (hi - lo))
}

const path = computed(() =>
  series.value.map((s, i) => `${i === 0 ? 'M' : 'L'}${xOf(i).toFixed(1)},${yOf(s.value).toFixed(1)}`).join(' ')
)
const areaPath = computed(() => {
  if (series.value.length < 2) return ''
  const last = xOf(series.value.length - 1)
  return `${path.value} L${last.toFixed(1)},${(PAD_T + plotH).toFixed(1)} L${PAD_L},${(PAD_T + plotH).toFixed(1)} Z`
})

/** 三条横向参考线 */
const gridLines = computed(() => {
  const { lo, hi } = bounds.value
  return [0, 0.5, 1].map((t) => {
    const v = Math.round(lo + (hi - lo) * t)
    return { v, y: yOf(v) }
  })
})

const tip = computed(() => {
  if (selected.value == null) return null
  const i = selected.value
  const s = series.value[i]
  const x = xOf(i)
  const y = yOf(s.value)
  const leftPct = (x / W) * 100
  // 靠左右两端时把浮层往里收，别被卡片边缘裁掉
  const align = leftPct > 72 ? 'right' : leftPct < 28 ? 'left' : 'center'
  return {
    left: Math.min(96, Math.max(4, leftPct)),
    top: (y / H) * 100,
    align,
    value: s.value,
    point: s.point
  }
})

function pick(i: number) {
  if (!props.interactive) return
  selected.value = selected.value === i ? null : i
}
</script>

<template>
  <div>
    <div v-if="!points.length" class="py-10 text-center">
      <p class="text-[13px] text-slate-500">还没有打完计入 rating 的比赛</p>
      <p class="mt-1 text-[11px] text-slate-400">打一场带 rating 的比赛，这里就会出现等级分曲线</p>
    </div>

    <div v-else class="relative">
      <svg :viewBox="`0 0 ${W} ${H}`" class="w-full h-auto select-none" role="img">
        <defs>
          <linearGradient id="ratingFill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#0f8a58" stop-opacity="0.16" />
            <stop offset="100%" stop-color="#0f8a58" stop-opacity="0" />
          </linearGradient>
        </defs>

        <!-- 参考线 + 刻度 -->
        <g v-for="g in gridLines" :key="g.v">
          <line :x1="PAD_L" :x2="W - PAD_R" :y1="g.y" :y2="g.y" stroke="#e2e8f0" stroke-dasharray="3 4" />
          <text :x="PAD_L - 6" :y="g.y + 3.5" text-anchor="end" font-size="10" fill="#94a3b8">{{ g.v }}</text>
        </g>

        <path :d="areaPath" fill="url(#ratingFill)" />
        <path :d="path" fill="none" stroke="#0f8a58" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />

        <!-- 数据点 -->
        <g v-for="(s, i) in series" :key="i">
          <circle
            :cx="xOf(i)"
            :cy="yOf(s.value)"
            :r="selected === i ? 5.5 : 3.6"
            :fill="selected === i ? '#0f8a58' : '#ffffff'"
            :stroke="'#0f8a58'"
            stroke-width="2"
            class="cursor-pointer"
            @click="pick(i)"
          >
            <title>{{ s.label }}：{{ s.value }}</title>
          </circle>
          <!-- 透明热区，好点中 -->
          <circle :cx="xOf(i)" :cy="yOf(s.value)" r="11" fill="transparent" class="cursor-pointer" @click="pick(i)" />
        </g>

        <!-- 首尾标签 -->
        <text :x="PAD_L" :y="H - 6" font-size="10" fill="#94a3b8">初始 {{ initRating }}</text>
        <text :x="W - PAD_R" :y="H - 6" text-anchor="end" font-size="10" fill="#94a3b8">
          现在 {{ current }}
        </text>
      </svg>

      <!-- 点击后的明细卡 -->
      <div
        v-if="tip"
        class="absolute z-10 -translate-y-full mb-2 w-56 rounded-lg border border-slate-200 bg-white shadow-lg px-3 py-2 pointer-events-none"
        :class="tip.align === 'right' ? '-translate-x-full' : tip.align === 'left' ? '' : '-translate-x-1/2'"
        :style="{ left: tip.left + '%', top: tip.top + '%' }"
      >
        <p class="text-[12px] font-medium text-slate-800 truncate">{{ tip.point ? tip.point.contestTitle : '初始等级分' }}</p>
        <template v-if="tip.point">
          <p class="mt-1 text-[11px] text-slate-500">
            <span class="chip !text-[10px] !py-0 mr-1 !bg-slate-100 !text-slate-600">Div.{{ tip.point.div || 3 }}</span>
            第 <span class="font-semibold text-slate-700">{{ tip.point.rank }}</span> / {{ tip.point.total }} 名
            <span class="text-slate-300">·</span>
            表现分 {{ tip.point.performance }}
          </p>
          <p class="mt-1 text-[11px] text-slate-500">
            {{ tip.point.oldRating }}
            <span :class="tip.point.delta >= 0 ? 'text-brand-700' : 'text-rose-600'" class="font-semibold">
              {{ tip.point.delta >= 0 ? '+' : '' }}{{ tip.point.delta }}
            </span>
            → <span class="font-semibold text-slate-800">{{ tip.point.newRating }}</span>
          </p>
          <p class="mt-0.5 text-[10px] text-slate-400">{{ fmtDate(tip.point.createdAt) }}</p>
        </template>
        <p v-else class="mt-1 text-[11px] text-slate-500">入场分 {{ tip.value }}</p>
      </div>

      <p class="mt-1 text-[11px] text-slate-400 text-center">点曲线上的圆点，看是哪场比赛、加了多少分</p>
    </div>
  </div>
</template>
