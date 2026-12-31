<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ratingApi } from '@/api/rating'
import { useAuthStore } from '@/stores/auth'
import type { RatingEntry } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import DataTable from '@/components/common/DataTable.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import Pagination from '@/components/common/Pagination.vue'

const auth = useAuthStore()
const list = ref<RatingEntry[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const me = ref<{ rank: number; rating: number; maxRating: number } | null>(null)
const loading = ref(true)

const columns = [
  { key: 'rank', label: '排名', width: '72px', align: 'right' as const, mono: true },
  { key: 'user', label: '用户' },
  { key: 'rating', label: 'rating', width: '104px', align: 'right' as const, mono: true },
  { key: 'maxRating', label: '最高', width: '88px', align: 'right' as const, mono: true },
  { key: 'contests', label: '场次', width: '72px', align: 'right' as const, mono: true },
  { key: 'solvedCount', label: '通过题目', width: '96px', align: 'right' as const, mono: true }
]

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
  if (r >= 1600) return 'text-err-600'
  if (r >= 1200) return 'text-accent-600'
  if (r >= 800) return 'text-violet-600'
  if (r >= 400) return 'text-brand-600'
  return 'text-ink-500'
}
</script>

<template>
  <div class="page-wrap">
    <PageHeader title="等级分排行">
      <template #title-extra>
        <span class="chip chip-outline num">{{ total }} 人</span>
      </template>
      <template #actions>
        <div v-if="me" class="flex items-center gap-2 text-[12px] text-ink-500">
          <span class="chip chip-brand num">#{{ me.rating > 0 ? me.rank : '未上榜' }}</span>
          <span class="num">rating {{ me.rating }}</span>
          <span class="num text-ink-400">最高 {{ me.maxRating }}</span>
        </div>
      </template>
    </PageHeader>

    <div class="card overflow-hidden">
      <DataTable :columns="columns" :rows="list" :row-to="(r: any) => '/u/' + r.username">
        <template #cell-rank="{ row }">
          <span class="text-ink-400">{{ row.rank }}</span>
        </template>
        <template #cell-user="{ row }">
          <router-link :to="`/u/${row.username}`" class="inline-flex items-center gap-2 hover:text-brand-700">
            <img
              v-if="row.avatarUrl"
              :src="row.avatarUrl"
              class="w-7 h-7 rounded-full object-cover shrink-0"
              alt=""
            />
            <span
              v-else
              class="w-7 h-7 rounded-full bg-ink-100 text-ink-500 grid place-items-center shrink-0 text-[12px] font-semibold"
            >{{ (row.nickname || row.username).slice(0, 1) }}</span>
            <span class="text-[13px] font-medium" :class="row.cheatMark ? 'text-accent-700' : 'text-ink-800'">{{ row.nickname || row.username }}</span>
            <UserTag :role="row.role" :cheat="row.cheatMark" />
            <span class="text-[12px] text-ink-400 num">{{ row.username }}</span>
            <span v-if="row.isMe" class="badge badge-blue">我</span>
          </router-link>
        </template>
        <template #cell-rating="{ row }">
          <span class="font-semibold" :class="ratingColor(row.rating)">{{ row.rating }}</span>
        </template>
        <template #cell-maxRating="{ row }">
          <span class="text-ink-500">{{ row.maxRating }}</span>
        </template>
        <template #cell-contests="{ row }">
          <span class="text-ink-500">{{ row.contests }}</span>
        </template>
        <template #cell-solvedCount="{ row }">
          <span class="text-ink-500">{{ row.solvedCount }}</span>
        </template>
        <template #empty>
          <EmptyState v-if="!loading && !list.length" icon="trending" title="还没有人拿到等级分" compact />
          <p v-else-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>
        </template>
      </DataTable>
    </div>

    <div v-if="pages() > 1" class="mt-3">
      <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => go(p)" />
    </div>
  </div>
</template>