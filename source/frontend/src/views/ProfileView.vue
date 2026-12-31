<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { userApi } from '@/api/user'
import { ratingApi } from '@/api/rating'
import RatingChart from '@/components/profile/RatingChart.vue'
import type { RatingDetail } from '@/types'
import { problemApi } from '@/api/problem'
import { useAuthStore } from '@/stores/auth'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import SubmitCalendar from '@/components/common/SubmitCalendar.vue'
import type { SubmitCalendar as SubmitCalendarData } from '@/types'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
import { difficultyMeta } from '@/utils/difficulty'
import { fmtDate, fmtMemory, fmtTime, formatUid, percent } from '@/utils/format'
import type { Problem, User } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import { assetUrl } from '@/api/social'
import EmptyState from '@/components/common/EmptyState.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'
import DataTable from '@/components/common/DataTable.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

type Column = {
  key: string
  label: string
  width?: string
  align?: 'left' | 'right' | 'center'
  mono?: boolean
  nowrap?: boolean
}

const route = useRoute()
const auth = useAuthStore()
const favorites = ref<Problem[]>([])
const user = ref<User | null>(null)
const stats = ref<any>(null)
const cal = ref<SubmitCalendarData | null>(null)
const rating = ref<RatingDetail | null>(null)
const loading = ref(true)

const recentColumns: Column[] = [
  { key: 'verdict', label: '状态', width: '92px' },
  { key: 'problemTitle', label: '题目' },
  { key: 'timeUsed', label: '用时', width: '92px', align: 'right', mono: true },
  { key: 'memoryUsed', label: '内存', width: '96px', align: 'right', mono: true },
  { key: 'createdAt', label: '提交时间', width: '150px', align: 'right', nowrap: true }
]

const favColumns: Column[] = [
  { key: 'displayId', label: '编号', width: '110px', mono: true },
  { key: 'title', label: '题目' },
  { key: 'difficulty', label: '难度', width: '110px' },
  { key: 'myStatus', label: '状态', width: '104px', align: 'right' }
]

async function load(username: string) {
  loading.value = true
  try {
    const [u, s, c] = await Promise.all([
      userApi.profile(username),
      userApi.stats(username),
      userApi.calendar(username).catch(() => null)
    ])
    user.value = u
    stats.value = s
    cal.value = c
    // 等级分单独拉，拉不到不影响主页其他内容
    ratingApi
      .of(username)
      .then((r) => (rating.value = r))
      .catch(() => (rating.value = null))
  } finally {
    loading.value = false
  }
}

const isMe = computed(() => !!auth.user && auth.user.username === String(route.params.username))

async function loadFavorites() {
  if (!isMe.value) {
    favorites.value = []
    return
  }
  try {
    const res = await problemApi.myFavorites({ pageSize: 100 })
    favorites.value = res.list
  } catch {
    favorites.value = []
  }
}

watch(isMe, () => loadFavorites(), { immediate: true })

onMounted(() => load(String(route.params.username)))
watch(
  () => route.params.username,
  (name) => name && load(String(name))
)
</script>

