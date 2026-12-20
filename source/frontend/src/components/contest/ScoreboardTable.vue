<script setup lang="ts">
import { computed } from 'vue'
import type { Scoreboard } from '@/types'
import UserTag from '@/components/common/UserTag.vue'

const props = defineProps<{ board: Scoreboard; highlightUserId?: number }>()

const aliases = computed(() => props.board.rows[0]?.cells.map((c) => c.alias) || [])
</script>

<template>
  <div class="overflow-x-auto rounded border border-ink-200 bg-white inline-block max-w-full align-top">
    <table class="table-base min-w-[720px] w-auto">
      <thead>
        <tr>
          <th class="w-16 text-center">排名</th>
          <th class="w-56">选手</th>
          <th class="w-24 text-center">{{ board.rule === 'ACM' ? '通过' : '总分' }}</th>
          <th class="w-24 text-center">{{ board.rule === 'ACM' ? '罚时' : '用时' }}</th>
          <th v-for="a in aliases" :key="a" class="w-24 text-center">{{ a }}</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="row in board.rows"
          :key="row.userId"
          :class="row.userId === highlightUserId ? 'bg-brand-50/60' : ''"
        >
          <td class="text-center">
            <span
              class="inline-flex items-center justify-center w-7 h-7 rounded-full text-xs font-semibold"
              :class="
                row.rank === 1
                  ? 'bg-amber-100 text-amber-700'
                  : row.rank === 2
                  ? 'bg-slate-200 text-slate-600'
                  : row.rank === 3
                  ? 'bg-orange-100 text-orange-700'
                  : 'text-slate-500'
              "
            >
              {{ row.rank }}
            </span>
          </td>
          <td>
            <router-link :to="`/u/${row.username}`" class="flex items-center gap-2 hover:text-brand-700">
              <span class="w-7 h-7 rounded-full bg-slate-100 text-slate-500 grid place-items-center text-[11px] font-semibold">
                {{ row.nickname.slice(0, 1) }}
              </span>
              <span class="inline-flex items-center text-sm" :class="row.cheatMark ? 'text-amber-800 font-medium' : ''">
                {{ row.nickname }}<UserTag :role="row.role" :cheat="row.cheatMark" />
              </span>
              <span class="text-xs text-slate-400">@{{ row.username }}</span>
            </router-link>
          </td>
          <td class="text-center font-semibold text-slate-800">
            {{ board.rule === 'ACM' ? row.solved : row.score }}
          </td>
          <td class="text-center font-mono text-xs text-slate-500">
            {{ board.rule === 'ACM' ? row.penalty : row.penalty + ' min' }}
          </td>
          <td v-for="cell in row.cells" :key="cell.alias" class="text-center">
            <div
              v-if="cell.verdict === 'AC'"
              class="inline-flex flex-col items-center leading-tight rounded-md px-2 py-1 bg-emerald-50 text-emerald-700"
            >
              <span class="text-xs font-semibold">{{ cell.alias }}</span>
              <span class="text-[10px] font-mono">{{ cell.timeMinutes }}′</span>
              <span v-if="cell.attempts" class="text-[10px] text-emerald-600/70">-{{ cell.attempts }}</span>
            </div>
            <div
              v-else-if="cell.verdict === 'FAIL'"
              class="inline-flex flex-col items-center leading-tight rounded-md px-2 py-1 bg-rose-50 text-rose-600"
            >
              <span class="text-xs font-semibold">{{ cell.alias }}</span>
              <span class="text-[10px]">-{{ cell.attempts }}</span>
            </div>
            <div
              v-else-if="cell.verdict === 'FROZEN'"
              class="inline-flex flex-col items-center leading-tight rounded-md px-2 py-1 bg-slate-100 text-slate-400"
              title="封榜期间的提交暂不公开"
            >
              <span class="text-xs font-semibold">{{ cell.alias }}</span>
              <span class="text-[10px]">?</span>
            </div>
            <span v-else class="text-slate-300">—</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
