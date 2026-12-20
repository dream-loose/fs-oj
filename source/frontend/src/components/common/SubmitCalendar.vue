<script setup lang="ts">
import { computed } from 'vue'
import type { CalendarDay } from '@/types'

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
 */
const columns = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const start = new Date(today)
  start.setDate(start.getDate() - (weeks.value * 7 - 1))
  // 回退到周一
  const back = (start.getDay() + 6) % 7
  start.setDate(start.getDate() - back)

  const cols: { key: string; monthLabel: string; cells: { date: string; count: number; ac: number; future: boolean }[] }[] = []
  let prevMonth = -1
  for (let w = 0; w < weeks.value + 1; w++) {
    const cells: { date: string; count: number; ac: number; future: boolean }[] = []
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
    const label = mo !== prevMonth ? `${mo + 1}月` : ''
    if (label) prevMonth = mo
    cols.push({ key: `w${w}`, monthLabel: label, cells })
  }
  return cols
})

const maxCount = computed(() => Math.max(1, ...props.days.map((d) => d.count)))

/** 5 档：0 / 1-2 / 3-5 / 6-9 / 10+，跟着品牌色走 */
function level(count: number) {
  if (count <= 0) return 0
  if (count <= 2) return 1
  if (count <= 5) return 2
  if (count <= 9) return 3
  return 4
}

const LEVEL_CLASS = [
  'bg-ink-100',
  'bg-brand-200',
  'bg-brand-400',
  'bg-brand-600',
  'bg-brand-800'
]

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
</script>

<template>
  <div class="flex flex-wrap items-start gap-x-8 gap-y-4">
    <div class="min-w-0">
    <div class="flex items-start gap-2">
      <!-- 星期标签 -->
      <div class="flex flex-col gap-[3px] pt-[17px] shrink-0">
        <span
          v-for="(w, i) in WEEK_LABEL"
          :key="w"
          class="h-[12px] leading-[12px] text-[10px] text-ink-400 w-[13px] shrink-0"
        >{{ i % 2 === 0 ? w : '' }}</span>
      </div>

      <div class="min-w-0 overflow-x-auto pb-1">
        <!-- 月份 -->
        <div class="flex gap-[3px] h-[16px]">
          <span
            v-for="c in columns"
            :key="'m' + c.key"
            class="w-[12px] shrink-0 text-[10px] text-ink-400 whitespace-nowrap overflow-visible"
          >{{ c.monthLabel }}</span>
        </div>

        <div class="flex gap-[3px]">
          <div v-for="c in columns" :key="c.key" class="flex flex-col gap-[3px]">
            <div
              v-for="cell in c.cells"
              :key="cell.date"
              class="group relative w-[12px] h-[12px] rounded-[2px]"
              :class="[cell.future ? 'bg-transparent' : LEVEL_CLASS[level(cell.count)], !cell.future && cell.count ? 'hover:ring-1 hover:ring-ink-900/30' : '']"
            >
              <template v-if="!cell.future">
                <span
                  class="pointer-events-none absolute bottom-full left-1/2 -translate-x-1/2 mb-1 z-20 hidden group-hover:block whitespace-nowrap rounded-sm bg-ink-900/90 px-2 py-1 text-[11px] leading-4 text-white shadow-lg"
                >
                  {{ cell.date }} · <template v-if="cell.count">{{ cell.count }} 次提交，通过 {{ cell.ac }} 次</template><template v-else>没有提交</template>
                </span>
              </template>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-[11.5px] text-ink-400">
      <span class="flex items-center gap-1">
        少
        <span v-for="(cls, i) in LEVEL_CLASS" :key="i" class="w-[10px] h-[10px] rounded-[2px]" :class="cls"></span>
        多
      </span>
      <span>颜色越深，当天提交越多</span>
    </div>
    </div>

    <!-- 右侧：汇总数字 -->
    <div class="flex flex-wrap gap-x-8 gap-y-3 lg:ml-auto lg:pt-1">
      <div>
        <p class="text-[11px] text-ink-400">近 {{ weeks }} 周提交</p>
        <p class="mt-0.5 text-[20px] leading-6 font-semibold text-ink-900 tabular-nums">{{ total }}</p>
      </div>
      <div>
        <p class="text-[11px] text-ink-400">通过</p>
        <p class="mt-0.5 text-[20px] leading-6 font-semibold text-brand-700 tabular-nums">{{ acTotal }}</p>
      </div>
      <div>
        <p class="text-[11px] text-ink-400">有提交的天数</p>
        <p class="mt-0.5 text-[20px] leading-6 font-semibold text-ink-900 tabular-nums">{{ activeDays }}</p>
      </div>
      <div>
        <p class="text-[11px] text-ink-400">最长连续</p>
        <p class="mt-0.5 text-[20px] leading-6 font-semibold text-ink-900 tabular-nums">{{ streak }}<span class="text-[12px] font-normal text-ink-400 ml-0.5">天</span></p>
      </div>
    </div>
  </div>
</template>