<template>
  <div class="page-wrap">
    <div v-if="loading" class="card py-16 text-center text-[13px] text-ink-400">加载中…</div>

    <template v-else-if="user">
      <div class="bento">
        <!-- 资料头 -->
        <SectionCard span="col-span-12 lg:col-span-8" flush>
          <div class="p-5 flex flex-wrap items-start gap-5">
            <span
              class="h-16 w-16 shrink-0 overflow-hidden rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[22px] font-semibold ring-1 ring-ink-200"
            >
              <img v-if="user.avatarUrl" :src="assetUrl(user.avatarUrl)" alt="" class="h-full w-full object-cover" />
              <template v-else>{{ user.nickname.slice(0, 1) }}</template>
            </span>

            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 flex-wrap">
                <h1 class="text-[18px] font-bold leading-6" :class="(user as any).cheatMark ? 'text-amber-800' : 'text-ink-900'">
                  {{ user.nickname }}
                </h1>
                <UserTag :role="user.role" :cheat="(user as any).cheatMark" />
                <span v-if="user.isBanned" class="badge badge-red">已封禁</span>
                <span class="chip chip-outline num">UID {{ formatUid(user.id) }}</span>
              </div>
              <p class="mt-1.5 text-[13px] leading-6 text-ink-600">{{ user.bio || '这个人很懒，什么都没有写。' }}</p>
              <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[12px] text-ink-400">
                <span class="inline-flex items-center gap-1"><AppIcon name="clock" size="w-3.5 h-3.5" />加入于 {{ fmtDate(user.createdAt) }}</span>
                <span class="num inline-flex items-center gap-1">@{{ user.username }}</span>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <router-link v-if="isMe" to="/settings" class="btn btn-ghost">
                <AppIcon name="edit" size="w-[15px] h-[15px]" class="shrink-0" />
                编辑资料
              </router-link>
            </div>
          </div>
        </SectionCard>

        <!-- 统计 -->
        <div class="col-span-12 lg:col-span-4 grid grid-cols-2 gap-4 self-start">
          <StatTile label="通过题目" :value="stats?.solvedCount ?? '—'" unit="题" tone="brand" icon="check" />
          <StatTile label="总提交" :value="stats?.submitCount ?? '—'" unit="次" icon="send" />
          <StatTile label="通过率" :value="percent(stats?.acceptCount || 0, stats?.submitCount || 1)" tone="ok" icon="trending" />
          <StatTile
            label="等级分"
            :value="rating?.rating ?? '—'"
            :unit="rating ? (rating.rating > 0 ? '#' + rating.rank : '未上榜') : ''"
            tone="accent"
            icon="trophy"
            to="/rating"
          />
        </div>

        <!-- 等级分 -->
        <SectionCard v-if="rating" title="等级分" icon="trophy" span="col-span-12 lg:col-span-8">
          <template #extra>
            <div class="flex items-center gap-3 text-[12px] text-ink-500">
              <span>当前 <b class="num font-semibold text-ink-900">{{ rating.rating }}</b></span>
              <span class="text-ink-200">|</span>
              <span>最高 <b class="num font-medium text-ink-700">{{ rating.maxRating }}</b></span>
              <span class="text-ink-200">|</span>
              <span class="num">{{ rating.contests }} 场</span>
            </div>
          </template>
          <RatingChart :points="rating.history" :init-rating="rating.initRating" :current="rating.rating" />
        </SectionCard>

        <!-- 提交日历 -->
        <SectionCard title="提交日历" icon="clock" span="col-span-12 lg:col-span-4">
          <SubmitCalendar v-if="cal" :days="cal.days" :weeks="26" />
          <p v-else class="py-8 text-center text-[12px] text-ink-400">还没有提交记录</p>
        </SectionCard>

        <!-- 难度分布 -->
        <SectionCard title="难度分布" icon="hash" span="col-span-12 lg:col-span-4">
          <div class="space-y-3">
            <div v-for="d in stats?.byDifficulty || []" :key="d.difficulty">
              <div class="mb-1 flex items-center justify-between text-[12px]">
                <span class="font-medium" :style="{ color: difficultyMeta(d.difficulty).color }">{{ difficultyMeta(d.difficulty).name }}</span>
                <span class="num text-ink-500">{{ d.solved }} / {{ d.total }}</span>
              </div>
              <div class="h-2 overflow-hidden rounded-full bg-ink-100">
                <div
                  class="h-full rounded-full transition-[width] duration-300 ease-swift"
                  :style="{ width: (d.total ? (d.solved / d.total) * 100 : 0) + '%', backgroundColor: difficultyMeta(d.difficulty).color }"
                ></div>
              </div>
            </div>
            <p v-if="!stats?.byDifficulty?.length" class="py-4 text-center text-[12px] text-ink-400">还没有做题记录</p>
          </div>
        </SectionCard>

        <!-- 最近提交 -->
        <SectionCard title="最近提交" icon="code" span="col-span-12 lg:col-span-8" flush>
          <template #extra>
            <router-link :to="`/submissions?userId=${user.id}`" class="panel-extra hover:text-brand-700 inline-flex items-center gap-0.5">
              全部
              <AppIcon name="chevron" size="w-3 h-3" />
            </router-link>
          </template>

          <DataTable v-if="stats?.recent?.length" :columns="recentColumns" :rows="stats.recent" row-key="id" :row-to="(r: any) => '/submissions/' + r.id">
            <template #cell-verdict="{ row }">
              <router-link :to="`/submissions/${row.id}`"><VerdictBadge :verdict="row.verdict" size="sm" /></router-link>
            </template>
            <template #cell-problemTitle="{ row }">
              <router-link
                :to="`/problems/${row.problemDisplayId}`"
                class="flex min-w-0 items-center gap-1.5 hover:text-brand-700"
              >
                <span class="num shrink-0 text-[12px] text-ink-400">{{ row.problemDisplayId }}</span>
                <span class="truncate text-[13px] text-ink-800">{{ row.problemTitle }}</span>
              </router-link>
            </template>
            <template #cell-timeUsed="{ row }">
              <span class="text-ink-500">{{ fmtTime(row.timeUsedMs) }}</span>
            </template>
            <template #cell-memoryUsed="{ row }">
              <span class="text-ink-500">{{ fmtMemory(row.memoryUsedKb) }}</span>
            </template>
            <template #cell-createdAt="{ row }">
              <span class="text-ink-400">{{ fmtDate(row.createdAt) }}</span>
            </template>
          </DataTable>
          <EmptyState v-else icon="code" title="还没有提交记录" compact />
        </SectionCard>

        <!-- 评测分布 -->
        <SectionCard title="评测分布" icon="filter" span="col-span-12 lg:col-span-4">
          <div v-if="stats?.verdictCount && Object.keys(stats.verdictCount).length" class="flex flex-wrap gap-x-3 gap-y-2">
            <span v-for="(count, v) in stats?.verdictCount || {}" :key="v" class="inline-flex items-center gap-1">
              <VerdictBadge :verdict="String(v)" size="sm" />
              <span class="num text-[12px] text-ink-500">{{ count }}</span>
            </span>
          </div>
          <p v-else class="py-4 text-center text-[12px] text-ink-400">还没有提交</p>
        </SectionCard>

        <!-- 我收藏的题目 -->
        <SectionCard v-if="isMe" title="我收藏的题目" icon="bookmark" span="col-span-12 lg:col-span-8" flush>
          <template #extra>
            <span class="panel-extra num">{{ favorites.length }} 道</span>
          </template>

          <DataTable v-if="favorites.length" :columns="favColumns" :rows="favorites" :row-to="(r: any) => '/problems/' + r.displayId">
            <template #cell-displayId="{ row }">
              <router-link :to="`/problems/${row.displayId}`" class="num text-ink-500 hover:text-brand-700">{{ row.displayId }}</router-link>
            </template>
            <template #cell-title="{ row }">
              <router-link :to="`/problems/${row.displayId}`" class="text-[13px] text-ink-800 hover:text-brand-700">{{ row.title }}</router-link>
            </template>
            <template #cell-difficulty="{ row }">
              <DifficultyBadge :value="row.difficulty" compact />
            </template>
            <template #cell-myStatus="{ row }">
              <span v-if="row.myStatus === 'solved'" class="badge badge-green">已通过</span>
              <span v-else-if="row.myStatus === 'attempted'" class="badge badge-amber">尝试过</span>
              <span v-else class="badge badge-gray">未做</span>
            </template>
          </DataTable>
          <EmptyState v-else icon="bookmark" title="还没有收藏的题目" compact />
        </SectionCard>
      </div>
    </template>
  </div>
</template>
