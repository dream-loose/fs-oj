<script setup lang="ts">
import { computed, ref } from 'vue'
import type { CalendarDay } from '@/types'

interface Cell {
  date: string
  count: number
  ac: number
  future: boolean
}

const props = defineProps<{
  days: CalendarDay[]
  weeks?: number
}>()

const weeks = computed(() => props.weeks ?? 26)

/** 日期 → 当日数据 */
const byDate = computed(() => {
  const m = new Map<string, CalendarDay>()
  for (const d of props.days) m.set(d.date, d)
  return m
})

const WEEK_LABEL = ['一', '二', '三', '四', '五', '六', '日']

function ymd(d: Date) {
  const y = d.getFullYear()
  const m = `${d.getMonth() + 1}`.padStart(2, '0')
  const day = `${d.getDate()}`.padStart(2, '0')
  return `${y}-${m}-${day}`
}

/**
 * 生成列：每列 7 天（周一 → 周日），最后一列是本周。
 * 起点回退到最近的周一，这样第一列也是完整的周。
 * 月份标签离上一处不足 3 列就不画，避免「6月/7月」叠在一起。
 */
const columns = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const start = new Date(today)
  start.setDate(start.getDate() - (weeks.value * 7 - 1))
  const back = (start.getDay() + 6) % 7
  start.setDate(start.getDate() - back)

  const cols: { key: string; monthLabel: string; cells: Cell[] }[] = []
  let prevMonth = -1
  let lastLabelCol = -99
  for (let w = 0; w < weeks.value + 1; w++) {
    const cells: Cell[] = []
    for (let d = 0; d < 7; d++) {
      const cur = new Date(start)
      cur.setDate(start.getDate() + w * 7 + d)
      const key = ymd(cur)
      const hit = byDate.value.get(key)
      cells.push({
        date: key,
        count: hit?.count ?? 0,
        ac: hit?.ac ?? 0,
        future: cur.getTime() > today.getTime()
      })
    }
    const first = new Date(start)
    first.setDate(start.getDate() + w * 7)
    const mo = first.getMonth()
    const show = mo !== prevMonth && w - lastLabelCol >= 3
    if (show) {
      prevMonth = mo
      lastLabelCol = w
    }
    cols.push({ key: `w${w}`, monthLabel: show ? `${mo + 1}月` : '', cells })
  }
  return cols
})

const COL_COUNT = computed(() => columns.value.length)

/** 扁平化：列优先，配合 grid-auto-flow 逐个落格 */
const cells = computed(() => columns.value.flatMap((c) => c.cells))

/** 4 档深浅：0 / 1-2 / 3-5 / 6+ ，颜色够深才看得出「今天提交多」 */
function level(count: number) {
  if (count <= 0) return 0
  if (count <= 2) return 1
  if (count <= 5) return 2
  return 3
}

const LEVEL_CLASS = ['bg-ink-100', 'bg-brand-300', 'bg-brand-500', 'bg-brand-800']

const gridStyle = computed(() => ({
  gridTemplateColumns: `12px repeat(${COL_COUNT.value}, minmax(0, 1fr))`,
  gridTemplateRows: '14px repeat(7, auto)',
  columnGap: '3px',
  rowGap: '3px'
}))

const total = computed(() => props.days.reduce((s, d) => s + d.count, 0))
const acTotal = computed(() => props.days.reduce((s, d) => s + d.ac, 0))

/** 最长连续有提交的天数 */
const streak = computed(() => {
  const dates = new Set(props.days.filter((d) => d.count > 0).map((d) => d.date))
  let best = 0
  let cur = 0
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  for (let i = 0; i < weeks.value * 7 + 7; i++) {
    const d = new Date(today)
    d.setDate(today.getDate() - i)
    if (dates.has(ymd(d))) {
      cur++
      if (cur > best) best = cur
    } else {
      cur = 0
    }
  }
  return best
})

const activeDays = computed(() => props.days.filter((d) => d.count > 0).length)

/** 悬停的那一天，信息显示在日历下方的固定文字行里，不会被卡片裁掉 */
const hovered = ref<Cell | null>(null)
</script>

<template>
  <div>
    <!-- 日历本体：单个网格，星期标签和月份标签都在同一个网格里，行高与格子严格对齐 -->
    <div class="grid" :style="gridStyle">
      <span
        v-for="(c, i) in columns"
        :key="'m' + c.key"
        class="text-[10px] leading-[14px] text-ink-400 whitespace-nowrap"
        :style="{ gridRow: 1, gridColumn: i + 2 }"
        >{{ c.monthLabel }}</span
      >

      <span
        v-for="(w, i) in WEEK_LABEL"
        :key="w"
        class="flex items-center text-[10px] leading-none text-ink-400"
        :style="{ gridRow: i + 2, gridColumn: 1 }"
        >{{ i % 2 === 0 ? w : '' }}</span
      >

      <div
        v-for="(cell, idx) in cells"
        :key="cell.date"
        class="w-full aspect-square rounded-[3px] transition-transform duration-150"
        :class="[
          cell.future ? 'bg-transparent' : LEVEL_CLASS[level(cell.count)],
          !cell.future && cell.count ? 'cursor-pointer hover:scale-[1.25] hover:ring-1 hover:ring-ink-900/25' : ''
        ]"
        :style="{ gridRow: (idx % 7) + 2, gridColumn: Math.floor(idx / 7) + 2 }"
        :title="cell.future ? '' : cell.count ? `${cell.date} · ${cell.count} 次提交，通过 ${cell.ac} 次` : `${cell.date} · 没有提交`"
        @mouseenter="hovered = cell"
        @mouseleave="hovered = null"
      ></div>
    </div>

    <!-- 悬停信息 / 图例 -->
    <div class="mt-2.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] leading-4 text-ink-400">
      <span v-if="hovered" class="text-ink-600">
        <b class="num text-ink-900">{{ hovered.date }}</b>
        <template v-if="hovered.count"> · {{ hovered.count }} 次提交，通过 {{ hovered.ac }} 次</template>
        <template v-else> · 没有提交</template>
      </span>
      <span v-else class="flex items-center gap-1">
        少
        <span v-for="(cls, i) in LEVEL_CLASS" :key="i" class="w-[10px] h-[10px] rounded-[2px]" :class="cls"></span>
        多
      </span>
      <span v-if="!hovered">颜色越深，当天提交越多</span>
    </div>

    <!-- 汇总数字 -->
    <div class="mt-3 grid grid-cols-2 sm:grid-cols-4 gap-x-4 gap-y-3">
      <div>
        <p class="text-[12px] text-ink-400">近 {{ weeks }} 周提交</p>
        <p class="mt-0.5 text-[18px] leading-6 font-semibold text-ink-900 tabular-nums">{{ total }}</p>
      </div>
      <div>
        <p class="text-[12px] text-ink-400">通过</p>
        <p class="mt-0.5 text-[18px] leading-6 font-semibold text-brand-700 tabular-nums">{{ acTotal }}</p>
      </div>
      <div>
        <p class="text-[12px] text-ink-400">有提交的天数</p>
        <p class="mt-0.5 text-[18px] leading-6 font-semibold text-ink-900 tabular-nums">{{ activeDays }}</p>
      </div>
      <div>
        <p class="text-[12px] text-ink-400">最长连续</p>
        <p class="mt-0.5 text-[18px] leading-6 font-semibold text-ink-900 tabular-nums">{{ streak }}<span class="text-[12px] font-normal text-ink-400 ml-0.5">天</span></p>
      </div>
    </div>
  </div>
</template>
