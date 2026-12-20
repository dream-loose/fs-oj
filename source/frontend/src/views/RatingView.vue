<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ratingApi } from '@/api/rating'
import { useAuthStore } from '@/stores/auth'
import type { RatingEntry } from '@/types'
import UserTag from '@/components/common/UserTag.vue'

const auth = useAuthStore()
const list = ref<RatingEntry[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const me = ref<{ rank: number; rating: number; maxRating: number } | null>(null)
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    const res = await ratingApi.board(page.value, pageSize)
    list.value = res.list
    total.value = res.total
    me.value = res.me || null
  } finally {
    loading.value = false
  }
}
onMounted(load)

const pages = () => Math.max(1, Math.ceil(total.value / pageSize))
function go(p: number) {
  if (p < 1 || p > pages()) return
  page.value = p
  load()
}

/** rating 分段配色：这里是「从 0 攒起来」的尺度，不是 1500 起的老 Elo 尺度 */
function ratingColor(r: number) {
  if (r >= 1600) return 'text-rose-600'
  if (r >= 1200) return 'text-amber-600'
  if (r >= 800) return 'text-violet-600'
  if (r >= 400) return 'text-sky-600'
  return 'text-slate-500'
}
</script>

<template>
  <div class="space-y-4">
    <header class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">等级分排行</h1>
        <p class="mt-1 text-[12px] text-ink-500">
          新账号从 0 分起步，只有计入 rating 的比赛结束后才结算。加分多少跟比赛难度（Div.1~Div.4）、参赛人数和你的名次有关：
          难度越高、人越多、名次越靠前，涨得越多；垫底会掉分，但总分不会低于 0。
        </p>
      </div>
      <div v-if="me" class="text-[12px] text-ink-500">
        我的排名
        <span class="font-semibold text-brand-700">{{ me.rating > 0 ? '#' + me.rank : '未上榜' }}</span>
        <span class="text-slate-300 mx-1">·</span>
        rating <span class="font-semibold text-slate-800 tabular-nums">{{ me.rating }}</span>
        <span class="text-slate-300 mx-1">·</span>
        最高 <span class="tabular-nums">{{ me.maxRating }}</span>
      </div>
    </header>

    <section class="card overflow-hidden">
      <table class="w-full text-sm">
        <thead class="bg-slate-50 text-[11px] text-slate-500">
          <tr>
            <th class="w-14 px-3 py-2 text-left font-medium">排名</th>
            <th class="px-3 py-2 text-left font-medium">用户</th>
            <th class="w-24 px-3 py-2 text-right font-medium">rating</th>
            <th class="w-24 px-3 py-2 text-right font-medium">最高</th>
            <th class="w-20 px-3 py-2 text-right font-medium">场次</th>
            <th class="w-24 px-3 py-2 text-right font-medium">通过题目</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in list" :key="u.userId" class="border-t border-slate-100 hover:bg-slate-50/70">
            <td class="px-3 py-2 text-slate-400 tabular-nums">{{ u.rank }}</td>
            <td class="px-3 py-2">
              <router-link :to="`/u/${u.username}`" class="inline-flex items-center gap-2 hover:text-brand-700">
                <img
                  v-if="u.avatarUrl"
                  :src="u.avatarUrl"
                  class="w-6 h-6 rounded-full object-cover"
                  alt=""
                />
                <span
                  v-else
                  class="w-6 h-6 rounded-full bg-slate-200 text-[11px] text-slate-500 grid place-items-center"
                >{{ (u.nickname || u.username).slice(0, 1) }}</span>
                <span class="font-medium" :class="u.cheatMark ? 'text-amber-800' : 'text-slate-800'">{{ u.nickname || u.username }}</span>
                <UserTag :role="u.role" :cheat="u.cheatMark" />
                <span class="text-[11px] text-slate-400">{{ u.username }}</span>
                <span v-if="u.isMe" class="text-[10px] px-1.5 py-0.5 rounded bg-brand-50 text-brand-700">我</span>
              </router-link>
            </td>
            <td class="px-3 py-2 text-right font-semibold tabular-nums" :class="ratingColor(u.rating)">{{ u.rating }}</td>
            <td class="px-3 py-2 text-right text-slate-500 tabular-nums">{{ u.maxRating }}</td>
            <td class="px-3 py-2 text-right text-slate-500 tabular-nums">{{ u.contests }}</td>
            <td class="px-3 py-2 text-right text-slate-500 tabular-nums">{{ u.solvedCount }}</td>
          </tr>
          <tr v-if="!loading && !list.length">
            <td colspan="6" class="px-3 py-10 text-center text-[13px] text-slate-400">还没有人拿到等级分</td>
          </tr>
        </tbody>
      </table>
    </section>

    <div v-if="pages() > 1" class="flex items-center justify-center gap-2 text-[12px]">
      <button class="btn btn-ghost btn-sm" :disabled="page <= 1" @click="go(page - 1)">上一页</button>
      <span class="text-slate-500">{{ page }} / {{ pages() }}</span>
      <button class="btn btn-ghost btn-sm" :disabled="page >= pages()" @click="go(page + 1)">下一页</button>
    </div>
  </div>
</template>
