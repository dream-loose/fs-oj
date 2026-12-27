<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ratingApi } from '@/api/rating'
import { useAuthStore } from '@/stores/auth'
import type { RatingEntry } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import EmptyState from '@/components/common/EmptyState.vue'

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
  return 'text-ink-500'
}
</script>

<template>
  <div class="page-wrap space-y-3">
    <div class="page-head">
      <div>
        <h1 class="page-title">等级分排行</h1>
        <p class="page-subtitle">新账号从 0 分起步，只有 Rated 比赛结束后才结算</p>
      </div>
      <div v-if="me" class="meta">
        我的排名
        <span class="font-semibold text-brand-700 tabular-nums">{{ me.rating > 0 ? '#' + me.rank : '未上榜' }}</span>
        <span class="text-ink-300 mx-1">·</span>
        rating <span class="font-semibold text-ink-800 tabular-nums">{{ me.rating }}</span>
        <span class="text-ink-300 mx-1">·</span>
        最高 <span class="tabular-nums">{{ me.maxRating }}</span>
      </div>
    </div>

    <div class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="!w-16">排名</th>
            <th>用户</th>
            <th class="!w-24 text-right">rating</th>
            <th class="!w-20 text-right">最高</th>
            <th class="!w-16 text-right">场次</th>
            <th class="!w-24 text-right">通过题目</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in list" :key="u.userId">
            <td class="table-num text-ink-400">{{ u.rank }}</td>
            <td>
              <router-link :to="`/u/${u.username}`" class="inline-flex items-center gap-2 hover:text-brand-700">
                <img
                  v-if="u.avatarUrl"
                  :src="u.avatarUrl"
                  class="w-6 h-6 rounded-full object-cover shrink-0"
                  alt=""
                />
                <span
                  v-else
                  class="w-6 h-6 rounded-full bg-ink-100 text-[11px] text-ink-500 grid place-items-center shrink-0"
                >{{ (u.nickname || u.username).slice(0, 1) }}</span>
                <span class="text-[13px] font-medium" :class="u.cheatMark ? 'text-amber-800' : 'text-ink-800'">{{ u.nickname || u.username }}</span>
                <UserTag :role="u.role" :cheat="u.cheatMark" />
                <span class="text-[12px] text-ink-400">{{ u.username }}</span>
                <span v-if="u.isMe" class="badge badge-green">我</span>
              </router-link>
            </td>
            <td class="table-num font-semibold" :class="ratingColor(u.rating)">{{ u.rating }}</td>
            <td class="table-num text-ink-500">{{ u.maxRating }}</td>
            <td class="table-num text-ink-500">{{ u.contests }}</td>
            <td class="table-num text-ink-500">{{ u.solvedCount }}</td>
          </tr>
        </tbody>
      </table>

      <EmptyState
        v-if="!loading && !list.length"
        icon="trending"
        title="还没有人拿到等级分"
        desc="等第一场 Rated 比赛结束，这里就会有名次"
        compact
      />
    </div>

    <div v-if="pages() > 1" class="flex items-center justify-center gap-2 text-[12px]">
      <button class="btn btn-ghost btn-sm" :disabled="page <= 1" @click="go(page - 1)">上一页</button>
      <span class="text-ink-500 tabular-nums">{{ page }} / {{ pages() }}</span>
      <button class="btn btn-ghost btn-sm" :disabled="page >= pages()" @click="go(page + 1)">下一页</button>
    </div>
  </div>
</template>
